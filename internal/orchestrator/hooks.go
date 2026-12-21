package orchestrator

import "github.com/SkalaSkalolaz/llama-runner/internal/planner"

// Hooks receives lifecycle events of one run. Every method is called from
// the orchestrator's scheduling goroutine, sequentially, so implementations
// do not need to be concurrency-safe against each other (they may still be
// called while a wave runs — OnStepStarted fires before the wave, the rest
// after each step). A nil Hooks in Options disables notifications entirely:
// the existing call sites keep working unchanged.
//
// The Slack integration (internal/slack) is the first consumer; the journal
// and the terminal output are unaffected.
type Hooks interface {
	// OnRunStarted fires once, before the first wave is scheduled.
	OnRunStarted(task string, plan planner.Plan)
	// OnStepStarted fires for every step of a wave, just before the wave is
	// dispatched. alias is the model the wave runs on.
	OnStepStarted(step planner.Step, alias string, index, total int)
	// OnStepFinished fires after each step of the wave completes, with the
	// same StepResult the journal records.
	OnStepFinished(result StepResult)
	// OnRunCompleted fires after the last wave, before Run returns.
	OnRunCompleted(result Result)
}
