// Package orchestrator executes a validated planner.Plan on the local
// llama-server, one model at a time. Steps assigned to the same model run
// concurrently, up to that model's configured slots; steps assigned to
// different models never overlap, because the server holds exactly one model
// at a time and switching it is the expensive part.
//
// Scheduling (M3). Each round the scheduler looks at the steps whose
// dependencies are done ("ready") and picks a model: the one already loaded
// if it has ready steps, otherwise the model of the earliest ready step. It
// then runs that model's ready steps in waves of at most `parallel` — the
// slot count the profile declares and llama-server was started with (both
// read the same field of the same profile config, so they cannot diverge).
// During a headless run the executor is the server's only client, so the
// configured slot count IS the free slot count; no live occupancy query is
// needed. Steps that become ready for the same model while waves run are
// picked up before any swap, which keeps the number of model switches
// minimal without ever violating dependencies.
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/agent"
	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/planner"
	"github.com/SkalaSkalolaz/llama-runner/internal/runner"
)

// DefaultStepTimeout bounds a single step (claude -p plus its verify
// command). Generous on purpose: a coding step on a local model can take
// tens of minutes; the whole run is bounded by the number of steps.
const DefaultStepTimeout = 30 * time.Minute

// Swapper switches the local llama-server between catalog profiles. In
// production it is app.profileSwapper; a nil Swapper disables switching —
// every step then runs on whatever model was loaded at startup.
type Swapper interface {
	// SwapTo loads the profile behind alias and returns the new
	// llama-server base URL. It must not return before the new server is
	// ready to serve.
	SwapTo(ctx context.Context, alias string) (baseURL string, err error)
	// CurrentAlias names the loaded model.
	CurrentAlias() string
}

// Options configures one Run.
type Options struct {
	// Cfg is the planner's own (auto) profile config; it doubles as the
	// step config when the catalog has no entry for a step's alias.
	Cfg *config.Config
	// Profiles maps an alias to the merged profile config, used to build
	// each step's Claude Code environment and to read its slot count.
	// May be nil.
	Profiles map[string]*config.Config
	// Home is the user home directory (path expansion).
	Home string
	// Runner spawns claude and verify shells; injected in tests.
	Runner runner.CommandRunner
	// Agent executes one step. Nil keeps the legacy Claude Code path, so
	// existing callers and tests are unchanged.
	Agent agent.Agent
	// Task is the user's original task text, given to every step.
	Task string
	// BaseURL is the llama-server base URL loaded with the planner model.
	BaseURL string
	// Swapper switches models between steps; nil disables switching.
	Swapper Swapper
	// StepTimeout bounds one step; 0 means DefaultStepTimeout.
	StepTimeout time.Duration
	// StreamOutput tees each step's live output to Stdout, prefixed
	// with the step ID; off by default (only the final summary prints).
	StreamOutput bool

	// stream is the shared live-output sink; non-nil exactly when
	// StreamOutput is on (initialized by Run itself).
	stream *stepStreamer
	// Journal, when non-nil, is persisted to JournalPath after every
	// wave; when it already carries completed steps (a -resume run),
	// those steps are seeded into byID and never re-executed.
	Journal *Journal
	// JournalPath is where the Journal is saved; empty disables saving.
	JournalPath string
	// Hooks receives lifecycle events (run/step start/finish). Nil disables
	// notifications; the Slack integration is the first consumer.
	Hooks Hooks
	// Control allows external pause/resume/abort/retry/skip between waves.
	// Nil disables external control.
	Control        *Control
	Stdout, Stderr io.Writer
}

// StepResult reports how one step ended.
type StepResult struct {
	Step planner.Step
	// Alias is the model that executed the step.
	Alias string
	// OK is true when the step ran, produced its artifact and passed its
	// verify command.
	OK bool
	// Output carries a one-line summary of the step's own output.
	Output string
	// Err is set when OK is false.
	Err error
	// Duration is how long the step took, including its verification.
	Duration time.Duration
	// Attempts is the number of attempts made (1 means succeeded on the
	// first try). Set by runStepWithRetry.
	Attempts int
	// kind classifies the failure reason; used by retry logic.
	kind failureKind
}

// Result summarises a run.
type Result struct {
	Steps []StepResult
	// Failed is true when any executed step failed, a swap failed, or the
	// run could not even start (bad plan order).
	Failed bool
	// Duration is the total wall-clock time of Run: scheduling, model
	// swaps, successful and failed steps — everything up to the return.
	Duration time.Duration
}

