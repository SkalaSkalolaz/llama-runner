package orchestrator

import (
	"context"
	"time"
)

// Этот модуль отвечает за одно: прогон не должен ждать команд от контроллера,
// которого больше нет. Без него waitCommand/waitPause блокировались бы навсегда
// (Slack-бот умер — retry/skip/abort прислать некому).

// controllerPollInterval — частота проверки живости контроллера.
// var, а не const: тесты укорачивают интервал.
var controllerPollInterval = 2 * time.Second

// WatchController прерывает прогон, когда внешний контроллер перестаёт быть
// живым. Реализовано через штатный Abort(): он будит и приостановленный прогон
// (Resume внутри), и ожидание команды (signalWake), поэтому семантика прогона,
// журнал и существующие тесты не меняются.
//
// nil-safe: без Alive возвращается no-op. Возвращённую функцию нужно вызвать
// (обычно через defer) — она останавливает watchdog и ждёт его выхода.
func (c *Control) WatchController(ctx context.Context) func() {
	if c == nil || c.Alive == nil {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(controllerPollInterval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if c.Aborted() {
					return // прогон уже прерван — следить больше не за чем
				}
				if !c.Alive() {
					c.Abort()
					return
				}
			}
		}
	}()
	return func() { cancel(); <-done }
}
