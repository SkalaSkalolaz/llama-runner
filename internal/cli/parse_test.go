package cli

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

func TestParseFlags_OpenAIForcesRestartMode(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	content := `{"profiles": {"coder": {"alias": "coder"}}}`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome(
		[]string{"-config", cfgPath, "-openai", "https://api.example.com/v1",
			"-key", "sk-test", "-model-openai", "gpt-4"},
		&buf, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.RestartMode {
		t.Error("RestartMode should be true when -openai is set")
	}
	if cfg.RouterMode {
		t.Error("RouterMode should be false when -openai forces restart")
	}
}

// TestParseFlags_RouterTuningWarning covers defect D9: in router mode the
// per-model CLI tuning flags are ignored — the router builds each model's
// parameters from the config file's profile sections, and profiles are merged
// from the file config (not the CLI) — so a single warning listing the ignored
// names is emitted instead of dropping them silently. The warning must NOT
// appear outside router mode, and must not appear when no tuning flag is given.
func TestParseFlags_RouterTuningWarning(t *testing.T) {
	t.Setenv("LC_ALL", "ru_RU.UTF-8")

	writeCfg := func(content string) (cfgPath, home string) {
		dir := t.TempDir()
		p := filepath.Join(dir, "config.json")
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p, dir
	}

	// Router mode (profiles present) + tuning flags → one warning listing them.
	routerCfg, routerHome := writeCfg(`{"profiles": {"coder": {"alias": "coder"}}}`)
	var buf bytes.Buffer
	if _, err := ParseFlagsWithHome(
		[]string{"-config", routerCfg, "-c", "4096", "-ngl", "99"}, &buf, routerHome); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "игнорируются в router-режиме") {
		t.Errorf("router mode + tuning flags: expected warning, stderr=%q", buf.String())
	}
	if !strings.Contains(buf.String(), "-c") || !strings.Contains(buf.String(), "-ngl") {
		t.Errorf("warning must list the ignored flag names (-c, -ngl), stderr=%q", buf.String())
	}

	// Router mode + no tuning flag → no warning.
	buf.Reset()
	if _, err := ParseFlagsWithHome([]string{"-config", routerCfg}, &buf, routerHome); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "игнорируются в router-режиме") {
		t.Errorf("router mode without tuning flags must not warn, stderr=%q", buf.String())
	}

	// Single-model mode (no profiles → not router) + tuning flag → no warning.
	singleCfg, singleHome := writeCfg(`{"model": "~/GGUF/m.gguf"}`)
	buf.Reset()
	if _, err := ParseFlagsWithHome(
		[]string{"-config", singleCfg, "-c", "4096"}, &buf, singleHome); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "игнорируются в router-режиме") {
		t.Errorf("single-model mode must not warn about router tuning, stderr=%q", buf.String())
	}
}

func TestParseFlags_Defaults(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	cfg, err := ParseFlags([]string{}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Host != "127.0.0.1" {
		t.Errorf("Host = %q", cfg.Host)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q", cfg.Port)
	}
	if !cfg.Jinja {
		t.Error("Jinja should default to true")
	}
	if cfg.ChatTemplate != "auto" {
		t.Errorf("ChatTemplate = %q", cfg.ChatTemplate)
	}
	if cfg.ChatTemplateSet {
		t.Error("ChatTemplateSet should be false")
	}
	if cfg.ProxyAddr != "127.0.0.1:8082" {
		t.Errorf("ProxyAddr = %q, want 127.0.0.1:8082", cfg.ProxyAddr)
	}
}

func TestParseFlags_Statusline(t *testing.T) {
	t.Run("default false", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		var buf bytes.Buffer
		cfg, err := ParseFlags([]string{}, &buf)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.Statusline {
			t.Error("Statusline should default to false")
		}
	})
	t.Run("flag true", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		var buf bytes.Buffer
		cfg, err := ParseFlags([]string{"-statusline"}, &buf)
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Statusline {
			t.Error("Statusline should be true with -statusline")
		}
	})
	t.Run("from file", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.json")
		content := `{"statusline": true}`
		if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		cfg, err := ParseFlagsWithHome([]string{"-config", cfgPath}, &buf, dir)
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.Statusline {
			t.Error("Statusline should be true from config file")
		}
	})
}

