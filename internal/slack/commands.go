package slack

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// Notifier posts messages to the Slack channel. The Bot implements it with the
// real slack.Client; tests use a mock. SendWithButtons posts a Block Kit
// message carrying action buttons (used for the Retry/Skip/Abort controls on a
// failed step).
type Notifier interface {
	// Send posts a plain text message to the configured channel.
	Send(text string) error
	// SendWithButtons posts a message with action buttons. Each button's Value
	// is an action payload the bot parses on click (e.g. "retry:1").
	SendWithButtons(text string, buttons []Button) error
}

// Command is a parsed /llama invocation.
type Command struct {
	// Name is the subcommand ("status", "pause", "ask", …), lower-cased.
	Name string
	// Args is the remainder of the text after the name, trimmed.
	Args string
	// UserID is the Slack user who issued the command (for the allowlist).
	UserID string
	// ThreadTS, when non-empty, is the thread to reply in.
	ThreadTS string
}

// ContextClearer is an optional Adapter extension: an adapter that holds
// conversation context implements it so /llama clear can drop that context.
// ChatAdapter implements it (per-thread FIFO history); adapters without
// context need not.
type ContextClearer interface {
	// ClearContext drops all conversation history.
	ClearContext()
}

// ContextualChatter is an optional Adapter extension: an adapter that keeps a
// per-conversation context implements it, so /llama ask|chat can carry the
// user's conversation history instead of a stateless one-shot Ask. ChatAdapter
// satisfies it (Chat(ctx, key, prompt) with key = "user:"+userID); adapters
// without context need not — the dispatcher falls back to Ask.
type ContextualChatter interface {
	// Chat answers a prompt within the conversation identified by key.
	Chat(ctx context.Context, key, prompt string) (string, error)
}

// ThreadBinder is an optional Adapter extension: an adapter that can attach a
// Slack thread to a conversation key implements it, so a thread seeded from a
// slash-command answer continues that conversation. ChatAdapter implements it
// (threadAlias map under histMu).
type ThreadBinder interface {
	// BindThread records that threadTS belongs to the conversation convKey.
	BindThread(threadTS, convKey string)
}

// ThreadSeeder is an optional Notifier extension: a notifier that can post a
// message and return its thread timestamp implements it, so the dispatcher
// can seed a thread for a slash-command answer and bind it to the user's
// conversation. Bot implements it (SendSeed); notifiers without it need not —
// the dispatcher falls back to the plain Send.
type ThreadSeeder interface {
	// SendSeed posts text and returns the timestamp of the posted message.
	SendSeed(text string) (threadTS string, err error)
}

// ToolChatter is an optional Adapter extension: an adapter that supports the
// tool-use agent loop implements it, so /llama tool can execute tools on
// behalf of the user. ChatAdapter implements it (Tool method); adapters
// without tool support need not — the dispatcher reports "not supported".
type ToolChatter interface {
	// Tool executes a tool-use agent loop: sends the prompt with tool
	// definitions, executes any tool_use blocks, and loops until the model
	// returns a final text response. The actionLog callback receives one
	// line per tool invocation for audit.
	Tool(ctx context.Context, prompt string, actionLog func(string)) (string, error)
}

// ParseCommand parses the text of a slash command. The leading "/llama" (or
// any leading slash token) is stripped, then the first word is the name and
// the rest are the args. An empty or nameless text yields an empty Name.
func ParseCommand(text string) Command {
	t := strings.TrimSpace(text)
	// Strip a leading slash-command path such as "/llama" or "/llama-runner".
	if strings.HasPrefix(t, "/") {
		if i := strings.IndexAny(t, " \t"); i >= 0 {
			t = strings.TrimSpace(t[i:])
		} else {
			t = ""
		}
	}
	if t == "" {
		return Command{}
	}
	name, args := "", ""
	if i := strings.IndexAny(t, " \t"); i >= 0 {
		name = strings.ToLower(t[:i])
		args = strings.TrimSpace(t[i:])
	} else {
		name = strings.ToLower(t)
	}
	return Command{Name: name, Args: args}
}

