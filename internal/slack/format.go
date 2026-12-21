package slack

import (
	"regexp"
	"strings"
	"time"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
)

// maxMessageLen is the soft cap on a single Slack message body. Slack's hard
// text limit is far higher, but very long posts are unreadable in a channel
// and the design caps step output at ~2000 characters with a pointer to the
// log file. Callers may pass a smaller cap.
const maxMessageLen = 2000

// secretRe matches strings that look like credentials so they never reach a
// Slack message: Slack bot/user/app tokens (xoxb-, xoxp-, xoxa-, xoxr-,
// xoxs-, xapp-) and OpenAI-style keys (sk-). The body is the token's
// alphanumeric/dash/underscore/dot tail.
var secretRe = regexp.MustCompile(`\b(xox[baprs]-|xapp-|sk-)[A-Za-z0-9._-]+`)

// MaskSecrets replaces anything that looks like a token with "[masked]". It
// is applied to every user- or model-generated string before it is posted, so
// a step that echoes its environment (or a model that quotes a key) cannot
// leak a secret into the channel.
func MaskSecrets(s string) string {
	return secretRe.ReplaceAllString(s, "[masked]")
}

// Truncate shortens s to at most n runes, appending an ellipsis when it cuts.
// It is rune-safe (never splits a multi-byte character).
func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n <= 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}

// clip masks then truncates a string to the message cap. It is the standard
// treatment for step output and model replies at the formatter level; the
// Bot's Send/SendWithButtons apply it again at the transport level, so a
// message is masked and capped no matter which path produced it.
func clip(s string) string {
	return Truncate(MaskSecrets(s), maxMessageLen)
}

// Button is a single action button attached to a message. Value is the
// action payload the bot parses on click (e.g. "retry:1").
type Button struct {
	Label string
	Value string
	// Style is "danger" for destructive actions, "" otherwise.
	Style string
}

// FormatRunStarted renders the "run started" notification.
func FormatRunStarted(task string, steps int) string {
	return i18n.TF(i18n.MsgSlackRunStarted, clip(task), steps)
}

// FormatStepStarted renders the "step started" notification.
func FormatStepStarted(index, total int, goal, alias string) string {
	return i18n.TF(i18n.MsgSlackStepStarted, index, total, clip(goal), clip(alias))
}

// FormatStepOK renders the "step completed" notification.
func FormatStepOK(index, total int, id, alias string, dur time.Duration) string {
	return i18n.TF(i18n.MsgSlackStepOK, index, total, clip(id), clip(alias), dur.Round(time.Millisecond))
}

// FormatStepFailed renders the "step failed" notification. The caller
// attaches Retry/Skip/Abort buttons to it.
func FormatStepFailed(index, total int, id, alias string, err error) string {
	errText := ""
	if err != nil {
		errText = err.Error()
	}
	return i18n.TF(i18n.MsgSlackStepFailed, index, total, clip(id), clip(alias), clip(errText))
}

// FormatRunCompleted renders the "run completed" notification.
func FormatRunCompleted(done, total int, dur time.Duration) string {
	return i18n.TF(i18n.MsgSlackRunCompleted, done, total, dur.Round(time.Millisecond))
}

// FormatStatus renders the /llama status reply. When no run has been recorded
// it returns the "no active runs" message.
func FormatStatus(st Status) string {
	if st.Task == "" && !st.Running && st.StepTotal == 0 {
		return i18n.T(i18n.MsgSlackStatusNone)
	}
	state := "▶️"
	switch {
	case st.Paused:
		state = "⏸️"
	case !st.Running:
		state = "✅"
	}
	return i18n.TF(i18n.MsgSlackStatus, state, clip(st.Task), st.StepDone, st.StepTotal,
		clip(st.CurrentStep), clip(st.CurrentAlia), st.Duration.Round(time.Millisecond))
}

// FormatStepFinished picks the OK or failed notification for a finished step.
// index/total come from the run's step numbering, which StepResult does not
// carry, so the caller supplies them.
func FormatStepFinished(index, total int, r orchestrator.StepResult) string {
	if r.OK {
		return FormatStepOK(index, total, r.Step.ID, r.Alias, r.Duration)
	}
	return FormatStepFailed(index, total, r.Step.ID, r.Alias, r.Err)
}

