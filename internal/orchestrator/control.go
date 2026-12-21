package orchestrator

import (
	"context"
	"sync"
	"sync/atomic"
)

// Control allows external (e.g. Slack) control of a running orchestrator.
// It is safe for concurrent use: commands are sent from another goroutine
// (the Slack bot) and consumed by the scheduling goroutine between waves.
//
// The scheduling goroutine polls Control at three points per iteration:
//  1. waitPause — blocks while paused, wakes on Resume/Abort/ctx cancel;
//  2. drainCommands — returns queued retry/skip commands (non-blocking);
//  3. Aborted — checked alongside ctx.Err() to stop the run.
//
// A nil *Control in Options disables all external control; the run behaves
// exactly as before.
type Control struct {
	pause    atomic.Bool
	abort    atomic.Bool
	Alive    func() bool
	mu       sync.Mutex
	resumeCh chan struct{} // closed on Resume/Abort to wake waitPause
	cmds     chan controlCmd
	wake     chan struct{} // buffered(1): signals "a command or abort is pending"
}

type controlCmdKind int

const (
	cmdRetry controlCmdKind = iota
	cmdSkip
)

type controlCmd struct {
	kind   controlCmdKind
	stepID string
}

// NewControl returns a Control ready for use. The resume channel starts
// OPEN: a run that is never paused never reads it (waitPause's loop is gated
// on pause==false), and a paused run blocks on it until Resume/Abort closes
// it. Resume replaces the closed channel with a fresh open one, so repeated
// pause/resume cycles never close the same channel twice.
func NewControl() *Control {
	return &Control{
		resumeCh: make(chan struct{}),
		cmds:     make(chan controlCmd, 32),
		wake:     make(chan struct{}, 1),
	}
}

// signalWake records that a command or abort is pending, so a goroutine
// blocked in waitCommand wakes up. Non-blocking: the channel is buffered(1),
// so extra signals while one is already pending are dropped — the consumer
// drains all queued commands anyway.
func (c *Control) signalWake() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// Pause stops the scheduling of new waves. The current wave (if any) runs to
// completion; the next wave waits for Resume or Abort.
func (c *Control) Pause() { c.pause.Store(true) }

// Resume wakes a paused run and allows the next wave to start. It closes the
// current resume channel (waking any goroutine blocked in waitPause) and
// installs a fresh open one, so the next Pause/Resume cycle has a channel to
// block on. The pause flag and the channel swap happen under one lock, so a
// concurrent waitPause can never observe pause==true together with the
// already-replaced (open) channel and block forever.
func (c *Control) Resume() {
	c.mu.Lock()
	c.pause.Store(false)
	close(c.resumeCh)
	c.resumeCh = make(chan struct{})
	c.mu.Unlock()
}

// Abort stops the run between waves: it behaves like a context cancellation
// for the scheduling loop (the run stops, failed=true) and also wakes a
// paused loop. Steps already in flight are NOT killed — the wave they belong
// to is allowed to finish, matching the orchestrator's "no half-written
// artifacts" contract. Use Ctrl-C (ctx cancel) to kill steps mid-flight.
func (c *Control) Abort() {
	c.abort.Store(true)
	c.signalWake() // wake a run blocked in waitCommand
	c.Resume()     // wake if paused
}

// Aborted reports whether Abort was called.
func (c *Control) Aborted() bool { return c.abort.Load() }

// Paused reports whether the run is currently paused.
func (c *Control) Paused() bool { return c.pause.Load() }

// Retry queues a step for re-execution. The scheduling goroutine removes the
// step from its results between waves so it re-enters the ready set. If the
// queue is full the command is dropped (the caller can retry again).
func (c *Control) Retry(stepID string) {
	select {
	case c.cmds <- controlCmd{kind: cmdRetry, stepID: stepID}:
		c.signalWake()
	default:
	}
}

// Skip queues a step to be marked done (not OK) so its dependents can
// proceed without it. If the queue is full the command is dropped.
func (c *Control) Skip(stepID string) {
	select {
	case c.cmds <- controlCmd{kind: cmdSkip, stepID: stepID}:
		c.signalWake()
	default:
	}
}

// Reset returns the Control to its fresh state: not paused, not aborted, no
// queued commands, no pending wake. The interactive auto loop reuses one
// Control across runs (the Slack adapter holds the same pointer for the whole
// process), and without a reset a previous run's Abort would stop every
// subsequent run before its first wave.
func (c *Control) Reset() {
	c.pause.Store(false)
	c.abort.Store(false)
	c.drainCommands()
	select {
	case <-c.wake:
	default:
	}
}

// waitPause blocks while the run is paused, until Resume/Abort or ctx
// cancellation. It returns ctx.Err() if the context was cancelled while
// waiting. Safe to call when not paused (returns immediately).
//
// The pause flag and the resume channel are read under one lock, matching
// Resume's locked pause-clear + channel-swap. That pairing is what removes
// the race where a waiter could see pause==true, then read the channel Resume
// had already replaced with a fresh open one, and block on it forever.
func (c *Control) waitPause(ctx context.Context) error {
	for {
		c.mu.Lock()
		if !c.pause.Load() {
			c.mu.Unlock()
			return nil
		}
		ch := c.resumeCh
		c.mu.Unlock()
		select {
		case <-ch:
			// resumed or aborted; loop re-checks pause under the lock
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

// drainCommands returns all queued retry/skip commands without blocking.
// Called by the scheduling goroutine between waves.
func (c *Control) drainCommands() []controlCmd {
	var out []controlCmd
	for {
		select {
		case cmd := <-c.cmds:
			out = append(out, cmd)
		default:
			return out
		}
	}
}

// waitCommand blocks until a retry/skip command is queued, Abort is called,
// or ctx is cancelled. It returns ctx.Err() if the context was cancelled.
//
// The scheduling goroutine calls this after a step fails while Control is
// active, instead of stopping the run immediately: the external controller
// (e.g. the Slack bot) gets a chance to retry or skip the failed step. When
// waitCommand returns nil the caller loops back to drain the command and
// re-evaluate; an Abort surfaces as Aborted()==true at the top of the loop.
func (c *Control) waitCommand(ctx context.Context) error {
	select {
	case <-c.wake:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
