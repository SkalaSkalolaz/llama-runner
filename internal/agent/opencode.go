package agent

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/cli"
	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	proc "github.com/SkalaSkalolaz/llama-runner/internal/proc"
)

type openCodeAgent struct{}

func (openCodeAgent) Kind() Kind { return KindOpenCode }

// stepOutputCap bounds one headless step's reply. The planner's own budget
// is separate; this is the executor's generation ceiling.
const stepOutputCap = 8192

// BuildConfig renders opencode.json. The layout differs between OpenCode
// releases: "provider"+npm+options (llama.cpp tutorial) versus
// "providers"+package+settings (newer docs). cfg.OpenCodeSchema selects it.
func BuildConfig(cfg *config.Config, home, baseURL string, mcp []mcpEntry) map[string]any {
	aliases := make([]string, 0, len(cfg.Profiles)+1)
	seen := map[string]bool{}
	for a := range cfg.Profiles {
		if !seen[a] {
			seen[a] = true
			aliases = append(aliases, a)
		}
	}
	if cfg.Alias != "" && !seen[cfg.Alias] {
		seen[cfg.Alias] = true
		aliases = append(aliases, cfg.Alias)
	}
	sort.Strings(aliases)

	models := map[string]any{}
	for _, a := range aliases {
		ctx := cli.ContextTokensPerSlot(cfg)
		if pc, ok := cfg.Profiles[a]; ok && pc != nil {
			ctx = cli.ContextTokensPerSlot(pc)
		}
		m := map[string]any{"name": a}
		if ctx > 0 {
			m["limit"] = map[string]any{"context": ctx, "output": stepOutputCap}
		}
		models[a] = m
	}
	primary := cli.PrimaryModel(cfg)
	if cfg.OpenAIProviderConfigured() && !seen[cfg.OpenAIModel] {
		models[cfg.OpenAIModel] = map[string]any{"name": cfg.OpenAIModel}
	}

	key := cfg.ProxyToken
	if key == "" {
		key = "local-llama"
	}
	prov := map[string]any{
		"name":   "llama-server (llama-runner)",
		"models": models,
	}
	out := map[string]any{
		"$schema":     "https://opencode.ai/config.json",
		"model":       "llama/" + primary,
		"small_model": "llama/" + primary, // background traffic must never swap
		"permission":  map[string]any{"edit": "allow", "bash": "allow", "webfetch": "allow"},
	}
	var instr []string
	for _, p := range []string{"~/.config/agents/AGENTS.md", "~/.config/agents/workflow-policy.md"} {
		abs := config.ExpandHome(p, home)
		if st, err := os.Stat(abs); err == nil && st.Mode().IsRegular() {
			instr = append(instr, abs)
		}
	}
	if len(instr) > 0 {
		out["instructions"] = instr
	}
	if len(mcp) > 0 {
		servers := map[string]any{}
		for _, e := range mcp {
			servers[e.Name] = map[string]any{"type": "remote", "url": e.URL, "enabled": true}
		}
		out["mcp"] = servers
	}
	if cfg.OpenCodeSchema == "providers" {
		prov["package"] = "@opencode/ai/providers/openai-compatible"
		prov["settings"] = map[string]any{"baseURL": baseURL + "/v1", "apiKey": key}
		out["providers"] = map[string]any{"llama": prov}
	} else {
		prov["npm"] = "@ai-sdk/openai-compatible"
		prov["options"] = map[string]any{"baseURL": baseURL + "/v1", "apiKey": key}
		out["provider"] = map[string]any{"llama": prov}
	}
	return out
}

// mcpEntry mirrors proc.MCPServerEntry without importing proc's writer.
type mcpEntry struct{ Name, URL string }

func toEntries(in []proc.MCPServerEntry) []mcpEntry {
	out := make([]mcpEntry, 0, len(in))
	for _, e := range in {
		out = append(out, mcpEntry{Name: e.Name, URL: e.URL})
	}
	return out
}

