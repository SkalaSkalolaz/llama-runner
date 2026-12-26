package cli

import (
	"strconv"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// ServerPaths bundles the absolute, existence-verified file paths that
// llama-server is launched with. Empty Mmproj, Draft and Template mean
// "not configured / not used"; Model is always set on a successful launch
// path (see ResolvePaths).
type ServerPaths struct {
	// Model is the GGUF model file passed as -m.
	Model string
	// Mmproj is the multimodal projector passed as --mmproj ("" = none).
	Mmproj string
	// Draft is the speculative-decoding draft model passed as
	// --spec-draft-model ("" = none).
	Draft string
	// Template is the external chat template passed as
	// --chat-template-file ("" = use the template embedded in the GGUF).
	Template string
}

// BuildServerArgs assembles the llama-server command line from cfg and the
// verified paths in ServerPaths.
//
// Positional/core arguments (model, host, port, tools, context, batch sizes,
// flash attention, parallel slots) are always present. Everything else is
// emitted only when configured: boolean switches (--jinja,
// --webui-mcp-proxy, lazy mmap) when enabled, and optional string parameters
// (-ngl, --temp, --top-p, cache types, --fit, -lv, reasoning controls,
// speculative-decoding knobs) when non-empty. Values are passed through
// verbatim — validation happens earlier in ValidateConfig.
//
// The model's GGUF header is inspected for a pre-tokenizer the installed
// llama.cpp may not know (compat.go); a known compatible fallback is appended
// as --override-kv unless the user already set tokenizer.ggml.pre via
// cfg.OverrideKV. Unreadable/non-GGUF models add nothing, so synthetic paths
// (tests, -doctor with a missing model) keep the previous command line.
func BuildServerArgs(cfg *config.Config, paths ServerPaths) []string {
	args := []string{
		"-m", paths.Model,
		"--host", cfg.Host,
		"--port", cfg.Port,
	}
	if cfg.Tools != "" {
		args = append(args, "--tools", cfg.Tools)
	}
	args = append(args,
		"-c", cfg.CtxSize,
		"-b", cfg.BatchSize,
		"-ub", cfg.UbatchSize,
		"-fa", cfg.FlashAttn,
		"--parallel", cfg.Parallel,
	)
	if cfg.Jinja {
		args = append(args, "--jinja")
	}
	if cfg.McpProxy {
		args = append(args, "--webui-mcp-proxy")
	}
	if cfg.LazyMmap {
		args = append(args, "-lm", "mmap", "--lazy-mode", "on")
	}
	if cfg.Alias != "" {
		args = append(args, "--alias", cfg.Alias)
	}
	if cfg.NGL != "" {
		args = append(args, "-ngl", cfg.NGL)
	}
	if cfg.Temp != "" {
		args = append(args, "--temp", cfg.Temp)
	}
	if cfg.TopP != "" {
		args = append(args, "--top-p", cfg.TopP)
	}
	if cfg.CacheTypeK != "" {
		args = append(args, "--cache-type-k", cfg.CacheTypeK)
	}
	if cfg.CacheTypeV != "" {
		args = append(args, "--cache-type-v", cfg.CacheTypeV)
	}
	if cfg.FitMode != "" {
		args = append(args, "--fit", cfg.FitMode)
	}
	if cfg.LogVerbosity != "" {
		args = append(args, "-lv", cfg.LogVerbosity)
	}
	if cfg.Reasoning != "" {
		args = append(args, "--reasoning", cfg.Reasoning)
	}
	if cfg.ReasoningBudget != "" {
		args = append(args, "--reasoning-budget", cfg.ReasoningBudget)
	}
	if paths.Mmproj != "" {
		args = append(args, "--mmproj", paths.Mmproj)
	}
	// --mmproj-url is a URL, not a local path: forwarded verbatim from cfg
	// (no path resolution), so llama-server fetches the projector at load.
	if cfg.MmprojURL != "" {
		args = append(args, "--mmproj-url", cfg.MmprojURL)
	}
	if cfg.SpecType != "" {
		args = append(args, "--spec-type", cfg.SpecType)
	}
	if cfg.SpecDraftNMax != "" {
		args = append(args, "--spec-draft-n-max", cfg.SpecDraftNMax)
	}
	if cfg.SpecDraftNGL != "" {
		args = append(args, "--spec-draft-ngl", cfg.SpecDraftNGL)
	}
	if paths.Draft != "" {
		args = append(args, "--spec-draft-model", paths.Draft)
	}
	if paths.Template != "" {
		args = append(args, "--chat-template-file", paths.Template)
	}
	// Metadata overrides: explicit config entries first, then the automatic
	// per-model compatibility fix (Qwen4 pre-tokenizer). Appended last so the
	// command line for every other model stays byte-identical.
	args = append(args, modelCompatArgs(paths.Model, cfg.OverrideKV)...)
	return args
}

// BuildRouterArgs assembles the llama-server command line for router mode.
// Unlike BuildServerArgs, it does NOT pass -m (the router loads models on
// demand). The preset path (or models-dir) tells the router where to find
// models. Common args (host, port, tools, jinja, fit) are inherited by
// model instances.
func BuildRouterArgs(cfg *config.Config, presetPath string) []string {
	args := []string{
		"--host", cfg.Host,
		"--port", cfg.Port,
	}
	if cfg.Tools != "" {
		args = append(args, "--tools", cfg.Tools)
	}
	if cfg.Jinja {
		args = append(args, "--jinja")
	}
	// Server-level switches the router accepts globally (verified against
	// `llama-server --help`: the router runs the same common arg parser, so
	// these are not per-model preset keys). Same emission as BuildServerArgs.
	if cfg.McpProxy {
		args = append(args, "--webui-mcp-proxy")
	}
	if cfg.LazyMmap {
		args = append(args, "-lm", "mmap", "--lazy-mode", "on")
	}
	if cfg.FitMode != "" {
		args = append(args, "--fit", cfg.FitMode)
	}
	if cfg.LogVerbosity != "" {
		args = append(args, "-lv", cfg.LogVerbosity)
	}
	// Model source: preset or directory.
	if presetPath != "" {
		args = append(args, "--models-preset", presetPath)
	} else if cfg.ModelsDir != "" {
		args = append(args, "--models-dir", cfg.ModelsDir)
	}
	// Router tuning.
	if cfg.ModelsMax != "" {
		args = append(args, "--models-max", cfg.ModelsMax)
	}
	if cfg.ModelsMemMargin != "" {
		args = append(args, "--models-memory-margin", cfg.ModelsMemMargin)
	}
	if cfg.ModelsAutoload {
		args = append(args, "--models-autoload")
	} else {
		args = append(args, "--no-models-autoload")
	}
	if cfg.SleepIdle != "" {
		args = append(args, "--sleep-idle-seconds", cfg.SleepIdle)
	}
	return args
}

// BuildClaudeEnv returns a fresh environment slice (KEY=VALUE strings) for
// the Claude Code child process. baseEnv is never mutated: it is copied with
// the model-menu variables it may carry from an outer llama-runner session
// removed (see scrubModelMenuVars), then this launcher's own values are
// appended.
//
// The returned environment:
//   - points Claude Code at baseURL via ANTHROPIC_BASE_URL;
//   - authenticates with cfg.ProxyToken (or the historical default
//     "local-llama") in BOTH ANTHROPIC_AUTH_TOKEN and ANTHROPIC_API_KEY,
//     because different Claude Code versions send Authorization: Bearer or
//     x-api-key and the proxy accepts either;
//   - sets CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1 to keep a local
//     deployment from phoning home;
//   - publishes the whole /model menu from BuildModelMenu(cfg), which is the
//     single source of truth for the layout and is mode-aware: in local mode
//     every position carries the local model alias (cfg.Alias, which run()
//     has already resolved — see cli.ResolveAlias); in hybrid mode the four
//     standard positions carry the external model and the custom entry
//     carries the local alias.
func BuildClaudeEnv(cfg *config.Config, baseURL string, baseEnv []string) []string {
	env := scrubModelMenuVars(baseEnv)

	// Proxy token: -proxy-token if set, otherwise historical
	// local-llama. We put it in both fields — different versions of Claude Code send
	// different ones: Authorization: Bearer (AUTH_TOKEN) or x-api-key (API_KEY).
	// The proxy accepts both variants.
	authToken := "local-llama"
	if cfg.ProxyToken != "" {
		authToken = cfg.ProxyToken
	}
	env = append(env,
		"ANTHROPIC_BASE_URL="+baseURL,
		"ANTHROPIC_AUTH_TOKEN="+authToken,
		"ANTHROPIC_API_KEY="+authToken,
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
	)
	// One loop for both modes: the /model layout lives in BuildModelMenu,
	// and this is the only place it is turned into environment variables.
	for _, slot := range BuildModelMenu(cfg) {
		env = append(env, modelSlotEnvVars(slot)...)
	}

	// Tell Claude Code the real context window of the local model.
	// Without this, custom (non-Anthropic) model names get a pessimistic
	// default (48K observed on recent versions) and produce
	// "exceeds the available context size" errors long before llama-server's
	// actual limit. The value is per-slot because llama-server splits its
	// --ctx-size across all --parallel slots.
	// A value the user already exported in baseEnv wins, so
	// CLAUDE_CODE_MAX_CONTEXT_TOKENS=... llama-runner -p coder keeps working.

	// Auto mode publishes the catalog ceiling (see AutoContextBudget);
	// every other mode keeps the exact per-slot value of the running model.
	// Both variables carry the same number — one rule, as before.
	ctxBudget := ContextTokensPerSlot(cfg)
	if cfg.AutoMode() {
		if b := AutoContextBudget(cfg); b > 0 {
			ctxBudget = b
		}
	}
	if ctxBudget > 0 {
		budget := strconv.Itoa(ctxBudget)
		if !envHasKey(baseEnv, "CLAUDE_CODE_MAX_CONTEXT_TOKENS") {
			env = append(env, "CLAUDE_CODE_MAX_CONTEXT_TOKENS="+budget)
		}
		if !envHasKey(baseEnv, "CLAUDE_CODE_AUTO_COMPACT_WINDOW") {
			env = append(env, "CLAUDE_CODE_AUTO_COMPACT_WINDOW="+budget)
		}
	}
	return env
}

// scrubModelMenuVars removes the variables that publish the /model menu —
// the standard aliases and every custom entry, numbered or not — from a base
// environment. The launcher always publishes the complete menu itself, so an
// inherited value (typically from an outer llama-runner session when the tool
// is nested) is stale: it would survive as a ghost entry the user never
// configured for this run. Entries without '=' are passed through untouched.
func scrubModelMenuVars(env []string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		// ANTHROPIC_MODEL names the CURRENT model, not a menu entry, but it
		// belongs here: an inherited value (outer llama-runner session, user
		// shell) would fight this launcher's --model pin and could point the
		// session at a model the freshly started server does not serve.
		if k == "ANTHROPIC_MODEL" ||
			strings.HasPrefix(k, "ANTHROPIC_DEFAULT_") ||
			strings.HasPrefix(k, "ANTHROPIC_CUSTOM_MODEL_OPTION") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// modelSlotEnvVars serialises one menu slot into the variables Claude Code
// reads it from.
//
// The four standard positions (Opus/Sonnet/Haiku/Fable) have one variable
// each. A custom position has a set: the model identifier plus, when
// present, a display name and a description. The first custom position keeps
// the documented, singular names
// (ANTHROPIC_CUSTOM_MODEL_OPTION and friends); further positions number the
// family itself: ANTHROPIC_CUSTOM_MODEL_OPTION_2,
// ANTHROPIC_CUSTOM_MODEL_OPTION_2_NAME, ANTHROPIC_CUSTOM_MODEL_OPTION_2_DESCRIPTION.
//
// The numbered form is the one part of this design not confirmed against
// Claude Code: only the singular set is documented, and whether numbered
// variants are read has to be checked against a live /model menu (see the note
// in README). It is used because it is the only shape that can express extra
// positions at all, and it degrades harmlessly: if Claude Code ignores the
// numbered variables the first three profiles still appear (they ride on
// Sonnet/Haiku/Fable) and the loaded model still appears in the singular
// custom entry — the user simply sees no entries from the fourth profile
// onwards.
func modelSlotEnvVars(slot ModelSlot) []string {
	if slot.ModelValue == "" {
		return nil
	}
	if slot.Kind != SlotCustom {
		name := standardSlotVar(slot)
		if name == "" {
			return nil
		}
		return []string{name + "=" + slot.ModelValue}
	}
	prefix := customSlotVarPrefix(slot.CustomIndex)
	vars := []string{prefix + "=" + slot.ModelValue}
	if slot.Name != "" {
		vars = append(vars, prefix+"_NAME="+slot.Name)
	}
	if slot.Description != "" {
		vars = append(vars, prefix+"_DESCRIPTION="+slot.Description)
	}
	return vars
}

// standardSlotVar names the variable behind a standard menu position. An
// unknown position yields "" and the caller publishes nothing for it.
func standardSlotVar(slot ModelSlot) string {
	switch slot.Kind {
	case SlotOpus:
		return "ANTHROPIC_DEFAULT_OPUS_MODEL"
	case SlotSonnet:
		return "ANTHROPIC_DEFAULT_SONNET_MODEL"
	case SlotHaiku:
		return "ANTHROPIC_DEFAULT_HAIKU_MODEL"
	case SlotFable:
		return "ANTHROPIC_DEFAULT_FABLE_MODEL"
	}
	return ""
}

// customSlotVarPrefix names the variable family behind custom position
// number index (1-based; index <= 1 is the singular, documented entry).
func customSlotVarPrefix(index int) string {
	if index <= 1 {
		return "ANTHROPIC_CUSTOM_MODEL_OPTION"
	}
	return "ANTHROPIC_CUSTOM_MODEL_OPTION_" + strconv.Itoa(index)
}

// BuildClaudeArgs returns the command-line arguments for the claude child
// process. In BOTH modes the session's starting model is pinned with
// --model, because without the pin Claude Code resumes the model persisted
// from an earlier session — and when that name no longer matches any entry
// of the /model menu (for example after switching the local model via -p)
// it is rendered as a phantom "Custom model" line without a label.
//
//   - local mode pins the loaded local alias (cfg.Alias): the session
//     starts on the model llama-server actually serves.
//   - hybrid mode pins the external model (cfg.OpenAIModel): that model
//     fills the four standard /model slots, so starting on it matches what
//     Claude Code shows as "Default (recommended)".
//
// When mcpConfigPath is set, Claude Code is pointed at that MCP
// configuration file, and --strict-mcp-config is appended when
// cfg.McpStrict is set (restricting Claude Code to exactly the servers in
// that file).
func BuildClaudeArgs(cfg *config.Config, mcpConfigPath string) []string {
	args := []string{}
	if cfg.OpenAIProviderConfigured() {
		if cfg.OpenAIModel != "" {
			args = append(args, "--model", cfg.OpenAIModel)
		}
	} else if cfg.Alias != "" {
		args = append(args, "--model", cfg.Alias)
	}
	if mcpConfigPath != "" {
		args = append(args, "--mcp-config", mcpConfigPath)
		if cfg.McpStrict {
			args = append(args, "--strict-mcp-config")
		}
	}
	return args
}

// ContextTokensPerSlot returns the per-slot context window that
// llama-server actually makes available to one session:
// CtxSize / Parallel (llama-server splits its --ctx-size across all
// --parallel slots). Returns 0 when either value is not a positive
// integer ("auto", "-1", "", garbage) — meaning "unknown, don't set
// CLAUDE_CODE_MAX_CONTEXT_TOKENS and let Claude Code fall back".
func ContextTokensPerSlot(cfg *config.Config) int {
	if cfg == nil {
		return 0
	}
	c, err := strconv.Atoi(strings.TrimSpace(cfg.CtxSize))
	if err != nil || c <= 0 {
		return 0
	}
	p := 1
	if s := strings.TrimSpace(cfg.Parallel); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 {
			return 0
		}
		p = v
	}
	return c / p
}

// AutoContextBudget returns the context window published to the interactive
// Claude Code session in auto mode: the largest per-slot window among the
// catalog profiles that serve ONE session (effective parallel == 1).
//
// Why a maximum: the child's environment is fixed at launch, but auto mode
// hot-swaps the local model underneath it. Publishing the planner's (small)
// window would make Claude Code compact long before a large worker's real
// limit. Profiles with parallel > 1 are deliberately excluded — their -c is
// split across slots, so it is not what one agent gets.
//
// The orchestrator does NOT use this for its own steps: it builds each
// step's environment from that worker's profile config, whose Mode is empty
// (mode is not inherited), so ContextTokensPerSlot gives the exact value.
//
// Returns 0 when nothing qualifies (no catalog, every profile multi-slot,
// or no numeric context) — the caller falls back to ContextTokensPerSlot.
// An empty Parallel means one slot, matching ContextTokensPerSlot.
func AutoContextBudget(cfg *config.Config) int {
	if cfg == nil {
		return 0
	}
	best := 0
	for _, pc := range cfg.Profiles {
		if pc == nil {
			continue
		}
		if p := strings.TrimSpace(pc.Parallel); p != "" {
			n, err := strconv.Atoi(p)
			if err != nil || n != 1 {
				continue
			}
		}
		if ctx := ContextTokensPerSlot(pc); ctx > best {
			best = ctx
		}
	}
	return best
}

// envHasKey reports whether env already contains a KEY=VALUE entry for key.
func envHasKey(env []string, key string) bool {
	prefix := key + "="
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			return true
		}
	}
	return false
}
