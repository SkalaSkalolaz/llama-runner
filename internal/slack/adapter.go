// Package slack implements the optional two-way Slack integration enabled by
// the -slack flag. The bot connects through Socket Mode (an outbound
// WebSocket, so no inbound port is opened) and works in two modes:
//
//   - ModeAuto (launched with -p auto): the bot receives orchestrator run
//     events and lets an operator control the run remotely
//     (/llama status|pause|resume|abort|retry|skip). The model is owned by
//     the orchestrator, so there is no switch command in this mode.
//   - ModeChat (launched without -p auto): the bot is a chat interface to the
//     local model through the already-running proxy (/llama ask|chat|model|clear).
//
// The bot is never on the critical path: a connection failure is a WARNING and
// llama-runner keeps running without it. Secrets (bot/app tokens) come only
// from flags or the environment, never from the config file.
//
// The package is split so the testable logic stays free of Slack types:
// Adapter, the command router (commands.go), the message formatters
// (format.go) and the orchestrator event bridge (events.go) all speak through
// small interfaces (Adapter, Notifier, ChatBackend) that the thin Socket Mode
// layer (bot.go) implements against the real slack.Client.
package slack

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
)

// Mode selects which half of the Adapter interface a bot serves.
type Mode int

const (
	// ModeAuto is used when llama-runner runs with -p auto: the bot reports
	// orchestrator progress and controls the run.
	ModeAuto Mode = iota
	// ModeChat is used without -p auto: the bot answers questions against the
	// local model through the proxy.
	ModeChat
)

// String renders the mode for logs and messages.
func (m Mode) String() string {
	if m == ModeChat {
		return "chat"
	}
	return "auto"
}

// ErrUnsupportedMode is returned by an Adapter method that does not apply to
// the mode the bot was started in (e.g. Pause in chat mode).
var ErrUnsupportedMode = errors.New("command not supported in this mode")

// StatusInfo is a snapshot of the current (or last) auto-mode run, shared
// between the event bridge (which updates it from orchestrator.Hooks) and the
// Adapter (which reads it to answer /llama status). It is guarded by a mutex
// because the two sides run on different goroutines.
type StatusInfo struct {
	mu          sync.Mutex
	task        string
	running     bool
	paused      bool
	stepDone    int
	stepTotal   int
	currentStep string
	currentAlia string
	started     time.Time
	duration    time.Duration
}

// SetTask records the task and total step count when a run starts.
func (s *StatusInfo) SetTask(task string, total int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.task = task
	s.stepTotal = total
	s.stepDone = 0
	s.running = true
	s.paused = false
	s.currentStep = ""
	s.started = time.Now()
	s.duration = 0
}

// SetCurrent records the step that is about to run.
func (s *StatusInfo) SetCurrent(stepID, alias string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentStep = stepID
	s.currentAlia = alias
}

// SetPaused records the paused flag.
func (s *StatusInfo) SetPaused(p bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.paused = p
}

// AddDone increments the completed-step counter.
func (s *StatusInfo) AddDone() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stepDone++
}

// SetFinished marks the run complete and freezes its duration. It also clears
// the paused flag: an abort from a paused run must show ✅ (finished), not ⏸️
// (paused) — the run is over either way.
func (s *StatusInfo) SetFinished() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	s.paused = false
	if !s.started.IsZero() {
		s.duration = time.Since(s.started)
	}
}

// Snapshot returns a copy of the status for display.
func (s *StatusInfo) Snapshot() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := Status{
		Task:        s.task,
		Running:     s.running,
		Paused:      s.paused,
		StepDone:    s.stepDone,
		StepTotal:   s.stepTotal,
		CurrentStep: s.currentStep,
		CurrentAlia: s.currentAlia,
	}
	if s.running && !s.started.IsZero() {
		st.Duration = time.Since(s.started)
	} else {
		st.Duration = s.duration
	}
	return st
}

// Status is the immutable view of a run handed to the formatter.
type Status struct {
	Task        string
	Running     bool
	Paused      bool
	StepDone    int
	StepTotal   int
	CurrentStep string
	CurrentAlia string
	Duration    time.Duration
}

