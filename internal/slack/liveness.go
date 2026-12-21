package slack

import "sync/atomic"

// liveness отслеживает, работает ли цикл Socket Mode. Встраивается в Bot,
// поэтому Bot.Alive() появляется без изменения сигнатур NewBot/Run.
//
// До старта Run бот считается живым (оптимистично): иначе watchdog
// оркестратора прервал бы прогон раньше, чем бот успел подключиться.
type liveness struct {
	stopped atomic.Bool
}

func (l *liveness) Alive() bool { return !l.stopped.Load() }

func (l *liveness) markStopped() { l.stopped.Store(true) }
