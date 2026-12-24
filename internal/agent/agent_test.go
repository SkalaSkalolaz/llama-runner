package agent

import (
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/agentkind"
	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// envMap collects KEY=VALUE pairs, last occurrence winning. Unlike the cli
// helper it does not fail on duplicates: BuildClaudeEnv layers the menu on
// top of an inherited environment, and the effective value is the last one.
func envMap(env []string) map[string]string {
	m := make(map[string]string, len(env))
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return m
}

func TestNew_SelectsImplementation(t *testing.T) {
	if got := New(KindOpenCode).Kind(); got != KindOpenCode {
		t.Errorf("New(opencode).Kind() = %q", got)
	}
	if got := New(KindClaude).Kind(); got != KindClaude {
		t.Errorf("New(claude).Kind() = %q", got)
	}
	// An unset kind must fall back to the default frontend, never panic.
	if got := New(Kind("")).Kind(); got != KindOpenCode {
		t.Errorf("New(\"\").Kind() = %q, want opencode", got)
	}
}

// agent.Kind is an alias, not a copy: cli resolves the kind through
// agentkind while app/orchestrator use agent, and the two must agree.
func TestKindAliasesMatchAgentkind(t *testing.T) {
	if KindOpenCode != agentkind.KindOpenCode || KindClaude != agentkind.KindClaude {
		t.Fatal("agent kinds diverged from agentkind")
	}
	for _, in := range []string{"", "opencode", "claude", "bogus"} {
		a, aerr := ParseKind(in)
		b, berr := agentkind.ParseKind(in)
		if a != b || (aerr == nil) != (berr == nil) {
			t.Errorf("ParseKind(%q): agent=(%q,%v) agentkind=(%q,%v)", in, a, aerr, b, berr)
		}
	}
	if DefaultBin(KindClaude) != agentkind.DefaultBin(agentkind.KindClaude) {
		t.Error("DefaultBin delegation broken")
	}
}

func TestBinName(t *testing.T) {
	if got := binName(nil, KindClaude); got != "claude" {
		t.Errorf("nil cfg: %q, want claude", got)
	}
	if got := binName(&config.Config{}, KindOpenCode); got != "opencode" {
		t.Errorf("empty bin: %q, want opencode", got)
	}
	cfg := &config.Config{ClaudeBin: "/opt/bin/my-agent"}
	for _, k := range []Kind{KindOpenCode, KindClaude} {
		if got := binName(cfg, k); got != "/opt/bin/my-agent" {
			t.Errorf("kind %q: explicit bin lost: %q", k, got)
		}
	}
}