// Run executes the plan in model-grouped waves (see the package doc) and
// returns what happened. The first failing step stops the scheduling, but
// the wave it belongs to is allowed to finish — its steps are independent
// by construction, and killing a claude -p mid-write would leave
// half-written artifacts. Cancelling ctx stops the run between waves and
// kills the steps in flight. Result.Steps is always in plan order,
// whatever the completion order of concurrent steps was.
func Run(ctx context.Context, plan planner.Plan, opts Options) (result Result) {
	start := time.Now()
	defer func() { result.Duration = time.Since(start) }()
	steps, err := plan.Order()
	if err != nil {
		fmt.Fprint(opts.Stderr, i18n.TF(i18n.MsgErrExecPlan, err))
		return Result{Failed: true}
	}
	if opts.StepTimeout <= 0 {
		opts.StepTimeout = DefaultStepTimeout
	}
	if opts.Agent == nil {
		opts.Agent = agent.New(agent.KindClaude)
	}
	if opts.StreamOutput {
		opts.stream = newStepStreamer(opts.Stdout)
	}
	number := make(map[string]int, len(steps))
	for i, s := range steps {
		number[s.ID] = i + 1
	}
	currentAlias := opts.Cfg.Alias
	if opts.Swapper != nil {
		currentAlias = opts.Swapper.CurrentAlias()
	}
	currentURL := opts.BaseURL

	byID := make(map[string]StepResult, len(steps))
	if opts.Journal != nil {
		seeded := opts.Journal.SeedResults(steps)
		for id, r := range seeded {
			byID[id] = r
		}
		if len(seeded) > 0 {
			fmt.Fprint(opts.Stdout, i18n.TF(i18n.MsgResumeLoaded, len(seeded), len(steps)))
		}
	}
	// Контроллер может умереть в рантайме — не ждём его команд вечно.
	if opts.Control != nil {
		stopControllerWatch := opts.Control.WatchController(ctx)
		defer stopControllerWatch()
	}
	if opts.Hooks != nil {
		opts.Hooks.OnRunStarted(opts.Task, plan)
	}
	failed := false
	for len(byID) < len(steps) {
		if ctx.Err() != nil || (opts.Control != nil && opts.Control.Aborted()) {
			failed = true
			break
		}
		// --- external control: pause gate + retry/skip commands ---
		if opts.Control != nil {
			if perr := opts.Control.waitPause(ctx); perr != nil {
				failed = true
				break
			}
			if opts.Control.Aborted() {
				failed = true
				break
			}
			for _, cmd := range opts.Control.drainCommands() {
				switch cmd.kind {
				case cmdRetry:
					// Re-queue a step: drop its result so it re-enters the
					// ready set. A prior failure must not keep the run stopped.
					if _, ok := byID[cmd.stepID]; ok {
						delete(byID, cmd.stepID)
						failed = false
					}
				case cmdSkip:
					// Bypass the step: mark it done (not OK) so its
					// dependents can proceed, and clear the failure so the
					// run continues. Covers a failed step (already in byID,
					// the common case behind the Slack Skip button) and a
					// pending one alike. A step that already succeeded is
					// left untouched.
					if r, ok := byID[cmd.stepID]; !ok || !r.OK {
						byID[cmd.stepID] = StepResult{
							Step: stepByID(steps, cmd.stepID),
							OK:   false,
							Err:  errStepSkipped,
						}
						failed = false
					}
				}
			}
		}
		// Ready = every dependency already executed. Steps are scanned in
		// topological order, so the slice is deterministic.
		var ready []planner.Step
		for _, s := range steps {
			if _, done := byID[s.ID]; done {
				continue
			}
			allDone := true
			for _, d := range s.DependsOn {
				if _, ok := byID[d]; !ok {
					allDone = false
					break
				}
			}
			if allDone {
				ready = append(ready, s)
			}
		}
		if len(ready) == 0 {
			// Cannot happen for a Validate'd plan (no cycles, no dangling
			// deps); guard anyway — a scheduler deadlock must be loud.
			fmt.Fprint(opts.Stderr, i18n.TF(i18n.MsgErrExecPlan,
				i18n.Errorv(i18n.MsgErrPlanCycle)))
			failed = true
			break
		}

		// Model choice: the loaded one when it has ready steps (no swap),
		// otherwise the model of the earliest ready step.
		target := ""
		for _, s := range ready {
			if strings.EqualFold(s.Alias, currentAlias) {
				target = currentAlias
				break
			}
		}
		if target == "" {
			target = ready[0].Alias
			if opts.Swapper != nil && !strings.EqualFold(target, currentAlias) {
				fmt.Fprint(opts.Stdout, i18n.TF(i18n.MsgExecSwap, currentAlias, target))
				newURL, swapErr := opts.Swapper.SwapTo(ctx, target)
				if swapErr != nil {
					byID[ready[0].ID] = StepResult{
						Step: ready[0], Alias: currentAlias, Err: swapErr,
					}
					failed = true
					fmt.Fprint(opts.Stderr, i18n.TF(i18n.MsgErrExecSwap, target, swapErr))
					break
				}
				currentAlias, currentURL = target, newURL
			} else {
				// No swapper (single-model catalog): bookkeeping only.
				currentAlias = target
			}
		}

		// One wave: as many ready steps of the target model as it has
		// slots. Slots come from the same profile field the server was
		// started with (--parallel), so the executor never overbooks.
		slots := modelParallel(opts.Profiles, target)
		var wave []planner.Step
		for _, s := range ready {
			if strings.EqualFold(s.Alias, target) {
				wave = append(wave, s)
				if len(wave) == slots {
					break
				}
			}
		}
		fmt.Fprint(opts.Stdout, i18n.TF(i18n.MsgExecWave, target, len(wave), slots))
		for _, s := range wave {
			fmt.Fprint(opts.Stdout, i18n.TF(i18n.MsgExecStepStart,
				number[s.ID], len(steps), s.ID, s.Role, s.Alias))
		}
		if opts.Hooks != nil {
			for _, s := range wave {
				opts.Hooks.OnStepStarted(s, target, number[s.ID], len(steps))
			}
		}
		for _, r := range runWave(ctx, wave, opts, currentURL, steps, byID) {
			byID[r.Step.ID] = r
			if opts.Hooks != nil {
				opts.Hooks.OnStepFinished(r)
			}
			if r.OK {
				if r.Output != "" {
					fmt.Fprintf(opts.Stdout, "  %s\n", r.Output)
				}
				fmt.Fprint(opts.Stdout, i18n.TF(i18n.MsgExecStepOK, r.Step.ID, formatDuration(r.Duration)))
			} else {
				failed = true
				fmt.Fprint(opts.Stderr, i18n.TF(i18n.MsgExecStepFail, r.Step.ID, formatDuration(r.Duration), r.Err))
			}
		}
		if opts.Journal != nil && opts.JournalPath != "" {
			opts.Journal.Sync(byID)
			if jerr := opts.Journal.Save(opts.JournalPath); jerr != nil {
				fmt.Fprint(opts.Stderr, i18n.TF(i18n.MsgWarnJournalSave, jerr))
			}
		}

		if failed {
			// Without external control a failed step stops the run, as before.
			// With Control active, give the controller a chance to retry or
			// skip the failed step: block until a command/abort arrives or ctx
			// is cancelled, then loop back to drain it and re-evaluate. This is
			// what makes the Slack Retry/Skip buttons meaningful — the run does
			// not die the instant a step fails.
			if opts.Control == nil {
				break
			}
			if werr := opts.Control.waitCommand(ctx); werr != nil {
				failed = true
				break
			}
			continue
		}
	}

	out := Result{Steps: make([]StepResult, 0, len(byID)), Failed: failed}
	done := 0
	for _, s := range steps {
		r, ok := byID[s.ID]
		if !ok {
			continue
		}
		out.Steps = append(out.Steps, r)
		if r.OK {
			done++
		}
	}
	fmt.Fprint(opts.Stdout, i18n.TF(i18n.MsgExecDone,
		formatDuration(time.Since(start)), done, len(out.Steps), len(steps)))
	out.Duration = time.Since(start)
	if opts.Hooks != nil {
		opts.Hooks.OnRunCompleted(out)
	}
	return out
}

