package slack

import (
	"strings"
	"testing"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
	"github.com/SkalaSkalolaz/llama-runner/internal/planner"
)

func TestMaskSecrets(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"bot token", "token is xoxb-1234567890-abcdef ok", "token is [masked] ok"},
		{"app token", "xapp-1-A0123-B0123-xyz", "[masked]"},
		{"openai key", "sk-abc123DEF", "[masked]"},
		{"user token", "xoxp-secret-value", "[masked]"},
		{"no secret", "plain text stays", "plain text stays"},
		{"multiple", "xoxb-aaa and sk-bbb", "[masked] and [masked]"},
		{"prefix only not matched", "xoxb-", "xoxb-"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := MaskSecrets(c.in); got != c.want {
				t.Errorf("MaskSecrets(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"shorter", "abc", 10, "abc"},
		{"exact", "abcde", 5, "abcde"},
		{"longer", "abcdef", 4, "abc…"},
		{"n=1", "abc", 1, "…"},
		{"rune safe", "привет", 4, "при…"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Truncate(c.in, c.n); got != c.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", c.in, c.n, got, c.want)
			}
		})
	}
}

func TestClipMasksAndTruncates(t *testing.T) {
	// A long string containing a secret must be masked and truncated.
	long := strings.Repeat("a", maxMessageLen+100)
	got := clip("sk-supersecret " + long)
	if strings.Contains(got, "sk-supersecret") {
		t.Error("clip must mask secrets")
	}
	if len([]rune(got)) > maxMessageLen {
		t.Errorf("clip must truncate to %d runes, got %d", maxMessageLen, len([]rune(got)))
	}
	if !strings.HasSuffix(got, "…") {
		t.Error("truncated clip must end with ellipsis")
	}
}

func TestFormatStatus(t *testing.T) {
	// Empty status → "no active runs" message.
	empty := FormatStatus(Status{})
	if empty == "" {
		t.Fatal("empty status must render a message")
	}

	running := FormatStatus(Status{Task: "t", Running: true, StepDone: 1, StepTotal: 3, CurrentStep: "2", CurrentAlia: "coder"})
	if !strings.Contains(running, "▶️") {
		t.Errorf("running status must show the running emoji, got %q", running)
	}

	paused := FormatStatus(Status{Task: "t", Running: true, Paused: true, StepTotal: 3})
	if !strings.Contains(paused, "⏸️") {
		t.Errorf("paused status must show the paused emoji, got %q", paused)
	}

	done := FormatStatus(Status{Task: "t", Running: false, StepDone: 3, StepTotal: 3})
	if !strings.Contains(done, "✅") {
		t.Errorf("finished status must show the done emoji, got %q", done)
	}
}

func TestFormatStepFinished(t *testing.T) {
	ok := FormatStepFinished(1, 2, orchestrator.StepResult{
		Step: planner.Step{ID: "1"},
		OK:   true,
	})
	if !strings.Contains(ok, "1") {
		t.Errorf("OK step message must mention the step, got %q", ok)
	}

	fail := FormatStepFinished(2, 2, orchestrator.StepResult{
		Step: planner.Step{ID: "2"},
		OK:   false,
		Err:  errBoom,
	})
	if !strings.Contains(fail, "boom") {
		t.Errorf("failed step message must mention the error, got %q", fail)
	}
}

var errBoom = &testErr{"boom"}

type testErr struct{ msg string }

func (e *testErr) Error() string { return e.msg }

func TestFormatWelcomeModes(t *testing.T) {
	auto := FormatWelcome(ModeAuto, "my task", 5, "")
	if !strings.Contains(auto, "my task") || !strings.Contains(auto, "5") {
		t.Errorf("auto welcome must mention task and steps, got %q", auto)
	}
	chat := FormatWelcome(ModeChat, "", 0, "qwen4-coder")
	if !strings.Contains(chat, "qwen4-coder") {
		t.Errorf("chat welcome must mention the model, got %q", chat)
	}
}

func TestFormatHelpModes(t *testing.T) {
	auto := FormatHelp(ModeAuto)
	chat := FormatHelp(ModeChat)
	if auto == "" || chat == "" {
		t.Fatal("help text must not be empty")
	}
	if auto == chat {
		t.Error("auto and chat help must differ")
	}
	if !strings.Contains(auto, "status") {
		t.Errorf("auto help must list status, got %q", auto)
	}
	if !strings.Contains(chat, "ask") {
		t.Errorf("chat help must list ask, got %q", chat)
	}
}

func TestFailButtons(t *testing.T) {
	btns := failButtons("7")
	if len(btns) != 3 {
		t.Fatalf("failButtons must return 3 buttons, got %d", len(btns))
	}
	want := []string{"retry:7", "skip:7", "abort"}
	for i, b := range btns {
		if b.Value != want[i] {
			t.Errorf("button[%d].Value = %q, want %q", i, b.Value, want[i])
		}
	}
	// The abort button must be styled danger.
	if btns[2].Style != "danger" {
		t.Errorf("abort button must be danger-styled, got %q", btns[2].Style)
	}
}

func TestFormatRunCompleted(t *testing.T) {
	got := FormatRunCompleted(3, 3, 90*time.Second)
	if !strings.Contains(got, "3") {
		t.Errorf("run completed must mention the count, got %q", got)
	}
}