// FormatModels renders the /llama model list reply.
func FormatModels(models []string, active string) string {
	return i18n.TF(i18n.MsgSlackModelsList, strings.Join(models, ", "), clip(active))
}

// FormatAskError renders a model-request failure.
func FormatAskError(err error) string {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return i18n.TF(i18n.MsgSlackAskError, clip(msg))
}

// FormatUnknownCommand renders the unknown-command reply with the help text.
func FormatUnknownCommand(name string, help string) string {
	return i18n.TF(i18n.MsgSlackUnknownCommand, clip(name), help)
}

// FormatMissingArg renders the missing-argument reply with the help text.
func FormatMissingArg(help string) string {
	return i18n.TF(i18n.MsgSlackMissingArg, help)
}

// FormatWelcome renders the bot's greeting for its mode.
func FormatWelcome(mode Mode, task string, steps int, model string) string {
	if mode == ModeChat {
		return i18n.TF(i18n.MsgSlackWelcomeChat, clip(model))
	}
	return i18n.TF(i18n.MsgSlackWelcomeAuto, clip(task), steps)
}

// FormatHelp renders the command help for the mode.
func FormatHelp(mode Mode) string {
	if mode == ModeChat {
		return i18n.T(i18n.MsgSlackHelpChat)
	}
	return i18n.T(i18n.MsgSlackHelpAuto)
}

// FormatConnectFailed renders the connection-failure WARNING.
func FormatConnectFailed(err error) string {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return i18n.TF(i18n.MsgSlackConnectFailed, msg)
}

// FormatReconnecting renders the reconnect notice.
func FormatReconnecting(delay time.Duration, attempt int) string {
	return i18n.TF(i18n.MsgSlackReconnecting, delay.Round(time.Millisecond), attempt)
}

// FormatConnected renders the connected notice.
func FormatConnected(channel string) string {
	return i18n.TF(i18n.MsgSlackConnected, clip(channel))
}

// failButtons returns the Retry/Skip/Abort buttons attached to a failed step.
// The values are parsed by the bot's interactive handler.
func failButtons(stepID string) []Button {
	return []Button{
		{Label: "🔄 Retry", Value: "retry:" + stepID},
		{Label: "⏭️ Skip", Value: "skip:" + stepID},
		{Label: "🛑 Abort", Value: "abort", Style: "danger"},
	}
}

// FormatSwitched renders the model-switch confirmation.
func FormatSwitched(alias string) string {
	return i18n.TF(i18n.MsgSlackModelSwitched, clip(alias))
}

// FormatRetryQueued renders the retry acknowledgement.
func FormatRetryQueued(stepID string) string {
	return i18n.TF(i18n.MsgSlackRetryQueued, clip(stepID))
}

// FormatSkipQueued renders the skip acknowledgement.
func FormatSkipQueued(stepID string) string {
	return i18n.TF(i18n.MsgSlackSkipQueued, clip(stepID))
}

// FormatPaused renders the pause acknowledgement.
func FormatPaused() string { return i18n.T(i18n.MsgSlackPaused) }

// FormatResumed renders the resume acknowledgement.
func FormatResumed() string { return i18n.T(i18n.MsgSlackResumed) }

// FormatAborted renders the abort acknowledgement.
func FormatAborted() string { return i18n.T(i18n.MsgSlackAborted) }

// FormatCleared renders the context-clear acknowledgement.
func FormatCleared() string { return i18n.T(i18n.MsgSlackCleared) }

// FormatUnauthorized renders the permission-denied reply.
func FormatUnauthorized() string { return i18n.T(i18n.MsgSlackUnauthorized) }

// FormatNoTask renders the "no active run" reply for control commands.
func FormatNoTask() string { return i18n.T(i18n.MsgSlackNoTask) }

// FormatThinking renders the "thinking" placeholder shown while a chat answer
// is being generated.
func FormatThinking() string { return i18n.T(i18n.MsgSlackThinking) }
