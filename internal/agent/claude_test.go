package agent

import (
	"reflect"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// The Claude path must stay byte-compatible with the pre-migration launcher:
// the orchestrator's retry tests match on the prompt being an argument, and
// the step must NOT get a process group (the TUI/step signalling contract).
func TestClaudeStep_ArgsEnvAndFlags(t *testing.T) {
	cfg := &config.Config{Alias: "coder", ClaudeBin: "claude", CtxSize: "32768", Parallel: "1"}
	l, err := New(KindClaude).Step(StepInput{
		Cfg: cfg, Home: t.TempDir(), BaseURL: "http://127.0.0.1:8080",
		WorkDir: "/work", Prompt: "do the thing", Alias: "coder",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-p", "do the thing", "--model", "coder"}
	if !reflect.DeepEqual(l.Args, want) {
		t.Errorf("Args = %v, want %v", l.Args, want)
	}
	if l.Bin != "claude" || l.Dir != "/work" {
		t.Errorf("Bin/Dir = %q/%q", l.Bin, l.Dir)
	}
	if l.NeedsTTY || l.HeadlessGroup {
		t.Errorf("claude step flags: NeedsTTY=%v HeadlessGroup=%v, want both false",
			l.NeedsTTY, l.HeadlessGroup)
	}
	if l.Cleanup != nil || l.ConfigPath != "" {
		t.Error("claude step must not generate a config")
	}
	if got := envMap(l.Env)["ANTHROPIC_BASE_URL"]; got != "http://127.0.0.1:8080" {
		t.Errorf("ANTHROPIC_BASE_URL = %q", got)
	}
}

func TestClaudeInteractive_MCPFlagsAndTTY(t *testing.T) {
	cfg := &config.Config{Alias: "auto", ClaudeBin: "claude", McpStrict: true}
	l, err := New(KindClaude).Interactive(InteractiveInput{
		Cfg: cfg, Home: t.TempDir(), BaseURL: "http://127.0.0.1:8082",
		WorkDir: "/work", MCPConfigPath: "/tmp/mcp.json",
	})
	if err != nil {
		t.Fatal(err)
	}
	joined := ""
	for _, a := range l.Args {
		joined += a + " "
	}
	for _, want := range []string{"--model auto", "--mcp-config /tmp/mcp.json", "--strict-mcp-config"} {
		if !contains(joined, want) {
			t.Errorf("Args %v missing %q", l.Args, want)
		}
	}
	if !l.NeedsTTY {
		t.Error("interactive Claude Code needs a terminal")
	}
	if l.HeadlessGroup {
		t.Error("a TUI must not get its own process group (SIGTTIN)")
	}
}

func contains(hay, needle string) bool {
	return len(hay) >= len(needle) && (hay == needle ||
		len(needle) == 0 || indexOf(hay, needle) >= 0)
}

func indexOf(hay, needle string) int {
	for i := 0; i+len(needle) <= len(hay); i++ {
		if hay[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
