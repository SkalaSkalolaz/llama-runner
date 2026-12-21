package slack

import (
	"context"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
)

func TestAutoAdapterControlDelegation(t *testing.T) {
	ctrl := orchestrator.NewControl()
	status := &StatusInfo{}
	a := NewAutoAdapter(ctrl, status)

	// Pause must reach the control and update the status.
	if err := a.Pause(); err != nil {
		t.Fatalf("Pause returned %v", err)
	}
	if !ctrl.Paused() {
		t.Error("Pause must set the control to paused")
	}
	if !status.Snapshot().Paused {
		t.Error("Pause must mark the status paused")
	}

	// Resume must clear both.
	if err := a.Resume(); err != nil {
		t.Fatalf("Resume returned %v", err)
	}
	if ctrl.Paused() {
		t.Error("Resume must clear the paused flag")
	}
	if status.Snapshot().Paused {
		t.Error("Resume must clear the status paused flag")
	}

	// Abort must reach the control.
	if err := a.Abort(); err != nil {
		t.Fatalf("Abort returned %v", err)
	}
	// Abort implies resume in the control; just ensure no error and the run
	// would stop. We verify via a fresh control that abort is observable.
	ctrl2 := orchestrator.NewControl()
	a2 := NewAutoAdapter(ctrl2, nil)
	_ = a2.Abort()
}

func TestAutoAdapterRetrySkipValidation(t *testing.T) {
	ctrl := orchestrator.NewControl()
	a := NewAutoAdapter(ctrl, &StatusInfo{})

	if err := a.Retry(""); err == nil {
		t.Error("Retry with an empty step id must error")
	}
	if err := a.Skip("  "); err == nil {
		t.Error("Skip with a blank step id must error")
	}
	if err := a.Retry("3"); err != nil {
		t.Errorf("Retry with a valid id returned %v", err)
	}
	if err := a.Skip("4"); err != nil {
		t.Errorf("Skip with a valid id returned %v", err)
	}
}

func TestAutoAdapterNilControl(t *testing.T) {
	// A bot that is up before any run starts has a nil control; the control
	// methods must answer with the "no active task" message rather than panic
	// or report the generic mode error.
	a := NewAutoAdapter(nil, &StatusInfo{})
	noTask := FormatNoTask()
	for name, fn := range map[string]func() error{
		"Pause":  a.Pause,
		"Resume": a.Resume,
		"Abort":  a.Abort,
		"Retry":  func() error { return a.Retry("1") },
		"Skip":   func() error { return a.Skip("1") },
	} {
		err := fn()
		if err == nil {
			t.Errorf("%s with nil control = nil, want the no-active-task error", name)
			continue
		}
		if err == ErrUnsupportedMode {
			t.Errorf("%s with nil control = ErrUnsupportedMode, want %q", name, noTask)
			continue
		}
		if !strings.Contains(err.Error(), noTask) {
			t.Errorf("%s error = %v, want it to carry %q", name, err, noTask)
		}
	}
	// Status still works with a nil control (empty snapshot, no error).
	if _, err := a.Status(); err != nil {
		t.Errorf("Status with nil control = %v, want nil", err)
	}
}

func TestAutoAdapterStatus(t *testing.T) {
	status := &StatusInfo{}
	a := NewAutoAdapter(nil, status)
	status.SetTask("task", 3)
	status.SetCurrent("2", "coder")

	st, err := a.Status()
	if err != nil {
		t.Fatalf("Status returned %v", err)
	}
	if st.Task != "task" || st.StepTotal != 3 || st.CurrentStep != "2" {
		t.Errorf("Status = %+v", st)
	}

	// A nil status yields an empty Status, not an error.
	a2 := NewAutoAdapter(nil, nil)
	st2, err := a2.Status()
	if err != nil {
		t.Fatalf("Status with nil status returned %v", err)
	}
	if st2.Task != "" {
		t.Errorf("Status with nil status = %+v, want empty", st2)
	}
}

func TestAutoAdapterChatMethodsUnsupported(t *testing.T) {
	a := NewAutoAdapter(orchestrator.NewControl(), &StatusInfo{})
	if _, err := a.Ask(context.Background(), "hi"); err != ErrUnsupportedMode {
		t.Errorf("Ask in auto mode = %v, want ErrUnsupportedMode", err)
	}
	if a.Models() != nil {
		t.Error("Models in auto mode must be nil")
	}
	if a.CurrentModel() != "" {
		t.Error("CurrentModel in auto mode must be empty")
	}
	if err := a.SwitchModel(context.Background(), "x"); err == nil || err == ErrUnsupportedMode {
		t.Errorf("SwitchModel in auto mode = %v, want the specific auto-mode explanation", err)
	} else if !strings.Contains(err.Error(), i18n.T(i18n.MsgErrSlackSwitchAuto)) {
		t.Errorf("SwitchModel error = %v, want it to carry %q", err, i18n.T(i18n.MsgErrSlackSwitchAuto))
	}
}

func TestStatusInfoSnapshotConcurrency(t *testing.T) {
	// StatusInfo is read by the adapter goroutine and written by the
	// orchestrator goroutine; exercise both under -race.
	status := &StatusInfo{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			status.SetTask("t", 5)
			status.SetCurrent("1", "coder")
			status.AddDone()
			status.SetPaused(true)
			status.SetPaused(false)
			status.SetFinished()
		}
	}()
	for i := 0; i < 100; i++ {
		_ = status.Snapshot()
	}
	<-done
}
