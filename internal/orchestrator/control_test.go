package orchestrator

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/planner"
)

// recordingHooks is a test double for Hooks. It appends a human-readable
// event per callback (so order can be asserted) and exposes two channels:
// started, signalled on the first OnRunStarted, and results, which
// accumulates every OnStepFinished result. Tests use waitForStepFinished to
// synchronise with the scheduling goroutine (e.g. queue a Retry the moment a
// step fails). The results channel accumulates rather than handing off, so a
// result that fires before a test starts waiting is never lost.
type recordingHooks struct {
	mu      sync.Mutex
	events  []string
	started chan struct{}
	results chan StepResult
}

func newRecordingHooks() *recordingHooks {
	return &recordingHooks{
		started: make(chan struct{}, 1),
		results: make(chan StepResult, 64),
	}
}

func (h *recordingHooks) add(s string) {
	h.mu.Lock()
	h.events = append(h.events, s)
	h.mu.Unlock()
}

func (h *recordingHooks) snapshot() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.events...)
}

func (h *recordingHooks) OnRunStarted(task string, plan planner.Plan) {
	h.add(fmt.Sprintf("run-started:%d", len(plan.Steps)))
	select {
	case h.started <- struct{}{}:
	default:
	}
}

func (h *recordingHooks) OnStepStarted(step planner.Step, alias string, index, total int) {
	h.add(fmt.Sprintf("step-started:%s:%d/%d", step.ID, index, total))
}

func (h *recordingHooks) OnStepFinished(result StepResult) {
	status := "ok"
	if !result.OK {
		status = "fail"
	}
	h.add(fmt.Sprintf("step-finished:%s:%s", result.Step.ID, status))
	select {
	case h.results <- result:
	default:
		// Buffer full — only possible with >64 finished steps, which no
		// test here produces.
	}
}

func (h *recordingHooks) OnRunCompleted(result Result) {
	state := "ok"
	if result.Failed {
		state = "fail"
	}
	h.add("run-completed:" + state)
}

// waitForStepFinished reads from the accumulating results channel until a
// result for the given step ID arrives, failing the test on timeout. Results
// for other steps are consumed and discarded.
func waitForStepFinished(t *testing.T, h *recordingHooks, id string, timeout time.Duration) StepResult {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case r := <-h.results:
			if r.Step.ID == id {
				return r
			}
		case <-deadline:
			t.Fatalf("timed out waiting for step %q to finish", id)
		}
	}
}

func TestRun_HooksLifecycle(t *testing.T) {
	opts := baseOpts(t, "true")
	h := newRecordingHooks()
	opts.Hooks = h
	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
		{ID: "2", Role: "tester", Goal: "g", Alias: "auto", DependsOn: []string{"1"}},
	}}
	res := Run(context.Background(), plan, opts)
	if res.Failed {
		t.Fatalf("run failed: %+v", res.Steps)
	}
	want := []string{
		"run-started:2",
		"step-started:1:1/2",
		"step-finished:1:ok",
		"step-started:2:2/2",
		"step-finished:2:ok",
		"run-completed:ok",
	}
	got := h.snapshot()
	if len(got) != len(want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestRun_NilHooksAndNilControlUnchanged(t *testing.T) {
	// Existing behaviour: no Hooks, no Control. A failing step stops the run.
	opts := baseOpts(t, "exit 3")
	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
		{ID: "2", Role: "tester", Goal: "g", Alias: "auto", DependsOn: []string{"1"}},
	}}
	res := Run(context.Background(), plan, opts)
	if !res.Failed || len(res.Steps) != 1 {
		t.Fatalf("res = %+v, want a failed run with 1 step", res)
	}
}