// Dispatcher routes /llama commands and button actions to the Adapter and
// posts the replies through the Notifier. It enforces the allowlist before
// any adapter call: a command from a user who is not allowed gets the
// "unauthorized" reply and changes nothing.
//
// allowed maps a user ID to "permitted". An empty (or nil) map means "allow
// everyone", which the bot warns about at startup.
type Dispatcher struct {
	adapter Adapter
	mode    Mode
	notify  Notifier
	allowed map[string]bool
	// audit receives one line per command (user, command, args, time) per
	// design doc §7.3. Set by NewBot; nil disables audit logging.
	audit io.Writer
}

// NewDispatcher builds a command dispatcher.
func NewDispatcher(adapter Adapter, mode Mode, notify Notifier, allowed map[string]bool) *Dispatcher {
	return &Dispatcher{adapter: adapter, mode: mode, notify: notify, allowed: allowed}
}

// permitted reports whether userID may issue commands. An empty allowlist
// permits everyone.
func (d *Dispatcher) permitted(userID string) bool {
	if len(d.allowed) == 0 {
		return true
	}
	return d.allowed[userID]
}

// Handle parses raw slash-command text, enforces the allowlist, routes the
// command and posts the reply. It returns a non-nil error only when posting
// the reply itself fails; a bad command or an adapter error is reported to the
// user as a message, not as a Go error.
//
// Every command is audit-logged (user, command, args, time — design doc §7.3)
// before the allowlist check, so even rejected commands leave a trace.
func (d *Dispatcher) Handle(ctx context.Context, userID, text string) error {
	cmd := ParseCommand(text)
	cmd.UserID = userID
	d.auditCommand(userID, cmd)
	if cmd.Name == "" {
		return d.notify.Send(FormatHelp(d.mode))
	}
	if !d.permitted(userID) {
		return d.notify.Send(FormatUnauthorized())
	}
	return d.route(ctx, cmd)
}

// auditCommand writes one audit line for a command (user, command, args,
// time). It is a no-op when no audit writer is installed.
func (d *Dispatcher) auditCommand(userID string, cmd Command) {
	if d.audit == nil {
		return
	}
	_, _ = fmt.Fprintln(d.audit, i18n.TF(i18n.MsgSlackAudit,
		userID, cmd.Name, cmd.Args, time.Now().Format(time.RFC3339)))
}

// route dispatches a parsed command to the adapter for the active mode.
func (d *Dispatcher) route(ctx context.Context, cmd Command) error {
	if d.mode == ModeChat {
		return d.routeChat(ctx, cmd)
	}
	return d.routeAuto(ctx, cmd)
}

// routeAuto handles the AUTO-mode command set.
func (d *Dispatcher) routeAuto(ctx context.Context, cmd Command) error {
	switch cmd.Name {
	case "help":
		return d.notify.Send(FormatHelp(ModeAuto))
	case "status":
		st, err := d.adapter.Status()
		if err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatStatus(st))
	case "pause":
		if err := d.adapter.Pause(); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatPaused())
	case "resume":
		if err := d.adapter.Resume(); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatResumed())
	case "abort":
		if err := d.adapter.Abort(); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatAborted())
	case "retry":
		if cmd.Args == "" {
			return d.notify.Send(FormatMissingArg(FormatHelp(ModeAuto)))
		}
		if err := d.adapter.Retry(cmd.Args); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatRetryQueued(cmd.Args))
	case "skip":
		if cmd.Args == "" {
			return d.notify.Send(FormatMissingArg(FormatHelp(ModeAuto)))
		}
		if err := d.adapter.Skip(cmd.Args); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatSkipQueued(cmd.Args))
	default:
		return d.notify.Send(FormatUnknownCommand(cmd.Name, FormatHelp(ModeAuto)))
	}
}

