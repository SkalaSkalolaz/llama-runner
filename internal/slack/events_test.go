package slack

import (
	"strings"
	"testing"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
	"github.com/SkalaSkalolaz/llama-runner/internal/planner"
)

func TestEventsHandlerLifecycle(t *testing.T) {
	notify := &mockNotifier{}
	status := &StatusInfo{}
	h := NewEventsHandler(notify, status)

	h.OnRunStarted("my task", planner.Plan{Steps: []planner.Step{
		{ID: "1", Goal: "g1"},
		{ID: "2", Goal: "g2"},
	}})
	if notify.count() != 1 {
		t.Fatalf("OnRunStarted must post one message, got %d", notify.count())
	}
	if !strings.Contains(notify.last(), "my task") {
		t.Errorf("run started must mention the task, got %q", notify.last())
	}

	h.OnStepStarted(planner.Step{ID: "1", Goal: "g1"}, "coder", 1, 2)
	if !strings.Contains(notify.last(), "g1") {
		t.Errorf("step started must mention the goal, got %q", notify.last())
	}

	h.OnStepFinished(orchestrator.StepResult{
		Step: planner.Step{ID: "1"},
		OK:   true,
	})
	if len(notify.lastButtons()) != 0 {
		t.Error("a successful step must not carry buttons")
	}

	h.OnStepFinished(orchestrator.StepResult{
		Step: planner.Step{ID: "2"},
		OK:   false,
		Err:  errBoom,
	})
	// A failed step must carry Retry/Skip/Abort buttons.
	btns := notify.lastButtons()
	if len(btns) != 3 {
		t.Fatalf("a failed step must carry 3 buttons, got %d", len(btns))
	}
	if btns[0] != "retry:2" || btns[1] != "skip:2" || btns[2] != "abort" {
		t.Errorf("failed step buttons = %v, want [retry:2 skip:2 abort]", btns)
	}

	h.OnRunCompleted(orchestrator.Result{
		Steps: []orchestrator.StepResult{
			{Step: planner.Step{ID: "1"}, OK: true},
			{Step: planner.Step{ID: "2"}, OK: false},
		},
		Duration: 5 * time.Second,
	})
	if notify.count() == 0 {
		t.Error("OnRunCompleted must post a summary")
	}
}

func TestEventsHandlerStatusTracking(t *testing.T) {
	notify := &mockNotifier{}
	status := &StatusInfo{}
	h := NewEventsHandler(notify, status)

	h.OnRunStarted("task", planner.Plan{Steps: []planner.Step{{ID: "1"}, {ID: "2"}}})
	st := status.Snapshot()
	if st.Task != "task" || st.StepTotal != 2 || !st.Running {
		t.Errorf("after OnRunStarted status = %+v", st)
	}

	h.OnStepStarted(planner.Step{ID: "1"}, "coder", 1, 2)
	st = status.Snapshot()
	if st.CurrentStep != "1" || st.CurrentAlia != "coder" {
		t.Errorf("after OnStepStarted status = %+v", st)
	}

	h.OnStepFinished(orchestrator.StepResult{Step: planner.Step{ID: "1"}, OK: true})
	st = status.Snapshot()
	if st.StepDone != 1 {
		t.Errorf("after one finished step StepDone = %d, want 1", st.StepDone)
	}

	h.OnRunCompleted(orchestrator.Result{Steps: []orchestrator.StepResult{{Step: planner.Step{ID: "1"}, OK: true}}})
	st = status.Snapshot()
	if st.Running {
		t.Error("after OnRunCompleted the run must not be running")
	}
}

func TestEventsHandlerNilNotifier(t *testing.T) {
	// A nil Notifier must not panic (the bot may post before it is wired).
	h := NewEventsHandler(nil, nil)
	h.OnRunStarted("t", planner.Plan{Steps: []planner.Step{{ID: "1"}}})
	h.OnStepStarted(planner.Step{ID: "1"}, "coder", 1, 1)
	h.OnStepFinished(orchestrator.StepResult{Step: planner.Step{ID: "1"}, OK: true})
	h.OnRunCompleted(orchestrator.Result{})
}

func TestEventsHandlerImplementsHooks(t *testing.T) {
	// Compile-time assertion lives in events.go; this guards against drift.
	var _ orchestrator.Hooks = NewEventsHandler(&mockNotifier{}, nil)
}
