package cli

import (
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/agentkind"
	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// ValidateConfig checks cross-field consistency of a resolved config.Config before
// any process is started. It returns the first problem found:
//
//   - -ready-timeout must be strictly positive;
//   - -host must be non-blank;
//   - -port must be a number in 1..65535;
//   - -mcp-addr must be non-blank and, when the MCP proxy is enabled, a
//     valid host:port pair;
//   - -reasoning, when set, must be one of on, off, auto;
//   - -reasoning-budget, when set, must be an integer >= -1
//     (-1 = unlimited, 0 = disabled, N = token budget);
//   - the external OpenAI provider is all-or-nothing: supplying any of
//     -openai, -key or -model-openai requires all three, -openai must be a
//     parseable absolute URL, and -proxy-addr (if set) must be a valid
//     host:port pair.
func ValidateConfig(cfg *config.Config) error {
	if !config.ValidMode(cfg.Mode) {
		return i18n.Errorv(i18n.MsgErrModeBad, cfg.Mode)
	}
	if _, err := agentkind.ParseKind(cfg.Agent); err != nil {
		return err
	}
	// -task / -plan-only belong to the auto planner and to nothing else.
	// -task alone builds AND executes the plan; -plan-only stops after
	// printing it.
	if cfg.PlanOnly || cfg.Task != "" {
		if !cfg.AutoMode() {
			return i18n.Errorv(i18n.MsgErrTaskNeedsAuto)
		}
		if strings.TrimSpace(cfg.Task) == "" {
			return i18n.Errorv(i18n.MsgErrPlanOnlyNoTask)
		}
		if cfg.ServerOnly {
			return i18n.Errorv(i18n.MsgErrPlanOnlyServer)
		}
		if cfg.UpdateFlag {
			return i18n.Errorv(i18n.MsgErrPlanOnlyUpdate)
		}
	}
	if cfg.ReadyTimeout <= 0 {
		return i18n.Errorv(i18n.MsgErrReadyTimeoutPositive)
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return i18n.Errorv(i18n.MsgErrHostEmpty)
	}
	portNum, err := strconv.Atoi(cfg.Port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return i18n.Errorv(i18n.MsgErrPortBad, cfg.Port)
	}
	if strings.TrimSpace(cfg.McpAddr) == "" {
		return i18n.Errorv(i18n.MsgErrMcpAddrEmpty)
	}
	if cfg.McpProxy {
		if _, _, err := net.SplitHostPort(cfg.McpAddr); err != nil {
			return i18n.Errorv(i18n.MsgErrMcpAddrHostPort, cfg.McpAddr)
		}
	}

	if cfg.Reasoning != "" {
		switch cfg.Reasoning {
		case "on", "off", "auto":
		default:
			return i18n.Errorv(i18n.MsgErrReasoning, cfg.Reasoning)
		}
	}
	if cfg.ReasoningBudget != "" {
		n, err := strconv.Atoi(cfg.ReasoningBudget)
		if err != nil || n < -1 {
			return i18n.Errorv(i18n.MsgErrReasoningBudget, cfg.ReasoningBudget)
		}
	}
	if cfg.MaxRetries < 0 || cfg.MaxRetries > 5 {
		return i18n.Errorv(i18n.MsgErrMaxRetries, cfg.MaxRetries)
	}
	if cfg.OpenAIBaseURL != "" || cfg.OpenAIKey != "" || cfg.OpenAIModel != "" {
		if cfg.OpenAIBaseURL == "" {
			return i18n.Errorv(i18n.MsgErrOpenaiRequired)
		}
		// A key is expected — unless the user explicitly asked to go without
		// one (-key none / -key "", resolved into OpenAIKeyless before
		// validation). An unresolved empty key still means "nothing was
		// provided anywhere", which stays an error in hybrid mode.
		if cfg.OpenAIKey == "" && !cfg.OpenAIKeyless {
			return i18n.Errorv(i18n.MsgErrKeyRequired)
		}
		if cfg.OpenAIModel == "" {
			return i18n.Errorv(i18n.MsgErrModelOpenaiRequired)
		}
		if _, err := url.ParseRequestURI(cfg.OpenAIBaseURL); err != nil {
			return i18n.Errorv(i18n.MsgErrOpenaiURLBad, cfg.OpenAIBaseURL, err)
		}
		if cfg.ProxyAddr != "" {
			if _, _, err := net.SplitHostPort(cfg.ProxyAddr); err != nil {
				return i18n.Errorv(i18n.MsgErrProxyAddrBad, cfg.ProxyAddr)
			}
		}
	}
	if cfg.Resume {
		if !cfg.AutoMode() {
			return i18n.Errorv(i18n.MsgErrResumeNeedsAuto)
		}
		if cfg.PlanOnly {
			return i18n.Errorv(i18n.MsgErrResumePlanOnly)
		}
	}
	if cfg.RouterMode && len(cfg.Profiles) == 0 {
		return i18n.Errorv(i18n.MsgErrRouterNoProfiles)
	}
	// -switch-tool drives the hot-swap path (MCP switch_model → proxy
	// /internal/switch → rewrite the model field). In -restart mode there is
	// no router state to switch, so the combination is rejected outright
	// rather than silently doing nothing.
	if cfg.SwitchTool && cfg.RestartMode {
		return i18n.Errorv(i18n.MsgErrSwitchToolRestart)
	}
	// -statusline generates the statusline.sh script and prints the settings
	// snippet for the interactive Claude Code session. It has nothing to do
	// with -server (no Claude Code), auto mode (headless steps) or -update
	// (no session at all) — all three are rejected outright.
	if cfg.Statusline {
		if cfg.ServerOnly || cfg.AutoMode() || cfg.UpdateFlag {
			return i18n.Errorv(i18n.MsgErrStatuslineMode)
		}
		if cfg.Agent == string(agentkind.KindOpenCode) {
			return i18n.Errorv(i18n.MsgErrStatuslineAgent)
		}
	}
	// Slack: the bot needs both tokens to connect via Socket Mode. They may
	// come from flags or the environment (resolved in ParseFlagsWithHome), so
	// by here an empty value means "nowhere to find it" — a hard error rather
	// than a bot that silently never connects.
	if cfg.SlackEnabled {
		if strings.TrimSpace(cfg.SlackToken) == "" {
			return i18n.Errorv(i18n.MsgErrSlackTokenRequired)
		}
		if strings.TrimSpace(cfg.SlackAppToken) == "" {
			return i18n.Errorv(i18n.MsgErrSlackAppTokenReq)
		}

		// Формат ловит сдвиг аргументов ("-slack-app-token export xapp-...")
		// до запуска llama-server: иначе мусор уходит в apps.connections.open
		// и всплывает как непонятный invalid_auth уже посреди прогона.
		if !strings.HasPrefix(cfg.SlackToken, "xoxb-") {
			return i18n.Errorv(i18n.MsgErrSlackTokenFormat, "-slack-token", "xoxb-")
		}
		if !strings.HasPrefix(cfg.SlackAppToken, "xapp-") {
			return i18n.Errorv(i18n.MsgErrSlackTokenFormat, "-slack-app-token", "xapp-")
		}
		// The bot serves the orchestrator (AUTO) or the proxy (CHAT). MODE 1
		// (-server) has neither, and -plan-only exits before the bot could
		// connect — both combinations are rejected outright rather than
		// starting a bot that can never do anything.
		if cfg.ServerOnly {
			return i18n.Errorv(i18n.MsgErrSlackServerOnly)
		}
		if cfg.PlanOnly {
			return i18n.Errorv(i18n.MsgErrSlackPlanOnly)
		}
	}
	return nil
}

// ResolveChatTemplate turns the raw -chat-template value into the path (or
// "") actually used.
//
// Any value other than the literal "auto" — an explicit path or an empty
// string meaning "no external template" — is returned unchanged. For "auto"
// the model file name is inspected: if its base name contains "qwen"
// (case-insensitively), the fallback path is selected; otherwise "" is
// returned, letting llama-server use the template embedded in the GGUF.
//
// fallback is the auto-mode target path, configurable via
// config.Config.ChatTemplateFallback (previously hardcoded), so it is supplied by
// the caller rather than being a constant here.
func ResolveChatTemplate(raw, modelPath, fallback string) string {
	if raw != "auto" {
		return raw
	}
	if strings.Contains(strings.ToLower(filepath.Base(modelPath)), "qwen") {
		return fallback
	}
	return ""
}

// ValidateTemplatePath expands raw (which may start with "~") to an absolute
// path and checks that it refers to a regular file, returning that absolute
// path.
//
// An empty raw is always valid and yields ("", nil). When the file is
// missing (or is not a regular file), behaviour depends on explicit:
// a template the user named via -chat-template/chatTemplate is a hard error,
// while an auto-detected one degrades quietly to ("", nil) so llama-server
// falls back to the template embedded in the GGUF.
func ValidateTemplatePath(raw, home string, explicit bool) (string, error) {
	if raw == "" {
		return "", nil
	}
	p, err := filepath.Abs(config.ExpandHome(raw, home))
	if err != nil {
		return "", i18n.Errorf(i18n.MsgErrTemplateAbs, err)
	}
	info, statErr := os.Stat(p)
	if statErr != nil || !info.Mode().IsRegular() {
		if explicit {
			return "", i18n.Errorv(i18n.MsgErrTemplateMissing, p, statErr)
		}
		return "", nil
	}
	return p, nil
}
