package slack

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/slack-go/slack"
	"github.com/slack-go/slack/socketmode"
)

// BotConfig holds everything NewBot needs. The two tokens are secrets and come
// only from flags or the environment (SLACK_BOT_TOKEN / SLACK_APP_TOKEN), never
// from the config file.
type BotConfig struct {
	// Token is the bot token (xoxb-), used for Web API calls (posting
	// messages). Required.
	Token string
	// AppToken is the app-level token (xapp-), used by Socket Mode to open the
	// WebSocket (apps.connections.open). Required.
	AppToken string
	// Channel is the channel ID (or name) that notifications are posted to.
	// Required.
	Channel string
	// AllowedUsers is the allowlist of Slack user IDs permitted to drive the
	// bot. Empty means "allow everyone"; the bot warns about that at startup.
	AllowedUsers []string
	// Stderr receives WARNING lines (empty allowlist, connection failure),
	// following the project convention of writing warnings to stderr. When nil,
	// io.Discard is used.
	Stderr io.Writer
	// Audit receives one line per command (user, command, args, time) per
	// design doc §7.3. When nil, audit lines go to Stderr so they are never
	// silently dropped; callers that want a dedicated log file set this.
	Audit io.Writer
}

// Bot is the Socket Mode client. It implements Notifier (Send / SendWithButtons)
// so the Dispatcher and EventsHandler post through it, and Run drives the
// connection lifecycle. The bot is never on the critical path: a connection
// failure is a WARNING and Run returns nil so llama-runner keeps running.
type Bot struct {
	appToken string
	liveness
	api        *slack.Client
	socket     *socketmode.Client
	adapter    Adapter
	mode       Mode
	channel    string
	users      map[string]bool
	stderr     io.Writer
	audit      io.Writer
	dispatcher *Dispatcher
}

// compile-time check that Bot satisfies the Notifier used by the router and the
// event bridge.
var _ Notifier = (*Bot)(nil)

// NewBot validates the config and builds the bot. It returns an error when a
// required token or the channel is missing. The bot token authenticates Web API
// calls; the app-level token authenticates the Socket Mode connection.
func NewBot(cfg BotConfig, adapter Adapter, mode Mode) (*Bot, error) {
	if strings.TrimSpace(cfg.Token) == "" {
		return nil, errors.New("slack bot token is required (-slack-token or SLACK_BOT_TOKEN)")
	}
	if strings.TrimSpace(cfg.AppToken) == "" {
		return nil, errors.New("slack app-level token is required for Socket Mode (-slack-app-token or SLACK_APP_TOKEN)")
	}
	if strings.TrimSpace(cfg.Channel) == "" {
		return nil, errors.New("slack channel is required (-slack-channel)")
	}

	stderr := cfg.Stderr
	if stderr == nil {
		stderr = io.Discard
	}
	// Audit defaults to stderr so command lines are never silently dropped;
	// a caller that wants a dedicated log file sets BotConfig.Audit.
	audit := cfg.Audit
	if audit == nil {
		audit = stderr
	}

	users := make(map[string]bool, len(cfg.AllowedUsers))
	for _, u := range cfg.AllowedUsers {
		if u = strings.TrimSpace(u); u != "" {
			users[u] = true
		}
	}
	if len(users) == 0 {
		fmt.Fprint(stderr, i18n.T(i18n.MsgWarnSlackNoUsers))
	}

	// The bot token serves Web API calls; the app-level token is what Socket
	// Mode uses to open the connection (apps.connections.open reads
	// appLevelToken, not token).
	api := slack.New(cfg.Token, slack.OptionAppLevelToken(cfg.AppToken))
	socket := socketmode.New(api)

	b := &Bot{
		api:     api,
		socket:  socket,
		adapter: adapter,
		mode:    mode,
		channel: cfg.Channel,
		users:   users,
		stderr:  stderr,
		audit:   audit,
	}
	b.dispatcher = NewDispatcher(adapter, mode, b, users)
	b.dispatcher.audit = audit
	b.appToken = cfg.AppToken
	return b, nil
}

