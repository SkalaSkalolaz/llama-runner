package app

import (
	"context"
	"io"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/slack"
)

// newSlackBot is the construction seam for the Socket Mode bot: tests
// replace it to observe the wiring without a real Slack connection. The
// production value is slack.NewBot.
var newSlackBot = slack.NewBot

// startSlackBot builds and launches the Socket Mode bot for one of the two
// integrations:
//
//   - AUTO (the orchestrator runs in-process): the bot reports run/step
//     lifecycle events and accepts pause/resume/abort/retry/skip commands.
//     ctrl and status are shared with the run — the same pointers the
//     orchestrator's Options and the EventsHandler hold — so commands reach
//     the running plan and /llama status reflects it.
//   - CHAT (Claude Code in front of the proxy): the bot answers questions
//     against the local model and switches models through the swapper.
//
// logWriter receives the bot's runtime diagnostics (WARNING lines, audit
// lines) — typically the slack.log file sink, never the process stderr,
// which belongs to the Claude Code TUI in interactive mode. When nil, the
// bot falls back to io.Discard.
//
// It returns the bot (the caller wires it as the EventsHandler's Notifier)
// and a cancel func that stops the connection; callers defer the cancel next
// to the other cleanup. The bot is never on the critical path: a connection
// failure is a WARNING in logWriter and Run returns nil, so llama-runner keeps
// running without notifications.
func startSlackBot(ctx context.Context, cfg *config.Config, adapter slack.Adapter,
	mode slack.Mode, stderr io.Writer, logWriter io.Writer) (*slack.Bot, context.CancelFunc, error) {

	if logWriter == nil {
		logWriter = io.Discard
	}
	botCfg := slack.BotConfig{
		Token:        cfg.SlackToken,
		AppToken:     cfg.SlackAppToken,
		Channel:      cfg.SlackChannel,
		AllowedUsers: cfg.SlackAllowedUsers,
		Stderr:       logWriter,
		Audit:        logWriter,
	}
	bot, err := newSlackBot(botCfg, adapter, mode)
	if err != nil {
		return nil, nil, err
	}
	botCtx, cancel := context.WithCancel(ctx)
	go func() {
		// Run blocks for the life of the connection; a hard failure is
		// already reported by the bot itself (WARNING + nil return).
		if rerr := bot.Run(botCtx); rerr != nil {
			// Defensive: bot.Run is documented to return nil on
			// connection failure. A non-nil error means a bug in the
			// bot — surface it rather than swallow it.
			_, _ = io.WriteString(stderr, i18n.TF(i18n.MsgSlackConnectFailed, rerr))
		}
	}()
	return bot, cancel, nil
}
