package slack

import (
	"github.com/SkalaSkalolaz/llama-runner/internal/orchestrator"
	"github.com/SkalaSkalolaz/llama-runner/internal/planner"
)

// EventsHandler bridges orchestrator.Hooks to Slack. It is installed as the
// run's Hooks (Options.Hooks); every callback updates the shared StatusInfo
// (so /llama status stays current) and posts a formatted notification through
// the Notifier.
//
// All callbacks fire sequentially from the orchestrator's scheduling
// goroutine, so EventsHandler needs no internal locking of its own; the
// StatusInfo it writes is separately mutex-guarded because the Adapter reads
// it from a different goroutine.
type EventsHandler struct {
	notify  Notifier
	status  *StatusInfo
	indexes map[string]int // step ID → 1-based position, filled by OnStepStarted
	total   int
}

// NewEventsHandler builds the Hooks bridge. notify posts the messages; status
// (may be nil) tracks progress for /llama status.
func NewEventsHandler(notify Notifier, status *StatusInfo) *EventsHandler {
	return &EventsHandler{notify: notify, status: status, indexes: map[string]int{}}
}

// compile-time check that EventsHandler satisfies the orchestrator hook set.
var _ orchestrator.Hooks = (*EventsHandler)(nil)

// OnRunStarted records the task and plan size and announces the run.
func (h *EventsHandler) OnRunStarted(task string, plan planner.Plan) {
	h.total = len(plan.Steps)
	if h.status != nil {
		h.status.SetTask(task, h.total)
	}
	if h.notify != nil {
		_ = h.notify.Send(FormatRunStarted(task, h.total))
	}
}

// OnStepStarted remembers the step's position and announces it.
func (h *EventsHandler) OnStepStarted(step planner.Step, alias string, index, total int) {
	h.indexes[step.ID] = index
	h.total = total
	if h.status != nil {
		h.status.SetCurrent(step.ID, alias)
	}
	if h.notify != nil {
		_ = h.notify.Send(FormatStepStarted(index, total, step.Goal, alias))
	}
}

// OnStepFinished records progress and announces the outcome. A failed step is
// posted with Retry/Skip/Abort buttons so the operator can act without typing
// a command.
func (h *EventsHandler) OnStepFinished(result orchestrator.StepResult) {
	if h.status != nil {
		h.status.AddDone()
	}
	if h.notify == nil {
		return
	}
	idx := h.indexes[result.Step.ID]
	text := FormatStepFinished(idx, h.total, result)
	if !result.OK {
		_ = h.notify.SendWithButtons(text, failButtons(result.Step.ID))
		return
	}
	_ = h.notify.Send(text)
}

// OnRunCompleted freezes the status and announces the final tally.
func (h *EventsHandler) OnRunCompleted(result orchestrator.Result) {
	if h.status != nil {
		h.status.SetFinished()
	}
	if h.notify == nil {
		return
	}
	done := 0
	for _, r := range result.Steps {
		if r.OK {
			done++
		}
	}
	_ = h.notify.Send(FormatRunCompleted(done, len(result.Steps), result.Duration))
}