// Run connects in Socket Mode and blocks until ctx is cancelled. It posts a
// welcome message on the first successful connection, then dispatches slash
// commands and button actions to the router. Reconnection is delegated to
// socketmode (it retries recoverable connection errors with its own backoff and
// honours Slack's "disconnect" hint). A hard connection failure — e.g. an
// invalid token — is reported as a WARNING and Run returns nil: the bot is not
// fatal, so llama-runner continues without it.
func (b *Bot) Run(ctx context.Context) error {
	defer b.markStopped()
	b.probeAppToken(ctx)
	// MsgSlackStarting announces the attempt on stderr (the diagnostics
	// channel), so an operator watching the log sees the bot trying to connect
	// before it either succeeds or reports a failure.
	fmt.Fprint(b.stderr, i18n.T(i18n.MsgSlackStarting))
	errCh := make(chan error, 1)
	go func() { errCh <- b.socket.RunContext(ctx) }()

	welcomed := false
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errCh:
			if ctx.Err() != nil {
				// Clean shutdown: the context was cancelled, not a failure.
				return nil
			}
			fmt.Fprint(b.stderr, i18n.TF(i18n.MsgSlackConnectFailed, err))
			return nil
		case ev, ok := <-b.socket.Events:
			if !ok {
				// Events channel closed; RunContext reports the cause on errCh.
				continue
			}
			if ev.Type == socketmode.EventTypeConnected && !welcomed {
				welcomed = true
				// MsgSlackConnected confirms the connection on stderr; the
				// channel-specific welcome goes to the Slack channel.
				fmt.Fprint(b.stderr, FormatConnected(b.channel))
				b.sendWelcome()
			}
			b.handleEvent(ctx, &ev)
		}
	}
}

// handleEvent dispatches a single Socket Mode event. Slash commands and
// interactive (button) actions are routed to the Dispatcher; message events
// carry the thread context the CHAT-mode conversation is built on (a slash
// command carries no thread_ts); every other event type (hello, disconnect,
// connection_error, …) is handled inside socketmode and needs no action here.
func (b *Bot) handleEvent(ctx context.Context, ev *socketmode.Event) {
	switch ev.Type {
	case socketmode.EventTypeSlashCommand:
		sc, ok := ev.Data.(slack.SlashCommand)
		if !ok {
			return
		}
		b.ack(ev)
		_ = b.dispatcher.Handle(ctx, sc.UserID, sc.Text)
	case socketmode.EventTypeInteractive:
		ic, ok := ev.Data.(slack.InteractionCallback)
		if !ok {
			return
		}
		b.ack(ev)
		value := firstActionValue(ic)
		if value == "" {
			return
		}
		_ = b.dispatcher.HandleAction(ic.User.ID, value)
	case socketmode.EventTypeEventsAPI:
		b.handleMessageEvent(ctx, ev)
	}
}

// handleMessageEvent handles a message event (EventTypeEventsAPI). In CHAT
// mode a message that is a reply in a thread (ThreadTimestamp != "") and comes
// from an allowed user is treated as a conversation turn: the adapter answers
// with the thread's history and the reply is posted back in the same thread.
// Messages in AUTO mode, from disallowed users, in other channels, or posted
// by the bot itself are ignored.
func (b *Bot) handleMessageEvent(ctx context.Context, ev *socketmode.Event) {
	me, ok := ev.Data.(slack.MessageEvent)
	if !ok {
		return
	}
	threadTS, text, ok := b.chatTurn(me)
	if !ok {
		return
	}
	ca, ok := b.adapter.(*ChatAdapter)
	if !ok {
		return
	}
	reply, err := ca.Chat(ctx, threadTS, text)
	if err != nil {
		_ = b.SendInThread(threadTS, FormatAskError(err))
		return
	}
	// No clip here: SendInThread clips at the transport level.
	_ = b.SendInThread(threadTS, reply)
}

// chatTurn decides whether a message event is a CHAT-mode conversation turn
// and, if so, returns its thread timestamp and text. It reports false for:
// AUTO mode, messages without a thread timestamp (the context is per-thread),
// the bot's own messages and subtypes (edits, deletes, joins), messages in
// other channels, disallowed users, and empty text. Extracted from
// handleMessageEvent so the routing decision is unit-testable without a live
// Slack connection.
func (b *Bot) chatTurn(me slack.MessageEvent) (threadTS, text string, ok bool) {
	if b.mode != ModeChat {
		return "", "", false
	}
	// Only threads: a top-of-channel message has no ThreadTimestamp, and the
	// conversation context is per-thread (design doc §5.2).
	threadTS = strings.TrimSpace(me.ThreadTimestamp)
	if threadTS == "" {
		return "", "", false
	}
	// Ignore the bot's own messages and subtypes (edits, deletes, joins).
	if me.BotID != "" || me.SubType != "" {
		return "", "", false
	}
	// Only the configured channel.
	if me.Channel != b.channel {
		return "", "", false
	}
	// Allowlist, exactly as for slash commands.
	if !b.dispatcher.permitted(me.User) {
		return "", "", false
	}
	text = strings.TrimSpace(me.Text)
	if text == "" {
		return "", "", false
	}
	return threadTS, text, true
}

