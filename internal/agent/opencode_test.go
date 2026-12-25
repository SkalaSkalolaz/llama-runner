package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/proc"
)

func ocCfg() *config.Config {
	return &config.Config{
		Alias:    "auto",
		CtxSize:  "65536",
		Parallel: "1",
		Profiles: map[string]*config.Config{
			"auto":  {Alias: "auto", CtxSize: "65536", Parallel: "1"},
			"coder": {Alias: "coder", CtxSize: "131072", Parallel: "2"},
		},
	}
}

func providerOf(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	for _, key := range []string{"provider", "providers"} {
		if sec, ok := doc[key].(map[string]any); ok {
			if p, ok := sec["llama"].(map[string]any); ok {
				return p
			}
		}
	}
	t.Fatal("no llama provider section in the config")
	return nil
}

func modelsOf(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	m, ok := providerOf(t, doc)["models"].(map[string]any)
	if !ok {
		t.Fatal("provider has no models map")
	}
	return m
}

func optionsOf(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	p := providerOf(t, doc)
	for _, key := range []string{"options", "settings"} {
		if o, ok := p[key].(map[string]any); ok {
			return o
		}
	}
	t.Fatal("provider has neither options nor settings")
	return nil
}

// A stable config keeps llama-server's prefix cache warm and makes the
// content-keyed directory name meaningful.
func TestBuildConfig_Deterministic(t *testing.T) {
	cfg, home := ocCfg(), t.TempDir()
	a, err := json.Marshal(BuildConfig(cfg, home, "http://127.0.0.1:8082", nil))
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(BuildConfig(cfg, home, "http://127.0.0.1:8082", nil))
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Error("BuildConfig is not deterministic")
	}
}

// The limit must be the PER-SLOT context, not the whole -c: with parallel=2
// the model only sees half of it, and OpenCode must compact before that.
func TestBuildConfig_PerSlotContext(t *testing.T) {
	doc := BuildConfig(ocCfg(), t.TempDir(), "http://x", nil)
	models := modelsOf(t, doc)
	for alias, want := range map[string]string{"auto": "65536", "coder": "65536"} {
		m, ok := models[alias].(map[string]any)
		if !ok {
			t.Fatalf("model %q missing", alias)
		}
		limit, ok := m["limit"].(map[string]any)
		if !ok {
			t.Fatalf("model %q has no limit", alias)
		}
		if got := fmt.Sprint(limit["context"]); got != want {
			t.Errorf("%s limit.context = %s, want %s", alias, got, want)
		}
		if got := fmt.Sprint(limit["output"]); got != fmt.Sprint(stepOutputCap) {
			t.Errorf("%s limit.output = %s, want %d", alias, got, stepOutputCap)
		}
	}
}

// Background traffic must never trigger a hot swap: the small model is
// pinned to the launch alias, exactly like the default model.
func TestBuildConfig_SmallModelPinnedToLaunchAlias(t *testing.T) {
	doc := BuildConfig(ocCfg(), t.TempDir(), "http://x", nil)
	if doc["model"] != "llama/auto" {
		t.Errorf("model = %v, want llama/auto", doc["model"])
	}
	if doc["small_model"] != doc["model"] {
		t.Errorf("small_model = %v, model = %v: background traffic would swap",
			doc["small_model"], doc["model"])
	}
}

func TestBuildConfig_BothSchemaLayouts(t *testing.T) {
	cfg, home := ocCfg(), t.TempDir()

	legacy := BuildConfig(cfg, home, "http://127.0.0.1:8082", nil)
	if _, ok := legacy["providers"]; ok {
		t.Error("legacy layout must not emit providers")
	}
	p := providerOf(t, legacy)
	if p["npm"] != "@ai-sdk/openai-compatible" {
		t.Errorf("npm = %v", p["npm"])
	}
	if got := optionsOf(t, legacy)["baseURL"]; got != "http://127.0.0.1:8082/v1" {
		t.Errorf("baseURL = %v", got)
	}

	cfg.OpenCodeSchema = "providers"
	modern := BuildConfig(cfg, home, "http://127.0.0.1:8082", nil)
	if _, ok := modern["provider"]; ok {
		t.Error("providers layout must not emit provider")
	}
	p = providerOf(t, modern)
	if p["package"] != "@opencode/ai/providers/openai-compatible" {
		t.Errorf("package = %v", p["package"])
	}
	if got := optionsOf(t, modern)["baseURL"]; got != "http://127.0.0.1:8082/v1" {
		t.Errorf("baseURL = %v", got)
	}
}