// runWave starts every step of the wave in its own goroutine — one claude -p
// per step, all against the same llama-server, whose --parallel slots
// multiplex the requests — and waits for the whole wave to finish. Results
// are indexed by wave position, which is plan order, so reporting stays
// deterministic whatever the completion order.
//
// steps is the topologically ordered plan and byID the results collected so
// far; both are READ-ONLY for the whole wave (Run appends to byID only after
// runWave returns), so the concurrent prior-context reads are race-free.
func runWave(ctx context.Context, wave []planner.Step, opts Options, baseURL string,
	steps []planner.Step, byID map[string]StepResult) []StepResult {
	results := make([]StepResult, len(wave))
	var wg sync.WaitGroup
	for i, step := range wave {
		wg.Add(1)
		go func(i int, s planner.Step) {
			defer wg.Done()
			results[i] = runStepWithRetry(ctx, s, opts, baseURL, steps, byID)
		}(i, step)
	}
	wg.Wait()
	return results
}

// modelParallel returns the slot count the profile behind alias declares —
// the hard cap of steps that may run on that model at once. Missing, empty
// or unparsable values degrade to 1, matching the launcher-wide convention
// for unknown models.
func modelParallel(profiles map[string]*config.Config, alias string) int {
	if pc, ok := profiles[alias]; ok && pc != nil {
		if n, err := strconv.Atoi(strings.TrimSpace(pc.Parallel)); err == nil && n > 0 {
			return n
		}
	}
	return 1
}