func TestControl_PauseBlocksUntilResume(t *testing.T) {
	opts := baseOpts(t, "true")
	h := newRecordingHooks()
	opts.Hooks = h
	ctrl := NewControl()
	opts.Control = ctrl
	ctrl.Pause()

	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
	}}

	done := make(chan Result, 1)
	go func() { done <- Run(context.Background(), plan, opts) }()

	// The run starts (OnRunStarted fires before the pause gate), then blocks.
	select {
	case <-h.started:
	case <-time.After(2 * time.Second):
		t.Fatal("run never started")
	}
	// Give the scheduler a moment to reach waitPause, then confirm it is stuck.
	time.Sleep(150 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("run completed while paused")
	default:
	}
	if !ctrl.Paused() {
		t.Error("control should report paused")
	}

	ctrl.Resume()
	select {
	case res := <-done:
		if res.Failed {
			t.Fatalf("run failed after resume: %+v", res.Steps)
		}
		if len(res.Steps) != 1 || !res.Steps[0].OK {
			t.Errorf("steps = %+v, want one OK step", res.Steps)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run did not complete after resume")
	}
}

func TestControl_AbortBeforeRunStopsImmediately(t *testing.T) {
	opts := baseOpts(t, "true")
	ctrl := NewControl()
	opts.Control = ctrl
	ctrl.Abort()

	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
	}}
	res := Run(context.Background(), plan, opts)
	if !res.Failed {
		t.Error("an aborted run must be reported as failed")
	}
	if len(res.Steps) != 0 {
		t.Errorf("steps = %+v, want none (aborted before the first wave)", res.Steps)
	}
}

func TestControl_AbortWakesPausedRun(t *testing.T) {
	opts := baseOpts(t, "true")
	h := newRecordingHooks()
	opts.Hooks = h
	ctrl := NewControl()
	opts.Control = ctrl
	ctrl.Pause()

	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
	}}
	done := make(chan Result, 1)
	go func() { done <- Run(context.Background(), plan, opts) }()

	select {
	case <-h.started:
	case <-time.After(2 * time.Second):
		t.Fatal("run never started")
	}
	time.Sleep(150 * time.Millisecond) // let it reach waitPause

	ctrl.Abort() // must wake the paused run and stop it
	select {
	case res := <-done:
		if !res.Failed {
			t.Error("an aborted run must be reported as failed")
		}
		if len(res.Steps) != 0 {
			t.Errorf("steps = %+v, want none", res.Steps)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("abort did not wake the paused run")
	}
}

func TestControl_RetryRequeuesFailedStep(t *testing.T) {
	// Step 1 fails on its first attempt (creates a marker, exits non-zero)
	// and succeeds on the retry (marker present). Step 2 depends on step 1.
	marker := filepath.Join(t.TempDir(), "marker")
	script := fmt.Sprintf(
		`if [ -f %q ]; then echo recovered; else touch %q; exit 3; fi`, marker, marker)

	opts := baseOpts(t, script)
	h := newRecordingHooks()
	opts.Hooks = h
	ctrl := NewControl()
	opts.Control = ctrl

	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
		{ID: "2", Role: "tester", Goal: "g", Alias: "auto", DependsOn: []string{"1"}},
	}}

	done := make(chan Result, 1)
	go func() { done <- Run(context.Background(), plan, opts) }()

	// Wait for step 1 to fail, then ask for a retry. The run is blocked in
	// waitCommand at this point, so the retry wakes it and step 1 re-runs.
	waitForStepFinished(t, h, "1", 5*time.Second)
	ctrl.Retry("1")

	select {
	case res := <-done:
		if res.Failed {
			t.Fatalf("run failed after retry: %+v", res.Steps)
		}
		if len(res.Steps) != 2 {
			t.Fatalf("steps = %d, want 2", len(res.Steps))
		}
		for _, r := range res.Steps {
			if !r.OK {
				t.Errorf("step %s not OK: %+v", r.Step.ID, r)
			}
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not recover after retry")
	}
}