func TestParseFlags_ExplicitChatTemplate(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	cfg, err := ParseFlags([]string{"-chat-template", "/tmp/t.jinja"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.ChatTemplateSet {
		t.Error("ChatTemplateSet should be true")
	}
	if cfg.ChatTemplate != "/tmp/t.jinja" {
		t.Errorf("ChatTemplate = %q", cfg.ChatTemplate)
	}
}

func TestParseFlags_Help(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	_, err := ParseFlags([]string{"-h"}, &buf)
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("err = %v, want flag.ErrHelp", err)
	}
	if !strings.Contains(buf.String(), "llama-runner") {
		t.Errorf("usage not printed: %q", buf.String())
	}
}

func TestParseFlags_UnknownFlag(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	_, err := ParseFlags([]string{"-nosuchflag"}, &buf)
	if err == nil || errors.Is(err, flag.ErrHelp) {
		t.Errorf("expected parse error, got %v", err)
	}
}

func TestValidateConfig_Table(t *testing.T) {
	base := func() *config.Config {
		return &config.Config{Host: "127.0.0.1", Port: "8080", McpAddr: "127.0.0.1:8090",
			ReadyTimeout: time.Second, McpProxy: false}
	}
	tests := []struct {
		name    string
		mutate  func(*config.Config)
		wantErr bool
	}{
		{"valid", func(c *config.Config) {}, false},
		{"empty host", func(c *config.Config) { c.Host = "" }, true},
		{"bad port", func(c *config.Config) { c.Port = "abc" }, true},
		{"port 0", func(c *config.Config) { c.Port = "0" }, true},
		{"port 70000", func(c *config.Config) { c.Port = "70000" }, true},
		{"zero timeout", func(c *config.Config) { c.ReadyTimeout = 0 }, true},
		{"bad reasoning", func(c *config.Config) { c.Reasoning = "maybe" }, true},
		{"good reasoning on", func(c *config.Config) { c.Reasoning = "on" }, false},
		{"bad reasoning-budget", func(c *config.Config) { c.ReasoningBudget = "-5" }, true},
		{"good reasoning-budget -1", func(c *config.Config) { c.ReasoningBudget = "-1" }, false},
		{"good reasoning-budget 0", func(c *config.Config) { c.ReasoningBudget = "0" }, false},
		{"mcp proxy bad addr", func(c *config.Config) { c.McpProxy = true; c.McpAddr = "noseparator" }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := base()
			tt.mutate(c)
			err := ValidateConfig(c)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestResolveChatTemplate(t *testing.T) {
	fallback := "~/GGUF/qwen-fixed-chat-template.jinja"
	tests := []struct {
		name  string
		raw   string
		model string
		fb    string
		want  string
	}{
		{"qwen lowercase", "auto", "/m/qwen3.gguf", fallback, fallback},
		{"Qwen mixed case", "auto", "/m/Qwen3.8-Flash.gguf", fallback, fallback},
		{"non-qwen", "auto", "/m/llama3.gguf", fallback, ""},
		{"explicit path", "/custom/t.jinja", "/m/qwen.gguf", fallback, "/custom/t.jinja"},
		{"explicit empty", "", "/m/qwen.gguf", fallback, ""},
		{"custom fallback", "auto", "/m/qwen3.gguf", "/custom/fallback.jinja", "/custom/fallback.jinja"},
		{"empty fallback", "auto", "/m/qwen3.gguf", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolveChatTemplate(tt.raw, tt.model, tt.fb); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// --- naming provenance flags ---

func TestParseFlags_CLIModelSetsModelSet(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	cfg, err := ParseFlags([]string{"-model", "/m/gpt-oss-20b-Q5_K_M.gguf"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Model != "/m/gpt-oss-20b-Q5_K_M.gguf" {
		t.Errorf("Model = %q", cfg.Model)
	}
	if !cfg.ModelSet {
		t.Error("ModelSet = false — ResolveAlias would keep a stale file alias")
	}
	if cfg.AliasFromCLI {
		t.Error("AliasFromCLI = true, want false (-model is not -alias)")
	}
}

func TestParseFlags_CLIAliasSetsAliasFromCLI(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	cfg, err := ParseFlags([]string{"-alias", "Z"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Alias != "Z" {
		t.Errorf("Alias = %q, want Z", cfg.Alias)
	}
	if !cfg.AliasFromCLI {
		t.Error("AliasFromCLI = false — a CLI -alias must outrank naming derived from -model")
	}
	if !cfg.AliasSet {
		t.Error("AliasSet = false, want true (backward-compatible meaning)")
	}
	if cfg.ModelSet {
		t.Error("ModelSet = true, want false (-alias is not -model)")
	}
}

func TestParseFlags_CLIParallelSetsParallelSet(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer
	cfg, err := ParseFlags([]string{"-parallel", "4"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Parallel != "4" {
		t.Errorf("Parallel = %q, want 4", cfg.Parallel)
	}
	if !cfg.ParallelSet {
		t.Error("ParallelSet = false — a CLI -parallel must be recorded")
	}
	if cfg.ModelSet {
		t.Error("ModelSet = true, want false (-parallel is not -model)")
	}
}

func TestParseFlags_ProfileModelDoesNotSetModelSet(t *testing.T) {
	// A profile is self-contained: it supplies its own model AND alias, so
	// ModelSet must stay false — otherwise ResolveAlias rule 2 would re-derive
	// the name from the path and throw the profile's alias away.
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	content := `{"profiles": {"coder": {` +
		`"model": "/m/Qwen3.8-Flash-Next-GSQ-RCO-IQ1_M-00001-of-00002.gguf",` +
		`"alias": "qwen3.8-coder"}}}`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome([]string{"-config", cfgPath, "-p", "coder"}, &buf, dir)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if cfg.ModelSet {
		t.Error("ModelSet = true — a profile's model must not trigger name derivation")
	}
	if !cfg.AliasSet || !cfg.AliasFromProfile {
		t.Errorf("AliasSet = %v, AliasFromProfile = %v; want both true",
			cfg.AliasSet, cfg.AliasFromProfile)
	}
	if alias, src := ResolveAlias(cfg); alias != "qwen3.8-coder" || src != i18n.MsgAliasSrcProfile {
		t.Errorf("ResolveAlias = (%q, %q), want (qwen3.8-coder, profile)", alias, src)
	}
}

func TestParseFlags_MaxRetries(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer

	// Default is 0.
	cfg, err := ParseFlags([]string{}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxRetries != 0 {
		t.Errorf("MaxRetries default = %d, want 0", cfg.MaxRetries)
	}

	// -max-retries 3 must set the value.
	cfg, err = ParseFlags([]string{"-max-retries", "3"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}

	// -max-retries 0 must set the value.
	cfg, err = ParseFlags([]string{"-max-retries", "0"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxRetries != 0 {
		t.Errorf("MaxRetries = %d, want 0", cfg.MaxRetries)
	}

	// -max-retries 5 must set the value.
	cfg, err = ParseFlags([]string{"-max-retries", "5"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxRetries != 5 {
		t.Errorf("MaxRetries = %d, want 5", cfg.MaxRetries)
	}
}

// TestParseFlags_RestartModeDerivation checks the model-switching contract:
// hot swap (RouterMode) is the default when a profiles catalog exists,
// -restart opts into the legacy full-restart behaviour, and without a
// profiles catalog the launcher falls back to the single-model path
// (RouterMode=false) instead of failing.
func TestParseFlags_RestartModeDerivation(t *testing.T) {
	// No profiles → single-model fallback (legacy behaviour), even without -restart.
	t.Run("no profiles falls back to single-model", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		var buf bytes.Buffer
		cfg, err := ParseFlags([]string{}, &buf)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.RestartMode {
			t.Error("RestartMode should default to false")
		}
		if cfg.RouterMode {
			t.Error("RouterMode should be false without a profiles catalog (single-model fallback)")
		}
	})

	// With profiles → hot swap is the default.
	t.Run("with profiles hot swap is the default", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.json")
		content := `{"profiles": {"coder": {"alias": "qwen3.8-coder"}}}`
		if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		cfg, err := ParseFlagsWithHome([]string{"-config", cfgPath}, &buf, dir)
		if err != nil {
			t.Fatal(err)
		}
		if cfg.RestartMode {
			t.Error("RestartMode should default to false")
		}
		if !cfg.RouterMode {
			t.Error("RouterMode should default to true when a profiles catalog exists (hot swap is the default)")
		}
	})

	// With profiles + -restart → restart mode, router off.
	t.Run("with profiles and -restart selects restart mode", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.json")
		content := `{"profiles": {"coder": {"alias": "qwen3.8-coder"}}}`
		if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		cfg, err := ParseFlagsWithHome([]string{"-config", cfgPath, "-restart"}, &buf, dir)
		if err != nil {
			t.Fatal(err)
		}
		if !cfg.RestartMode {
			t.Error("RestartMode should be true with -restart")
		}
		if cfg.RouterMode {
			t.Error("RouterMode should be false with -restart")
		}
	})
}

// TestParseFlags_SwitchToolRestartConflict checks that -switch-tool together
// with -restart is rejected by validation: the MCP switch_model tool drives
// the hot-swap path, which -restart disables.
func TestParseFlags_SwitchToolRestartConflict(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var buf bytes.Buffer

	// -switch-tool alone is valid (hot swap is the default). RouterMode
	// requires a non-empty profiles catalog, so supply one.
	cfg, err := ParseFlags([]string{"-switch-tool"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SwitchTool {
		t.Error("SwitchTool should be true with -switch-tool")
	}
	cfg.Profiles = map[string]*config.Config{"m": {}}
	if err := ValidateConfig(cfg); err != nil {
		t.Errorf("-switch-tool alone should validate, got %v", err)
	}

	// -switch-tool + -restart must fail validation.
	cfg, err = ParseFlags([]string{"-switch-tool", "-restart"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.SwitchTool || !cfg.RestartMode {
		t.Fatalf("flags not applied: SwitchTool=%v RestartMode=%v", cfg.SwitchTool, cfg.RestartMode)
	}
	if err := ValidateConfig(cfg); err == nil {
		t.Error("-switch-tool + -restart should fail validation")
	}
}

// TestParseFlags_SwitchToolAutoEnableClaude checks that -claude and
// -agent claude auto-enable the switch tool in router mode, and that
// -no-switch-tool is the explicit opt-out.
func TestParseFlags_SwitchToolAutoEnableClaude(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	content := `{"profiles": {"coder": {"alias": "coder"}, "deep": {"alias": "deep"}}}`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		args     []string
		wantTool bool
		wantErr  bool
	}{
		{
			name:     "-claude auto-enables switch tool",
			args:     []string{"-config", cfgPath, "-claude"},
			wantTool: true,
		},
		{
			name:     "-agent claude auto-enables switch tool",
			args:     []string{"-config", cfgPath, "-agent", "claude"},
			wantTool: true,
		},
		{
			name:     "-claude -no-switch-tool disables",
			args:     []string{"-config", cfgPath, "-claude", "-no-switch-tool"},
			wantTool: false,
		},
		{
			name:     "-no-switch-tool alone (opencode) disables",
			args:     []string{"-config", cfgPath, "-no-switch-tool"},
			wantTool: false,
		},
		{
			name:     "-claude -restart does not auto-enable (no router)",
			args:     []string{"-config", cfgPath, "-claude", "-restart"},
			wantTool: false,
		},
		{
			name:    "-switch-tool -no-switch-tool is a conflict",
			args:    []string{"-config", cfgPath, "-switch-tool", "-no-switch-tool"},
			wantErr: true,
		},
		{
			name:     "opencode without flags stays off",
			args:     []string{"-config", cfgPath},
			wantTool: false,
		},
		{
			name:     "opencode with -switch-tool stays on",
			args:     []string{"-config", cfgPath, "-switch-tool"},
			wantTool: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			cfg, err := ParseFlags(tt.args, &b)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.SwitchTool != tt.wantTool {
				t.Errorf("SwitchTool = %v, want %v", cfg.SwitchTool, tt.wantTool)
			}
		})
	}
}
