package cli

import (
	"sort"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// This module owns one responsibility: deciding WHAT the Claude Code /model
// menu contains — which model fills which slot. There is exactly one local
// model (the one llama-server loaded) and, optionally, one external
// OpenAI-compatible model, so the menu has no other choices to describe.
// It deliberately does not know how a slot is serialised: BuildClaudeEnv
// turns a []ModelSlot into environment variables (see modelmenuEnv naming in
// build.go), which is the only place that knows Claude Code reads its menu
// from the environment.

// SlotKind names a position in the /model menu.
type SlotKind int

// localModelRoute is the model ID that the proxy always routes to the local
// llama-server without a swap. It mirrors proxy.localModelName; the duplicate
// exists because cli cannot import proxy (cycle: proxy → cli → proxy).
// Currently unused: standard /model slots with no real profile to fill are
// left empty (Claude Code shows its builtin entry there) instead of being
// backfilled. Kept for a possible future re-introduction of backfill.
const localModelRoute = "llama-server"

const (
	// SlotOpus is the Opus position.
	SlotOpus SlotKind = iota
	// SlotSonnet is the Sonnet position.
	SlotSonnet
	// SlotHaiku is the Haiku position.
	SlotHaiku
	// SlotFable is the Fable position — the built-in top-tier entry Claude
	// Code shows between Opus and Sonnet.
	SlotFable
	// SlotCustom is the extra position Claude Code shows below the standard
	// ones. It carries the local model alias — the entry that routes the
	// request to llama-server in hybrid mode (the proxy recognises the alias,
	// see handlers.go).
	SlotCustom
)

// ModelSlot is one entry of the /model menu.
type ModelSlot struct {
	// Kind is the menu position this slot occupies.
	Kind SlotKind
	// CustomIndex numbers the SlotCustom entries, 1-based. Unused for the
	// standard positions.
	CustomIndex int
	// ModelValue is the model identifier Claude Code will put into its
	// requests for this slot.
	ModelValue string
	// Name is the human-readable label shown instead of ModelValue. Only
	// SlotCustom supports one; it is empty for the standard positions, which
	// display the bare identifier.
	Name string
	// Description is the explanatory line shown under Name (SlotCustom only).
	Description string
	// Filled reports whether a real model stands behind the slot.
	Filled bool
}

// BuildModelMenu computes the /model menu for Claude Code. There is exactly
// one local model (the one llama-server loaded) and, optionally, one external
// OpenAI-compatible model. All five standard positions (Opus/Sonnet/Haiku/
// Fable) plus the Custom entry are filled:
//   - local mode (no external provider): every position carries the local
//     model alias — the model llama-server actually serves;
//   - hybrid mode (external provider configured): the four standard positions
//     carry the external model, the Custom entry carries the local alias, so
//     selecting it routes the request to llama-server (the proxy recognises
//     the alias — see handlers.go).
//
// The first return value may be nil when cfg is nil or the local alias is
// empty (nothing to publish).
func BuildModelMenu(cfg *config.Config) []ModelSlot {
	if cfg == nil {
		return nil
	}
	// Auto mode: the orchestrator owns the local model and the proxy
	// ignores manual switch-to: requests (see proxy.handleMessages).
	// Advertising switch entries would offer choices that do nothing, so
	// the static layout is published: every slot carries the bare planner
	// alias, which never restarts the server.
	if cfg.AutoMode() {
		return buildStaticMenu(cfg)
	}
	if len(cfg.Profiles) > 0 {
		return buildDynamicMenu(cfg)
	}
	return buildStaticMenu(cfg)
}

// buildStaticMenu is the pre-profiles behaviour, preserved verbatim so
// configurations without a "profiles" section see byte-identical output.
func buildStaticMenu(cfg *config.Config) []ModelSlot {
	alias := cfg.Alias
	if alias == "" {
		return nil
	}
	custom := ModelSlot{
		Kind: SlotCustom, CustomIndex: 1,
		ModelValue: alias, Name: "local model", Filled: true,
	}
	if cfg.OpenAIProviderConfigured() {
		custom.Description = "Local llama-server model: " + alias
		ext := cfg.OpenAIModel
		return []ModelSlot{
			{Kind: SlotOpus, ModelValue: ext, Filled: true},
			{Kind: SlotSonnet, ModelValue: ext, Filled: true},
			{Kind: SlotHaiku, ModelValue: ext, Filled: true},
			{Kind: SlotFable, ModelValue: ext, Filled: true},
			custom,
		}
	}
	custom.Description = "Model llama-server loaded: " + alias
	return []ModelSlot{
		{Kind: SlotOpus, ModelValue: alias, Filled: true},
		{Kind: SlotSonnet, ModelValue: alias, Filled: true},
		{Kind: SlotHaiku, ModelValue: alias, Filled: true},
		{Kind: SlotFable, ModelValue: alias, Filled: true},
		custom,
	}
}

// buildDynamicMenu lays out the /model menu when a profile catalog is
// present. Claude Code reads exactly five positions (Opus, Sonnet, Haiku,
// Fable, Custom 1) — the numbered ANTHROPIC_CUSTOM_MODEL_OPTION_2 family is
// ignored by the client, so at most FOUR distinct profiles can be offered:
// the running one on Opus plus three others on Sonnet/Fable/Custom 1.
//
//   - Opus     = switch-to:<running alias>   → "Default (recommended)"
//   - Sonnet   = switch-to:<others[0]>
//   - Haiku    = BARE primary model          → background traffic never swaps
//   - Fable    = switch-to:<others[1]>
//   - Custom 1 = switch-to:<others[2]>
//
// Planner profiles (mode: "auto") are excluded from others: they execute
// nothing themselves, and every slot they take pushes a real executor out
// of the menu. They stay reachable via -p <name> and /model switch-to:<alias>.
func buildDynamicMenu(cfg *config.Config) []ModelSlot {
	current := cfg.Alias
	if current == "" {
		return nil
	}
	primary := PrimaryModel(cfg)

	var others []string
	for a, pc := range cfg.Profiles {
		if strings.EqualFold(a, current) {
			continue
		}
		if pc != nil && pc.AutoMode() {
			continue
		}
		others = append(others, a)
	}
	sort.Strings(others)

	op := config.SwitchPrefix + current
	so, fa, cu := "", "", ""
	if len(others) > 0 {
		so = config.SwitchPrefix + others[0]
	}
	if len(others) > 1 {
		fa = config.SwitchPrefix + others[1]
	}
	if len(others) > 2 {
		cu = config.SwitchPrefix + others[2]
	}

	slots := []ModelSlot{
		{Kind: SlotOpus, ModelValue: op, Filled: true},
		{Kind: SlotSonnet, ModelValue: so, Filled: so != ""},
		{Kind: SlotHaiku, ModelValue: primary, Filled: true},
		{Kind: SlotFable, ModelValue: fa, Filled: fa != ""},
	}
	if cu != "" {
		alias := strings.TrimPrefix(cu, config.SwitchPrefix)
		slots = append(slots, ModelSlot{
			Kind: SlotCustom, CustomIndex: 1,
			ModelValue:  cu,
			Name:        alias,
			Description: menuDescription(cfg, alias),
			Filled:      true,
		})
	}
	return slots
}

// menuDescription берёт описание профиля из конфиг-файла, если оно есть,
// иначе подставляет нейтральное "Profile: <alias>". Строка описания в
// /model однострочная, поэтому переводы строк схлопываются, а длинный
// текст обрезается.
func menuDescription(cfg *config.Config, alias string) string {
	const cap = 120
	d := strings.TrimSpace(cfg.ProfileDescriptions[alias])
	if d == "" {
		return "Profile: " + alias
	}
	d = strings.Join(strings.Fields(d), " ")
	if r := []rune(d); len(r) > cap {
		return string(r[:cap]) + "…"
	}
	return d
}
