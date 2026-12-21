package slack

import (
	"bytes"
	"strings"
	"testing"

	"github.com/slack-go/slack"
)

func TestNewBotValidation(t *testing.T) {
	adapter := &mockAdapter{}
	cases := []struct {
		name string
		cfg  BotConfig
	}{
		{"missing bot token", BotConfig{AppToken: "xapp-1", Channel: "C1"}},
		{"missing app token", BotConfig{Token: "xoxb-1", Channel: "C1"}},
		{"missing channel", BotConfig{Token: "xoxb-1", AppToken: "xapp-1"}},
		{"blank tokens", BotConfig{Token: "  ", AppToken: " ", Channel: " "}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := NewBot(c.cfg, adapter, ModeAuto); err == nil {
				t.Errorf("NewBot(%s) must return an error", c.name)
			}
		})
	}
}

func TestNewBotSuccess(t *testing.T) {
	adapter := &mockAdapter{}
	var stderr bytes.Buffer
	b, err := NewBot(BotConfig{
		Token:        "xoxb-1",
		AppToken:     "xapp-1",
		Channel:      "C123",
		AllowedUsers: []string{"U1", "U2", " ", "U1"},
		Stderr:       &stderr,
	}, adapter, ModeAuto)
	if err != nil {
		t.Fatalf("NewBot returned %v", err)
	}
	if b.channel != "C123" {
		t.Errorf("channel = %q, want C123", b.channel)
	}
	if b.mode != ModeAuto {
		t.Errorf("mode = %v, want ModeAuto", b.mode)
	}
	// Allowlist: trimmed, deduplicated, blanks dropped.
	if len(b.users) != 2 || !b.users["U1"] || !b.users["U2"] {
		t.Errorf("users = %v, want {U1 U2}", b.users)
	}
	// A non-empty allowlist must NOT warn.
	if stderr.Len() != 0 {
		t.Errorf("non-empty allowlist must not warn, stderr = %q", stderr.String())
	}
	// The dispatcher must be wired to the same adapter and notifier.
	if b.dispatcher == nil {
		t.Fatal("dispatcher must be built")
	}
	if b.dispatcher.adapter != adapter {
		t.Error("dispatcher must use the provided adapter")
	}
}

func TestNewBotEmptyAllowlistWarns(t *testing.T) {
	var stderr bytes.Buffer
	_, err := NewBot(BotConfig{
		Token:    "xoxb-1",
		AppToken: "xapp-1",
		Channel:  "C1",
		Stderr:   &stderr,
	}, &mockAdapter{}, ModeChat)
	if err != nil {
		t.Fatalf("NewBot returned %v", err)
	}
	if !strings.Contains(stderr.String(), "allowed-users") && !strings.Contains(stderr.String(), "всем") {
		t.Errorf("empty allowlist must warn, stderr = %q", stderr.String())
	}
}

func TestNewBotNilStderr(t *testing.T) {
	// A nil Stderr must not panic (warnings go to io.Discard).
	_, err := NewBot(BotConfig{Token: "xoxb-1", AppToken: "xapp-1", Channel: "C1"}, &mockAdapter{}, ModeAuto)
	if err != nil {
		t.Fatalf("NewBot returned %v", err)
	}
}

func TestFirstActionValue(t *testing.T) {
	cases := []struct {
		name string
		ic   slack.InteractionCallback
		want string
	}{
		{
			"single action",
			slack.InteractionCallback{ActionCallback: slack.ActionCallbacks{
				BlockActions: []*slack.BlockAction{{Value: "retry:3"}},
			}},
			"retry:3",
		},
		{
			"first of many",
			slack.InteractionCallback{ActionCallback: slack.ActionCallbacks{
				BlockActions: []*slack.BlockAction{{Value: "skip:1"}, {Value: "abort"}},
			}},
			"skip:1",
		},
		{
			"empty value skipped",
			slack.InteractionCallback{ActionCallback: slack.ActionCallbacks{
				BlockActions: []*slack.BlockAction{{Value: ""}, {Value: "abort"}},
			}},
			"abort",
		},
		{
			"no actions",
			slack.InteractionCallback{},
			"",
		},
		{
			"nil action pointer",
			slack.InteractionCallback{ActionCallback: slack.ActionCallbacks{
				BlockActions: []*slack.BlockAction{nil, {Value: "abort"}},
			}},
			"abort",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := firstActionValue(c.ic); got != c.want {
				t.Errorf("firstActionValue = %q, want %q", got, c.want)
			}
		})
	}
}

func TestModeString(t *testing.T) {
	if ModeAuto.String() != "auto" {
		t.Errorf("ModeAuto.String() = %q", ModeAuto.String())
	}
	if ModeChat.String() != "chat" {
		t.Errorf("ModeChat.String() = %q", ModeChat.String())
	}
}

func TestBotChatTurnRouting(t *testing.T) {
	newBot := func(mode Mode, users []string) *Bot {
		b, err := NewBot(BotConfig{
			Token: "xoxb-1", AppToken: "xapp-1", Channel: "C123",
			AllowedUsers: users,
		}, &mockAdapter{}, mode)
		if err != nil {
			t.Fatalf("NewBot: %v", err)
		}
		return b
	}
	chatBot := newBot(ModeChat, []string{"U1"})
	autoBot := newBot(ModeAuto, []string{"U1"})

	threadMsg := slack.MessageEvent{Msg: slack.Msg{
		Type: "message", Channel: "C123", User: "U1",
		Text: "hello", ThreadTimestamp: "111.222",
	}}

	// A valid CHAT-mode thread message from an allowed user is a turn.
	if ts, text, ok := chatBot.chatTurn(threadMsg); !ok || ts != "111.222" || text != "hello" {
		t.Errorf("chatTurn(valid) = (%q, %q, %v), want (111.222, hello, true)", ts, text, ok)
	}

	cases := []struct {
		name string
		bot  *Bot
		msg  slack.MessageEvent
	}{
		{"AUTO mode ignored", autoBot, threadMsg},
		{"no thread ignored", chatBot, slack.MessageEvent{Msg: slack.Msg{Channel: "C123", User: "U1", Text: "hi"}}},
		{"bot's own message ignored", chatBot, slack.MessageEvent{Msg: slack.Msg{Channel: "C123", User: "U1", BotID: "B1", Text: "hi", ThreadTimestamp: "111.222"}}},
		{"subtype ignored", chatBot, slack.MessageEvent{Msg: slack.Msg{Channel: "C123", User: "U1", SubType: "thread_broadcast", Text: "hi", ThreadTimestamp: "111.222"}}},
		{"other channel ignored", chatBot, slack.MessageEvent{Msg: slack.Msg{Channel: "C999", User: "U1", Text: "hi", ThreadTimestamp: "111.222"}}},
		{"disallowed user ignored", chatBot, slack.MessageEvent{Msg: slack.Msg{Channel: "C123", User: "U9", Text: "hi", ThreadTimestamp: "111.222"}}},
		{"empty text ignored", chatBot, slack.MessageEvent{Msg: slack.Msg{Channel: "C123", User: "U1", Text: "   ", ThreadTimestamp: "111.222"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, _, ok := c.bot.chatTurn(c.msg); ok {
				t.Errorf("chatTurn(%s) = ok, want false", c.name)
			}
		})
	}
}