// Adapter is the bridge between the Slack bot and llama-runner internals. It
// is the only surface the bot sees; ModeAuto uses the orchestration methods,
// ModeChat the chat methods. An implementation that does not serve a method's
// mode returns ErrUnsupportedMode.
type Adapter interface {
	// --- AUTO mode ---
	// Status reports the current (or last) run.
	Status() (Status, error)
	// Pause stops the next wave from starting.
	Pause() error
	// Resume continues a paused run.
	Resume() error
	// Abort stops the run between waves.
	Abort() error
	// Retry re-queues a failed step.
	Retry(stepID string) error
	// Skip marks a step done (not OK) so its dependents proceed.
	Skip(stepID string) error

	// --- CHAT mode ---
	// Ask sends a prompt to the model and returns the reply.
	Ask(ctx context.Context, prompt string) (string, error)
	// Models lists the catalog aliases.
	Models() []string
	// CurrentModel names the active alias.
	CurrentModel() string
	// SwitchModel switches the active model.
	SwitchModel(ctx context.Context, alias string) error
}

// AutoAdapter drives an in-process orchestrator run. It holds the run's
// *orchestrator.Control (for pause/resume/abort/retry/skip) and the shared
// *StatusInfo (for /llama status). The chat methods are not applicable and
// return ErrUnsupportedMode.
type AutoAdapter struct {
	ctrl   *orchestrator.Control
	status *StatusInfo
}

// NewAutoAdapter builds an AUTO-mode adapter. ctrl and status may be nil for
// a bot that is up before any run starts; the control methods then report the
// "no active task" message (FormatNoTask) rather than the generic
// ErrUnsupportedMode, so the operator hears why the command did nothing.
func NewAutoAdapter(ctrl *orchestrator.Control, status *StatusInfo) *AutoAdapter {
	return &AutoAdapter{ctrl: ctrl, status: status}
}

// noActiveRun reports whether there is no run to control: no Control was
// installed (the bot is up before the first run, or this is a mode without
// orchestration). In that case a control command answers with the "no active
// task" message instead of the generic ErrUnsupportedMode, so the operator
// hears why the command did nothing.
func (a *AutoAdapter) noActiveRun() bool {
	return a.ctrl == nil
}

// Status returns the current run snapshot, or an empty Status when no run has
// been recorded yet.
func (a *AutoAdapter) Status() (Status, error) {
	if a.status == nil {
		return Status{}, nil
	}
	return a.status.Snapshot(), nil
}

// Pause stops the next wave.
func (a *AutoAdapter) Pause() error {
	if a.noActiveRun() {
		return errors.New(FormatNoTask())
	}
	a.ctrl.Pause()
	if a.status != nil {
		a.status.SetPaused(true)
	}
	return nil
}

// Resume continues a paused run.
func (a *AutoAdapter) Resume() error {
	if a.noActiveRun() {
		return errors.New(FormatNoTask())
	}
	a.ctrl.Resume()
	if a.status != nil {
		a.status.SetPaused(false)
	}
	return nil
}

// Abort stops the run between waves.
func (a *AutoAdapter) Abort() error {
	if a.noActiveRun() {
		return errors.New(FormatNoTask())
	}
	a.ctrl.Abort()
	return nil
}

// Retry re-queues a failed step.
func (a *AutoAdapter) Retry(stepID string) error {
	if a.noActiveRun() {
		return errors.New(FormatNoTask())
	}
	if strings.TrimSpace(stepID) == "" {
		return errors.New("step id required")
	}
	a.ctrl.Retry(stepID)
	return nil
}

// Skip marks a step done (not OK) so its dependents proceed.
func (a *AutoAdapter) Skip(stepID string) error {
	if a.noActiveRun() {
		return errors.New(FormatNoTask())
	}
	if strings.TrimSpace(stepID) == "" {
		return errors.New("step id required")
	}
	a.ctrl.Skip(stepID)
	return nil
}

// Ask is not available in auto mode.
func (a *AutoAdapter) Ask(context.Context, string) (string, error) {
	return "", ErrUnsupportedMode
}

// Models is not available in auto mode.
func (a *AutoAdapter) Models() []string { return nil }

// CurrentModel is not available in auto mode.
func (a *AutoAdapter) CurrentModel() string { return "" }

// SwitchModel is not available in auto mode: the orchestrator owns the model
// (each step runs on its planned alias), so a manual switch is rejected with
// a specific explanation rather than the generic ErrUnsupportedMode. The
// command is also absent from the AUTO help text (MsgSlackHelpAuto).
func (a *AutoAdapter) SwitchModel(context.Context, string) error {
	return errors.New(i18n.T(i18n.MsgErrSlackSwitchAuto))
}
