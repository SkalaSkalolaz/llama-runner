package app

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// PrintClaudeDiagnostics prints the -v block describing the Claude Code launch:
// the executable and its working directory, the base URL Claude Code will talk
// to, and the ANTHROPIC_* model variables actually present in the child's
// environment.
//
// The model variables are read back from claudeEnv rather than derived from
// cfg.Alias, because what fills the slots depends on the launch mode and on
// the config profiles (see cli.BuildModelMenu) — printing cfg.Alias would
// make -v lie about what the child process really sees. The proxy token is
// never echoed, only its presence.
func PrintClaudeDiagnostics(stdout io.Writer, cfg *config.Config, claudePath, workDir, baseURL string, claudeEnv []string) {
	fmt.Fprint(stdout, i18n.TF(i18n.MsgClaudeRunLine, claudePath, workDir))
	fmt.Fprint(stdout, "  ", i18n.TF(i18n.MsgAnthropicBaseURL, baseURL))
	if cfg.ProxyToken != "" {
		fmt.Fprint(stdout, "  ", i18n.TF(i18n.MsgAnthropicTokenHidden))
	}
	for _, want := range []string{
		"CLAUDE_CODE_MAX_CONTEXT_TOKENS",
		"ANTHROPIC_DEFAULT_SONNET_MODEL",
		"ANTHROPIC_DEFAULT_HAIKU_MODEL",
		"ANTHROPIC_DEFAULT_FABLE_MODEL",
		"ANTHROPIC_DEFAULT_OPUS_MODEL",
		"ANTHROPIC_CUSTOM_MODEL_OPTION",
	} {
		for _, kv := range claudeEnv {
			if strings.HasPrefix(kv, want+"=") {
				fmt.Fprintf(stdout, "  %s\n", kv)
				break
			}
		}
	}
	// Кастомные слоты с суффиксом (_NAME, _DESCRIPTION, _2, _2_NAME, …)
	// в список выше не входят: их состав зависит от каталога. Без этого
	// прохода -v показывает лишь часть меню и расходится с тем, что
	// реально получил дочерний процесс.
	var extra []string
	for _, kv := range claudeEnv {
		k, _, ok := strings.Cut(kv, "=")
		if ok && strings.HasPrefix(k, "ANTHROPIC_CUSTOM_MODEL_OPTION_") {
			extra = append(extra, kv)
		}
	}
	sort.Strings(extra)
	for _, kv := range extra {
		fmt.Fprintf(stdout, "  %s\n", kv)
	}
	fmt.Fprintln(stdout)
}