// writeConfig materialises the config and returns its FILE path plus cleanup.
// The delivery directory is filepath.Dir(path): desktop builds read it through
// OPENCODE_CONFIG_DIR, CLI builds read the file through OPENCODE_CONFIG.
func writeConfig(home, workDir string, cfg *config.Config, baseURL string, mcp []mcpEntry) (string, func(), error) {
	doc := BuildConfig(cfg, home, baseURL, mcp)
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", nil, err
	}
	name := cfg.OpenCodeConfigName
	if name == "" {
		name = "opencode.json"
	}

	var path string
	var cleanup func()

	if cfg.AgentConfigProject {
		// Some builds only read the project directory. This touches the user's
		// tree on explicit request only, and never clobbers an existing file.
		if workDir == "" {
			return "", nil, i18n.Errorv(i18n.MsgErrAgentWorkDirUnknown)
		}
		path = filepath.Join(workDir, name)
		if _, err := os.Lstat(path); err == nil {
			return "", nil, i18n.Errorv(i18n.MsgErrAgentConfigExists, path)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return "", nil, err
		}
		cleanup = func() { _ = os.Remove(path) }
	} else {
		sum := sha256.Sum256(append(data, []byte(baseURL)...))
		dir := filepath.Join(config.ExpandHome("~/.cache/llama-runner/opencode", home),
			hex.EncodeToString(sum[:8]))
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return "", nil, err
		}
		path = filepath.Join(dir, name)
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, data, 0o600); err != nil {
			return "", nil, err
		}
		if err := os.Rename(tmp, path); err != nil {
			_ = os.Remove(tmp)
			return "", nil, err
		}
		cleanup = func() { _ = os.RemoveAll(dir) }
	}

	if cfg.AgentConfigKeep {
		cleanup = func() {}
	}
	return path, cleanup, nil
}

// configEnv sets BOTH delivery variables. An unknown variable is harmless,
// while hard-coding one of them silently loses the provider on the other
// build — which is exactly how the local models went missing.
func configEnv(base []string, path string) []string {
	env := append([]string(nil), base...)
	return append(env,
		"OPENCODE_CONFIG_DIR="+filepath.Dir(path),
		"OPENCODE_CONFIG="+path,
	)
}

// expandArgs substitutes {model} and {prompt} as whole arguments, so a prompt
// containing spaces never gets split into several argv entries.
func expandArgs(tmpl, model, prompt string) []string {
	fields := strings.Fields(tmpl)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		switch f {
		case "{model}":
			out = append(out, model)
		case "{prompt}":
			out = append(out, prompt)
		default:
			out = append(out, f)
		}
	}
	return out
}

func (openCodeAgent) Interactive(in InteractiveInput) (Launch, error) {
	path, cleanup, err := writeConfig(in.Home, in.WorkDir, in.Cfg, in.BaseURL, toEntries(in.MCP))
	if err != nil {
		return Launch{}, err
	}
	return Launch{
		Bin:        binName(in.Cfg, KindOpenCode),
		Args:       expandArgs(in.Cfg.OpenCodeInteractiveArgs, "llama/"+cli.PrimaryModel(in.Cfg), ""),
		Env:        configEnv(in.BaseEnv, path),
		Dir:        in.WorkDir,
		NeedsTTY:   true,
		ConfigPath: path,
		Cleanup:    cleanup,
	}, nil
}

func (openCodeAgent) Step(in StepInput) (Launch, error) {
	path, cleanup, err := writeConfig(in.Home, in.WorkDir, in.Cfg, in.BaseURL, nil)
	if err != nil {
		return Launch{}, err
	}
	tmpl := in.Cfg.OpenCodeStepArgs
	if strings.TrimSpace(tmpl) == "" {
		// Same as DefaultConfig: a hand-built Config must not lose --standalone
		// or --auto, or a headless step hangs on a permission prompt until timeout.
		tmpl = "--standalone run --auto --archived --model {model} {prompt}"
	}
	return Launch{
		Bin:           binName(in.Cfg, KindOpenCode),
		Args:          expandArgs(tmpl, "llama/"+in.Alias, in.Prompt),
		Env:           configEnv(in.BaseEnv, path),
		Dir:           in.WorkDir,
		HeadlessGroup: true,
		ConfigPath:    path,
		Cleanup:       cleanup,
	}, nil
}