// errStepSkipped is the error recorded on a step that was skipped via
// external control (Control.Skip). It is not a failure of the step itself —
// the step was deliberately not run — but dependents treat a non-OK result
// as "dependency not satisfied" only through their own verify, so a skipped
// step simply never produces an artifact.
var errStepSkipped = errors.New("step skipped via external control")

// stepByID returns the step with the given ID from the topologically ordered
// plan, or the zero Step if not found. Used to build a StepResult for a
// skipped step that has no prior result.
func stepByID(steps []planner.Step, id string) planner.Step {
	for _, s := range steps {
		if s.ID == id {
			return s
		}
	}
	return planner.Step{ID: id}
}

// priorContextCap bounds how many prior steps one prompt carries. When the
// transitive dependency closure is larger, the OLDEST entries are dropped.
const priorContextCap = 8

// priorContext returns the results of every step this one transitively
// depends on, in plan order (oldest first), without duplicates. Dependencies
// missing from byID are skipped silently: a partially executed plan must
// still be able to build a prompt.
func priorContext(step planner.Step, steps []planner.Step, byID map[string]StepResult) []StepResult {
	need := make(map[string]bool)
	var visit func(id string)
	visit = func(id string) {
		r, ok := byID[id]
		if !ok || need[id] {
			return
		}
		need[id] = true
		for _, d := range r.Step.DependsOn {
			visit(d)
		}
	}
	for _, d := range step.DependsOn {
		visit(d)
	}
	if len(need) == 0 {
		return nil
	}
	var out []StepResult
	for _, s := range steps { // plan order = oldest first
		if need[s.ID] {
			out = append(out, byID[s.ID])
		}
	}
	if len(out) > priorContextCap {
		out = out[len(out)-priorContextCap:] // drop the oldest
	}
	return out
}

// buildPriorBlock renders the prior-step context for the next step's prompt.
// English, like stepPrompt: this is model input, not user-facing text. dir is
// the step's working directory, used to resolve relative artifact paths.
func buildPriorBlock(priors []StepResult, dir string) string {
	if len(priors) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("Completed steps this one depends on (oldest first):\n")
	for _, r := range priors {
		status := "done"
		if !r.OK {
			status = "failed"
		}
		fmt.Fprintf(&b, "\n[step %s] role: %s | model: %s | status: %s\n",
			r.Step.ID, r.Step.Role, r.Alias, status)
		fmt.Fprintf(&b, "goal: %s\n", r.Step.Goal)
		if r.Step.Artifact != "" {
			if looksLikePath(r.Step.Artifact) {
				fmt.Fprintf(&b, "artifact: %s\n", r.Step.Artifact)
				if content := readArtifact(r.Step.Artifact, dir); content != "" {
					fmt.Fprintf(&b, "--- begin artifact %s ---\n%s\n--- end artifact %s ---\n",
						r.Step.Artifact, content, r.Step.Artifact)
				}
			} else {
				fmt.Fprintf(&b, "artifact (description, NOT a file path): %s\n", r.Step.Artifact)
			}
		}
		if r.OK {
			if r.Output != "" {
				fmt.Fprintf(&b, "summary: %s\n", r.Output)
			}
		} else if r.Err != nil {
			fmt.Fprintf(&b, "error: %v\n", r.Err)
		}
	}
	return b.String()
}
