package orchestrator

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func shrinkPoll(t *testing.T) {
	t.Helper()
	old := controllerPollInterval
	controllerPollInterval = 5 * time.Millisecond
	t.Cleanup(func() { controllerPollInterval = old })
}

func waitFlag(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
}

func TestWatchController_AbortsWhenControllerDies(t *testing.T) {
	shrinkPoll(t)
	c := NewControl()
	var dead atomic.Bool
	c.Alive = func() bool { return !dead.Load() }
	stop := c.WatchController(context.Background())
	defer stop()
	dead.Store(true)
	waitFlag(t, c.Aborted)
	if !c.Aborted() {
		t.Fatal("смерть контроллера должна прерывать прогон")
	}
}

func TestWatchController_ReleasesPausedRun(t *testing.T) {
	shrinkPoll(t)
	c := NewControl()
	var dead atomic.Bool
	c.Alive = func() bool { return !dead.Load() }
	c.Pause()
	stop := c.WatchController(context.Background())
	defer stop()
	dead.Store(true)
	waitFlag(t, func() bool { return !c.Paused() })
	if c.Paused() {
		t.Fatal("приостановленный прогон должен выйти из паузы")
	}
}

func TestWatchController_NilAliveKeepsOldBehaviour(t *testing.T) {
	shrinkPoll(t)
	c := NewControl()
	stop := c.WatchController(context.Background())
	defer stop()
	time.Sleep(30 * time.Millisecond)
	if c.Aborted() {
		t.Error("без Alive watchdog не должен ничего делать")
	}
}

func TestWatchController_LiveControllerNotAborted(t *testing.T) {
	shrinkPoll(t)
	c := NewControl()
	c.Alive = func() bool { return true }
	stop := c.WatchController(context.Background())
	defer stop()
	time.Sleep(50 * time.Millisecond)
	if c.Aborted() {
		t.Error("живой контроллер не должен прерывать прогон")
	}
}
