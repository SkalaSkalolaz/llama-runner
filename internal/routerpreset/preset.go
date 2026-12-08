// Package routerpreset generates a llama-server --models-preset INI file
// from the profile catalog. Each profile becomes a section named by its
// alias (the canonical routing id); the [*] section carries parameters
// shared by all models. Router-controlled keys (host, port, api-key,
// server-level alias) are never emitted — the router overwrites them.
package routerpreset

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// Generate builds the INI content for llama-server --models-preset.
// profiles maps alias → merged profile config; root supplies fallbacks
// for fields a profile does not set (though profiles are already merged
// with root at parse time, so root is mainly for the [*] section).
// Returns an error when profiles is empty or a model path cannot be resolved.
func Generate(profiles map[string]*config.Config, root *config.Config, home string) ([]byte, error) {
	if len(profiles) == 0 {
		return nil, fmt.Errorf("routerpreset: empty profile catalog")
	}

	// Collect and sort aliases for deterministic output.
	aliases := make([]string, 0, len(profiles))
	for a := range profiles {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)

	var b strings.Builder

	// [*] global section: only truly shared params (tools, jinja, fa).
	// Per-model params (c, temp, parallel, reasoning) stay in sections.
	b.WriteString("[*]\n")
	if root != nil {
		writeKV(&b, "tools", root.Tools)
		if root.Jinja {
			b.WriteString("jinja = true\n")
		}
		writeKV(&b, "fa", root.FlashAttn)
	}
	b.WriteString("\n")

	for _, alias := range aliases {
		pc := profiles[alias]
		if pc == nil {
			continue
		}
		fmt.Fprintf(&b, "[%s]\n", alias)

		// model = absolute path to GGUF
		modelPath, err := resolveAbsPath(pc.Model, home)
		if err != nil {
			return nil, fmt.Errorf("routerpreset: profile %q: %w", alias, err)
		}
		fmt.Fprintf(&b, "model = %s\n", modelPath)

		// Per-model parameters — only when set.
		writeKV(&b, "c", pc.CtxSize)
		writeKV(&b, "b", pc.BatchSize)
		writeKV(&b, "ub", pc.UbatchSize)
		writeKV(&b, "fa", pc.FlashAttn)
		writeKV(&b, "parallel", pc.Parallel)
		writeKV(&b, "temp", pc.Temp)
		writeKV(&b, "top-p", pc.TopP)
		writeKV(&b, "cache-type-k", pc.CacheTypeK)
		writeKV(&b, "cache-type-v", pc.CacheTypeV)
		writeKV(&b, "fit", pc.FitMode)
		writeKV(&b, "n-gpu-layers", pc.NGL)
		writeKV(&b, "reasoning", pc.Reasoning)
		writeKV(&b, "reasoning-budget", pc.ReasoningBudget)

		if pc.Jinja {
			b.WriteString("jinja = true\n")
		}
		writeKV(&b, "tools", pc.Tools)

		// Chat template: only when explicitly set (not "auto").
		if pc.ChatTemplate != "" && pc.ChatTemplate != "auto" {
			tmplPath, err := resolveAbsPath(pc.ChatTemplate, home)
			if err == nil {
				fmt.Fprintf(&b, "chat-template-file = %s\n", tmplPath)
			}
		}

		// Mmproj
		if pc.Mmproj != "" {
			mmPath, err := resolveAbsPath(pc.Mmproj, home)
			if err == nil {
				fmt.Fprintf(&b, "mmproj = %s\n", mmPath)
			}
		}

		// OverrideKV: comma-separated list
		if len(pc.OverrideKV) > 0 {
			fmt.Fprintf(&b, "override-kv = %s\n", strings.Join(pc.OverrideKV, ","))
		}

		// Speculative decoding
		writeKV(&b, "spec-type", pc.SpecType)
		writeKV(&b, "model-draft", pc.SpecDraftModel)
		writeKV(&b, "spec-draft-n-max", pc.SpecDraftNMax)
		writeKV(&b, "spec-draft-ngl", pc.SpecDraftNGL)

		b.WriteString("\n")
	}

	return []byte(b.String()), nil
}

// writeKV writes "key = value\n" when value is non-empty.
func writeKV(b *strings.Builder, key, value string) {
	if value != "" {
		fmt.Fprintf(b, "%s = %s\n", key, value)
	}
}

// resolveAbsPath expands ~ and makes the path absolute relative to home.
func resolveAbsPath(p, home string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("empty path")
	}
	expanded := config.ExpandHome(p, home)
	abs, err := filepath.Abs(expanded)
	if err != nil {
		return "", err
	}
	return abs, nil
}
