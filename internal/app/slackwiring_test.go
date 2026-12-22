package app

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
	"github.com/SkalaSkalolaz/llama-runner/internal/slack"
)

// recordingNotifier is a test double for slack.Notifier: it records every
// message posted through it so the wiring test can assert the lifecycle
// events reached the bot.
type recordingNotifier struct {
	mu   sync.Mutex
	msgs []string
}

func (n *recordingNotifier) Send(text string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.msgs = append(n.msgs, text)
	return nil
}

func (n *recordingNotifier) SendWithButtons(text string, buttons []slack.Button) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.msgs = append(n.msgs, text)
	return nil
}

func (n *recordingNotifier) all() []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return append([]string(nil), n.msgs...)
}

// TestRunExecute_SlackWiringEventsReachNotifier is the seam test for the
// AUTO wiring: with a Control and an EventsHandler installed, the orchestrator
// lifecycle events must reach the Notifier (run started, step started, step
// finished, run completed) and the shared StatusInfo must reflect progress.
//
// The bot itself is not constructed here — the test exercises the exact
// objects run.go's AUTO branch builds (Control + StatusInfo + AutoAdapter +
// EventsHandler) and hands to runExecute, proving the Options.Hooks/Control
// wiring end to end without a Slack connection.
func TestRunExecute_SlackWiringEventsReachNotifier(t *testing.T) {
	srv := planUpstream(t, `{"steps":[{"id":"1","role":"coder","goal":"g","alias":"auto"}]}`)
	cfg := planOnlyCfg()
	cfg.PlanOnly = false // execute, not dry-run

	notify := &recordingNotifier{}
	ctrl := orchestrator.NewControl()
	status := &slack.StatusInfo{}
	hooks := slack.NewEventsHandler(notify, status)

	var out, errb bytes.Buffer
	code := runExecute(context.Background(), cfg, t.TempDir(), srv.URL, nil,
		scriptCmdRunner{script: "echo ok"}, &out, &errb, hooks, ctrl)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %s", code, errb.String())
	}

	msgs := notify.all()
	joined := strings.Join(msgs, "\n")
	// Run started, step started, step finished, run completed — at least
	// four announcements for a one-step plan.
	if len(msgs) < 4 {
		t.Errorf("expected at least 4 notifications (run started, step started, step finished, run completed), got %d: %q", len(msgs), joined)
	}
	// StatusInfo must reflect the completed run.
	snap := status.Snapshot()
	if snap.StepTotal != 1 {
		t.Errorf("status.StepTotal = %d, want 1", snap.StepTotal)
	}
	if snap.Running {
		t.Error("status.Running = true after the run finished, want false")
	}
}

// TestRunExecute_NilHooksNoNotifications ensures the wiring is inert without
// the integration: nil hooks and nil control must not panic and must run the
// plan normally.
func TestRunExecute_NilHooksNoNotifications(t *testing.T) {
	srv := planUpstream(t, `{"steps":[{"id":"1","role":"coder","goal":"g","alias":"auto"}]}`)
	cfg := planOnlyCfg()
	cfg.PlanOnly = false
	var out, errb bytes.Buffer
	code := runExecute(context.Background(), cfg, t.TempDir(), srv.URL, nil,
		scriptCmdRunner{script: "echo ok"}, &out, &errb, nil, nil)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %s", code, errb.String())
	}
}

// errSeamStop is the sentinel the seam test's fake constructor returns.
var errSeamStop = errors.New("seam stop")

// TestStartSlackBot_SeamForwardsConfig verifies the construction seam: a
// replaced newSlackBot receives the slack config fields, the adapter and the
// mode, and a construction error propagates to the caller (so the bot is
// never launched on a bad config). The log writer must reach both
// BotConfig.Stderr and BotConfig.Audit — the bot's runtime diagnostics go to
// the slack.log sink, never to the process stderr (the TUI's).
func TestStartSlackBot_SeamForwardsConfig(t *testing.T) {
	var gotCfg slack.BotConfig
	var gotMode slack.Mode
	var gotAdapter slack.Adapter
	orig := newSlackBot
	t.Cleanup(func() { newSlackBot = orig })

	newSlackBot = func(cfg slack.BotConfig, adapter slack.Adapter, mode slack.Mode) (*slack.Bot, error) {
		gotCfg, gotAdapter, gotMode = cfg, adapter, mode
		return nil, errSeamStop
	}

	cfg := &config.Config{
		SlackToken:    "xoxb-test",
		SlackAppToken: "xapp-test",
		SlackChannel:  "C123",
	}
	adapter := slack.NewAutoAdapter(nil, nil)
	logWriter := &bytes.Buffer{}
	_, _, err := startSlackBot(context.Background(), cfg, adapter, slack.ModeAuto, &bytes.Buffer{}, logWriter)
	if !errors.Is(err, errSeamStop) {
		t.Fatalf("err = %v, want errSeamStop", err)
	}
	if gotCfg.Token != "xoxb-test" || gotCfg.AppToken != "xapp-test" || gotCfg.Channel != "C123" {
		t.Errorf("bot cfg = %+v, want the slack fields forwarded", gotCfg)
	}
	if gotCfg.Stderr != io.Writer(logWriter) {
		t.Errorf("bot cfg.Stderr = %v, want the log writer", gotCfg.Stderr)
	}
	if gotCfg.Audit != io.Writer(logWriter) {
		t.Errorf("bot cfg.Audit = %v, want the log writer", gotCfg.Audit)
	}
	if gotMode != slack.ModeAuto {
		t.Errorf("mode = %v, want ModeAuto", gotMode)
	}
	if gotAdapter != adapter {
		t.Errorf("adapter = %v, want the adapter forwarded", gotAdapter)
	}
}
