package slack

import (
	"context"
	"sync"
)

// mockAdapter is a test double for Adapter. It records every call and returns
// configurable values, so the Dispatcher and AutoAdapter tests can assert both
// the routing decisions and the side effects.
type mockAdapter struct {
	mu sync.Mutex

	// Configurable return values.
	statusVal Status
	statusErr error
	askVal    string
	askErr    error
	models    []string
	current   string
	// callErr, when non-nil, is returned by the control methods (Pause,
	// Resume, Abort, Retry, Skip, SwitchModel) to exercise error paths.
	callErr error

	// Call log.
	calls []string
}

func (m *mockAdapter) record(s string) {
	m.mu.Lock()
	m.calls = append(m.calls, s)
	m.mu.Unlock()
}

func (m *mockAdapter) callList() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.calls...)
}

func (m *mockAdapter) Status() (Status, error) {
	m.record("status")
	return m.statusVal, m.statusErr
}

func (m *mockAdapter) Pause() error {
	m.record("pause")
	return m.callErr
}

func (m *mockAdapter) Resume() error {
	m.record("resume")
	return m.callErr
}

func (m *mockAdapter) Abort() error {
	m.record("abort")
	return m.callErr
}

func (m *mockAdapter) Retry(stepID string) error {
	m.record("retry:" + stepID)
	return m.callErr
}

func (m *mockAdapter) Skip(stepID string) error {
	m.record("skip:" + stepID)
	return m.callErr
}

func (m *mockAdapter) Ask(_ context.Context, prompt string) (string, error) {
	m.record("ask:" + prompt)
	return m.askVal, m.askErr
}

func (m *mockAdapter) Models() []string {
	m.record("models")
	return m.models
}

func (m *mockAdapter) CurrentModel() string {
	m.record("current")
	return m.current
}

func (m *mockAdapter) SwitchModel(_ context.Context, alias string) error {
	m.record("switch:" + alias)
	return m.callErr
}

// mockNotifier is a test double for Notifier. It records the text of every
// message and, for SendWithButtons, the button values.
type mockNotifier struct {
	mu       sync.Mutex
	messages []string
	buttons  [][]string
	err      error
}

func (m *mockNotifier) Send(text string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, text)
	return m.err
}

func (m *mockNotifier) SendWithButtons(text string, buttons []Button) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, text)
	vals := make([]string, 0, len(buttons))
	for _, b := range buttons {
		vals = append(vals, b.Value)
	}
	m.buttons = append(m.buttons, vals)
	return m.err
}

// last returns the most recent message text, or "" when nothing was posted.
func (m *mockNotifier) last() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.messages) == 0 {
		return ""
	}
	return m.messages[len(m.messages)-1]
}

func (m *mockNotifier) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.messages)
}

// lastButtons returns the button values of the most recent SendWithButtons.
func (m *mockNotifier) lastButtons() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.buttons) == 0 {
		return nil
	}
	return m.buttons[len(m.buttons)-1]
}