// ack acknowledges a Socket Mode request so Slack does not retry it. Slack
// expects an ack within a few seconds; we ack before doing the (possibly slow)
// work of routing the command, since the reply is posted as a separate message.
func (b *Bot) ack(ev *socketmode.Event) {
	if ev.Request == nil {
		return
	}
	_ = b.socket.Ack(*ev.Request)
}

// sendWelcome posts the mode-specific greeting to the configured channel.
func (b *Bot) sendWelcome() {
	text := FormatWelcome(b.mode, "", 0, b.adapter.CurrentModel())
	if b.mode == ModeAuto {
		if st, err := b.adapter.Status(); err == nil {
			text = FormatWelcome(ModeAuto, st.Task, st.StepTotal, "")
		}
	}
	_ = b.Send(text)
}

// firstActionValue returns the Value of the first block action in an
// interactive callback (e.g. "retry:1"), or "" when there is none.
func firstActionValue(ic slack.InteractionCallback) string {
	for _, a := range ic.ActionCallback.BlockActions {
		if a != nil && a.Value != "" {
			return a.Value
		}
	}
	return ""
}

// Send posts a plain text message to the configured channel. It implements
// Notifier.
func (b *Bot) Send(text string) error {
	_, _, err := b.api.PostMessageContext(context.Background(), b.channel,
		slack.MsgOptionText(clip(text), false))
	return err
}

// SendInThread posts a plain text message as a reply in the given Slack
// thread (thread_ts). An empty threadTS posts to the channel (same as Send).
// It is the thread-aware counterpart of Send used by the CHAT-mode message
// handler so a conversation stays in its thread.
func (b *Bot) SendInThread(threadTS, text string) error {
	opts := []slack.MsgOption{slack.MsgOptionText(clip(text), false)}
	if strings.TrimSpace(threadTS) != "" {
		opts = append(opts, slack.MsgOptionTS(threadTS))
	}
	_, _, err := b.api.PostMessageContext(context.Background(), b.channel, opts...)
	return err
}

// SendSeed posts a plain text message to the configured channel and returns
// the timestamp of the posted message, so the caller can bind a thread to it
// (ThreadSeeder). The clip happens here, at the transport level, exactly as
// in Send.
func (b *Bot) SendSeed(text string) (string, error) {
	// PostMessageContext returns (channelID, timestamp, err): the timestamp
	// is the SECOND string — the thread ts the caller binds to.
	_, ts, err := b.api.PostMessageContext(context.Background(), b.channel,
		slack.MsgOptionText(clip(text), false))
	if err != nil {
		return "", err
	}
	if ts == "" {
		return "", errors.New("slack returned no message timestamp")
	}
	return ts, nil
}

// SendWithButtons posts a Block Kit message carrying action buttons. Each
// button's Value is the action payload the bot parses on click (e.g.
// "retry:1"). It implements Notifier.
func (b *Bot) SendWithButtons(text string, buttons []Button) error {
	section := slack.NewSectionBlock(
		slack.NewTextBlockObject(slack.MarkdownType, clip(text), false, false),
		nil, nil)

	elements := make([]slack.BlockElement, 0, len(buttons))
	for _, btn := range buttons {
		el := slack.NewButtonBlockElement(btn.Value, btn.Value,
			slack.NewTextBlockObject(slack.PlainTextType, btn.Label, false, false))
		if btn.Style == "danger" {
			el.WithStyle(slack.StyleDanger)
		}
		elements = append(elements, el)
	}

	opts := []slack.MsgOption{slack.MsgOptionBlocks(section)}
	if len(elements) > 0 {
		opts = append(opts, slack.MsgOptionBlocks(slack.NewActionBlock("llama-actions", elements...)))
	}
	_, _, err := b.api.PostMessageContext(context.Background(), b.channel, opts...)
	return err
}