func TestBuildConfig_ProxyTokenFallback(t *testing.T) {
	cfg, home := ocCfg(), t.TempDir()
	if got := optionsOf(t, BuildConfig(cfg, home, "http://x", nil))["apiKey"]; got != "local-llama" {
		t.Errorf("empty token: apiKey = %v, want a non-empty placeholder", got)
	}
	cfg.ProxyToken = "sekret"
	if got := optionsOf(t, BuildConfig(cfg, home, "http://x", nil))["apiKey"]; got != "sekret" {
		t.Errorf("apiKey = %v, want sekret", got)
	}
}

func TestBuildConfig_MCPEntries(t *testing.T) {
	mcp := toEntries([]proc.MCPServerEntry{
		{Name: "switch", URL: "http://127.0.0.1:8083/mcp"},
		{Name: "search", URL: "http://127.0.0.1:8090/mcp"},
	})
	doc := BuildConfig(ocCfg(), t.TempDir(), "http://x", mcp)
	sec, ok := doc["mcp"].(map[string]any)
	if !ok {
		t.Fatal("no mcp section")
	}
	e, ok := sec["switch"].(map[string]any)
	if !ok {
		t.Fatal("switch server missing")
	}
	if e["type"] != "remote" || e["url"] != "http://127.0.0.1:8083/mcp" || e["enabled"] != true {
		t.Errorf("switch entry = %v", e)
	}
	if _, ok := sec["search"]; !ok {
		t.Error("search server missing")
	}
}

// Hybrid routing stays in the proxy: the agent only needs to see both the
// local aliases and the external model in one provider.
func TestBuildConfig_HybridListsExternalModel(t *testing.T) {
	cfg := ocCfg()
	cfg.OpenAIBaseURL, cfg.OpenAIModel, cfg.OpenAIKey = "https://api.example.com/v1", "gpt-x", "k"
	doc := BuildConfig(cfg, t.TempDir(), "http://x", nil)
	if _, ok := modelsOf(t, doc)["gpt-x"]; !ok {
		t.Error("external model missing from the list")
	}
	if doc["model"] != "llama/gpt-x" {
		t.Errorf("model = %v, want the external primary", doc["model"])
	}
}

func TestBuildConfig_InstructionsOnlyWhenPresent(t *testing.T) {
	cfg, home := ocCfg(), t.TempDir()
	if _, ok := BuildConfig(cfg, home, "http://x", nil)["instructions"]; ok {
		t.Error("instructions emitted for absent files")
	}
	dir := filepath.Join(home, ".config", "agents")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "AGENTS.md")
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	list, ok := BuildConfig(cfg, home, "http://x", nil)["instructions"].([]string)
	if !ok || len(list) != 1 || list[0] != p {
		t.Errorf("instructions = %v, want [%s]", list, p)
	}
}