// routeChat handles the CHAT-mode command set.
func (d *Dispatcher) routeChat(ctx context.Context, cmd Command) error {
	switch cmd.Name {
	case "help":
		return d.notify.Send(FormatHelp(ModeChat))
	case "ask", "chat":
		if cmd.Args == "" {
			return d.notify.Send(FormatMissingArg(FormatHelp(ModeChat)))
		}
		// Contextual path: when the adapter keeps a per-conversation
		// context (ContextualChatter), the turn runs under the user's
		// conversation key so ask/chat remember the dialogue. Adapters
		// without context fall back to the stateless Ask (backward
		// compatibility).
		var reply string
		var err error
		if cc, ok := d.adapter.(ContextualChatter); ok {
			reply, err = cc.Chat(ctx, "user:"+cmd.UserID, cmd.Args)
		} else {
			reply, err = d.adapter.Ask(ctx, cmd.Args)
		}
		if err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		// No clip here: the Bot clips at the transport level (Send), and
		// clipping twice would truncate the reply before the transport cap.
		//
		// Thread seeding: when the notifier can post a message and return
		// its timestamp (ThreadSeeder), the answer opens a thread and the
		// thread is bound to the user's conversation key, so follow-up
		// messages in that thread continue the dialogue. Any failure (or a
		// notifier without the interface) falls back to the plain Send —
		// existing mocks keep working.
		if seeder, ok := d.notify.(ThreadSeeder); ok {
			if ts, serr := seeder.SendSeed(reply); serr == nil && ts != "" {
				if binder, ok := d.adapter.(ThreadBinder); ok {
					binder.BindThread(ts, "user:"+cmd.UserID)
				}
				return nil
			}
		}
		return d.notify.Send(reply)
	case "model":
		if cmd.Args == "" {
			return d.notify.Send(FormatModels(d.adapter.Models(), d.adapter.CurrentModel()))
		}
		if err := d.adapter.SwitchModel(ctx, cmd.Args); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatSwitched(cmd.Args))
	case "clear":
		// Drop the conversation history. The adapter may implement
		// ContextClearer (ChatAdapter does); when it does, its history is
		// cleared, otherwise this is a plain acknowledgement.
		if cc, ok := d.adapter.(ContextClearer); ok {
			cc.ClearContext()
		}
		return d.notify.Send(FormatCleared())
	case "tool":
		if cmd.Args == "" {
			return d.notify.Send(FormatMissingArg(FormatHelp(ModeChat)))
		}
		// Tool-use agent loop: the adapter must implement ToolChatter.
		tc, ok := d.adapter.(ToolChatter)
		if !ok {
			return d.notify.Send(FormatAskError(fmt.Errorf("tool command not supported")))
		}
		// Execute the tool loop with audit logging.
		reply, err := tc.Tool(ctx, cmd.Args, func(action string) {
			// Audit log each tool action.
			d.auditCommand(cmd.UserID, Command{Name: "tool_action", Args: action})
		})
		if err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(reply)
	default:
		return d.notify.Send(FormatUnknownCommand(cmd.Name, FormatHelp(ModeChat)))
	}
}

// HandleAction routes an interactive button click. The value is an action
// payload such as "retry:1", "skip:2" or "abort". The allowlist is enforced
// exactly as for slash commands.
func (d *Dispatcher) HandleAction(userID, value string) error {
	if !d.permitted(userID) {
		return d.notify.Send(FormatUnauthorized())
	}
	action, arg := value, ""
	if i := strings.Index(value, ":"); i >= 0 {
		action, arg = value[:i], strings.TrimSpace(value[i+1:])
	}
	switch action {
	case "abort":
		if err := d.adapter.Abort(); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatAborted())
	case "retry":
		if arg == "" {
			return d.notify.Send(FormatMissingArg(FormatHelp(d.mode)))
		}
		if err := d.adapter.Retry(arg); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatRetryQueued(arg))
	case "skip":
		if arg == "" {
			return d.notify.Send(FormatMissingArg(FormatHelp(d.mode)))
		}
		if err := d.adapter.Skip(arg); err != nil {
			return d.notify.Send(FormatAskError(err))
		}
		return d.notify.Send(FormatSkipQueued(arg))
	default:
		return d.notify.Send(FormatUnknownCommand(action, FormatHelp(d.mode)))
	}
}