func TestControl_SkipMarksStepDoneAndDependentsProceed(t *testing.T) {
	// Step 1 fails on its first (only) attempt: it creates a marker file and
	// exits non-zero. Step 2 sees the marker and succeeds. The controller
	// skips step 1, so the run must NOT stop: step 2 (which depends on 1)
	// proceeds and the overall run is not "failed" because the failure was
	// deliberately bypassed. A marker file (rather than a goal-content
	// branch) is used because the prior block embeds step 1's goal into
	// step 2's prompt, so a goal marker would leak into step 2.
	marker := filepath.Join(t.TempDir(), "marker")
	script := fmt.Sprintf(
		`if [ -f %q ]; then echo done; else touch %q; exit 3; fi`, marker, marker)
	opts := baseOpts(t, script)
	h := newRecordingHooks()
	opts.Hooks = h
	ctrl := NewControl()
	opts.Control = ctrl

	plan := planner.Plan{Steps: []planner.Step{
		{ID: "1", Role: "coder", Goal: "g", Alias: "auto"},
		{ID: "2", Role: "tester", Goal: "g", Alias: "auto", DependsOn: []string{"1"}},
	}}

	done := make(chan Result, 1)
	go func() { done <- Run(context.Background(), plan, opts) }()

	waitForStepFinished(t, h, "1", 5*time.Second)
	ctrl.Skip("1")

	select {
	case res := <-done:
		if res.Failed {
			t.Fatalf("run failed after skip: %+v", res.Steps)
		}
		byID := map[string]StepResult{}
		for _, r := range res.Steps {
			byID[r.Step.ID] = r
		}
		skipped, ok := byID["1"]
		if !ok {
			t.Fatal("skipped step 1 missing from results")
		}
		if skipped.OK {
			t.Error("skipped step must not be OK")
		}
		if skipped.Err == nil {
			t.Error("skipped step must carry an error")
		}
		if second, ok := byID["2"]; !ok || !second.OK {
			t.Errorf("dependent step 2 = %+v, want it to run and succeed", second)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run did not proceed after skip")
	}
}

func TestControl_WaitCommandReturnsOnContextCancel(t *testing.T) {
	ctrl := NewControl()
	ctx, cancel := context.WithCancel(context.Background())
	// Cancel after a short delay; waitCommand must unblock with ctx.Err().
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	err := ctrl.waitCommand(ctx)
	if err == nil {
		t.Fatal("waitCommand must return an error when ctx is cancelled")
	}
}

// TestControl_WaitCommandWakesOnCommand ensures a queued command releases a
// blocked waitCommand (the primitive behind Retry/Skip after a failure).
func TestControl_WaitCommandWakesOnCommand(t *testing.T) {
	ctrl := NewControl()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		time.Sleep(50 * time.Millisecond)
		ctrl.Retry("1")
	}()
	if err := ctrl.waitCommand(ctx); err != nil {
		t.Fatalf("waitCommand returned %v, want nil after a command", err)
	}
	// The command must still be drainable afterwards.
	cmds := ctrl.drainCommands()
	if len(cmds) != 1 || cmds[0].kind != cmdRetry || cmds[0].stepID != "1" {
		t.Errorf("drained = %+v, want one retry for step 1", cmds)
	}
}

// TestControl_ResetClearsState ensures Reset returns a Control to its fresh
// state: the interactive auto loop reuses one Control across runs, and a
// leftover Abort from a previous run would stop the next one immediately.
func TestControl_ResetClearsState(t *testing.T) {
	ctrl := NewControl()
	ctrl.Pause()
	ctrl.Abort()
	ctrl.Retry("1")
	ctrl.Skip("2")

	ctrl.Reset()

	if ctrl.Paused() {
		t.Error("Paused() = true after Reset, want false")
	}
	if ctrl.Aborted() {
		t.Error("Aborted() = true after Reset, want false")
	}
	if cmds := ctrl.drainCommands(); len(cmds) != 0 {
		t.Errorf("drainCommands() = %+v after Reset, want empty", cmds)
	}
	select {
	case <-ctrl.wake:
		t.Error("wake channel still signalled after Reset, want drained")
	default:
	}
	// A fresh Control must still work after Reset.
	ctrl.Pause()
	if !ctrl.Paused() {
		t.Error("Pause() after Reset did not take effect")
	}
}