func TestWriteConfig_PathPermsAndCleanup(t *testing.T) {
	home := t.TempDir()
	path, cleanup, err := writeConfig(home, "", ocCfg(), "http://127.0.0.1:8080", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(path, filepath.Join(home, ".cache", "llama-runner", "opencode")) {
		t.Fatalf("config escaped the cache dir: %s", path)
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("file mode = %v, want 0600", fi.Mode().Perm())
	}
	di, err := os.Stat(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if di.Mode().Perm() != 0o700 {
		t.Errorf("dir mode = %v, want 0700", di.Mode().Perm())
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "opencode.json" {
		t.Errorf("leftover files in the config dir: %v", entries)
	}
	cleanup()
	if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
		t.Errorf("cleanup did not remove the dir: %v", err)
	}
}

func TestOpenCodeStep_ArgsFlagsAndEnv(t *testing.T) {
	home := t.TempDir()
	l, err := New(KindOpenCode).Step(StepInput{
		Cfg: ocCfg(), Home: home, BaseURL: "http://127.0.0.1:8080",
		WorkDir: "/work", Prompt: "fix the bug", Alias: "coder",
		BaseEnv: []string{"PATH=/usr/bin"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Cleanup()

	want := []string{"--standalone", "run", "--auto", "--archived", "--model", "llama/coder", "fix the bug"}
	if len(l.Args) != len(want) {
		t.Fatalf("Args = %v, want %v", l.Args, want)
	}
	for i := range want {
		if l.Args[i] != want[i] {
			t.Fatalf("Args = %v, want %v", l.Args, want)
		}
	}
	if !l.HeadlessGroup {
		t.Error("a headless step must own its process group so a timeout kills children")
	}
	if l.NeedsTTY {
		t.Error("a headless step must not require a terminal")
	}
	if l.Dir != "/work" || l.Bin != "opencode" {
		t.Errorf("Bin/Dir = %q/%q", l.Bin, l.Dir)
	}
	m := envMap(l.Env)
	if m["OPENCODE_CONFIG_DIR"] != filepath.Dir(l.ConfigPath) {
		t.Errorf("OPENCODE_CONFIG_DIR = %q, want %q",
			m["OPENCODE_CONFIG_DIR"], filepath.Dir(l.ConfigPath))
	}
	if m["OPENCODE_CONFIG"] != l.ConfigPath {
		t.Errorf("OPENCODE_CONFIG = %q, ConfigPath = %q", m["OPENCODE_CONFIG"], l.ConfigPath)
	}
	if m["PATH"] != "/usr/bin" {
		t.Error("base environment was dropped")
	}
	for k := range m {
		if strings.HasPrefix(k, "ANTHROPIC_") {
			t.Errorf("OpenCode must not receive %s", k)
		}
	}
	if _, err := os.Stat(l.ConfigPath); err != nil {
		t.Errorf("config not written: %v", err)
	}
}

func TestOpenCodeInteractive_TTYNoArgsAndMCP(t *testing.T) {
	l, err := New(KindOpenCode).Interactive(InteractiveInput{
		Cfg: ocCfg(), Home: t.TempDir(), BaseURL: "http://127.0.0.1:8082",
		WorkDir: "/work",
		MCP:     []proc.MCPServerEntry{{Name: "switch", URL: "http://127.0.0.1:8083/mcp"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Cleanup()
	if !l.NeedsTTY || l.HeadlessGroup {
		t.Errorf("interactive flags: NeedsTTY=%v HeadlessGroup=%v", l.NeedsTTY, l.HeadlessGroup)
	}
	if len(l.Args) != 0 {
		t.Errorf("interactive Args = %v, want none (model comes from the config)", l.Args)
	}
	data, err := os.ReadFile(l.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "http://127.0.0.1:8083/mcp") {
		t.Error("MCP server did not reach the generated config")
	}
	if !strings.Contains(string(data), "http://127.0.0.1:8082/v1") {
		t.Error("interactive config must point at the proxy")
	}
}

// In auto mode the orchestrator restarts the server on every swap, so the
// step's BaseURL changes. Reusing one config would send steps to a dead port.
func TestOpenCodeStep_NewConfigPerBaseURL(t *testing.T) {
	home := t.TempDir()
	mk := func(base string) Launch {
		l, err := New(KindOpenCode).Step(StepInput{
			Cfg: ocCfg(), Home: home, BaseURL: base,
			WorkDir: "/work", Prompt: "p", Alias: "coder",
		})
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	a, b := mk("http://127.0.0.1:8080"), mk("http://127.0.0.1:9090")
	defer a.Cleanup()
	defer b.Cleanup()
	if a.ConfigPath == b.ConfigPath {
		t.Fatal("both swaps share one config file")
	}
	for _, l := range []Launch{a, b} {
		if _, err := os.Stat(l.ConfigPath); err != nil {
			t.Errorf("config missing: %v", err)
		}
	}
	data, err := os.ReadFile(b.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "http://127.0.0.1:9090/v1") {
		t.Error("second config does not carry the new server address")
	}
}

func TestExpandArgs_PromptStaysOneArgument(t *testing.T) {
	got := expandArgs("run --model {model} {prompt}", "llama/coder", "fix the bug now")
	want := []string{"run", "--model", "llama/coder", "fix the bug now"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
