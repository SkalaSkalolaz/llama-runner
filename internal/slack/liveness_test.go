package slack

import "testing"

func TestBotAlive_BeforeRunAndAfterStop(t *testing.T) {
	var b Bot // zero value: NewBot не нужен, сеть не трогается
	if !b.Alive() {
		t.Error("до Run бот считается живым")
	}
	b.markStopped()
	if b.Alive() {
		t.Error("после остановки цикла бот не жив")
	}
}
