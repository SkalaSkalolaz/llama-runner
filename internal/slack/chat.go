package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// chatModelName is the model name ChatAdapter sends to the proxy. In router
// mode the proxy routes this to the running llama-server (it is the proxy's
// canonical local model name), so a chat question never triggers a swap and
// never duplicates the proxy's routing.
const chatModelName = "llama-server"

// chatMaxTokens bounds a single chat answer. Slack messages are capped at
// maxMessageLen anyway; this only protects the model from an unbounded reply.
const chatMaxTokens = 4096

// chatHTTPTimeout bounds one Ask request. A chat turn is a single model call;
// anything longer is treated as a failure rather than hanging the bot.
const chatHTTPTimeout = 5 * time.Minute

// chatMaxHistory is the per-thread conversation history limit (FIFO). The
// design doc §5.2/§10.3 chose an in-memory FIFO of N messages; 20 turns is
// generous for a chat session without unbounded growth.
const chatMaxHistory = 20

// ChatSwapper is the narrow slice of proxy.Swapper that ChatAdapter needs. It
// is defined here so the slack package does not depend on the proxy package;
// proxy.Swapper satisfies it.
type ChatSwapper interface {
	// SwapTo switches the active model to alias and returns the new base URL.
	SwapTo(ctx context.Context, alias string) (baseURL string, err error)
	// CurrentAlias is the alias of the active model ("" if none).
	CurrentAlias() string
	// CatalogAliases lists every alias the swapper can launch.
	CatalogAliases() []string
}

// ChatAdapter serves CHAT mode: it answers questions against the local model
// through the already-running proxy and switches models through the swapper.
// The orchestration methods are not applicable and return ErrUnsupportedMode.
//
// Thread context: Ask is stateless (a one-shot question, per design doc
// §5.2). Chat carries a per-thread conversation history (FIFO, chatMaxHistory
// turns) keyed by the Slack thread timestamp, so a /llama chat turn in a
// thread sees the preceding turns of that thread. ClearThread drops one
// thread's history; ClearAll drops every thread (the /llama clear command).
type ChatAdapter struct {
	baseURL    string
	proxyToken string // sent as Authorization: Bearer when non-empty
	swapper    ChatSwapper
	client     *http.Client

	histMu      sync.Mutex
	history     map[string][]anthropicMessage // threadTS (or resolved convKey) → FIFO of turns
	threadAlias map[string]string             // threadTS → convKey (the conversation a thread belongs to)
}

// NewChatAdapter builds a CHAT-mode adapter. baseURL is the proxy's base URL
// (e.g. "http://127.0.0.1:8082"); proxyToken is cfg.ProxyToken (may be empty,
// in which case the proxy is unauthenticated). swapper drives model listing
// and switching.
func NewChatAdapter(baseURL, proxyToken string, swapper ChatSwapper) *ChatAdapter {
	return &ChatAdapter{
		baseURL:     strings.TrimRight(baseURL, "/"),
		proxyToken:  proxyToken,
		swapper:     swapper,
		client:      &http.Client{Timeout: chatHTTPTimeout},
		history:     map[string][]anthropicMessage{},
		threadAlias: map[string]string{},
	}
}

// anthropicMessage is one message in an Anthropic messages request.
type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// anthropicRequest is the body POSTed to the proxy's /v1/messages endpoint.
type anthropicRequest struct {
	Model    string             `json:"model"`
	MaxToken int                `json:"max_tokens"`
	Messages []anthropicMessage `json:"messages"`
	Stream   bool               `json:"stream"`
}

// anthropicContentBlock is one content block of an Anthropic response.
type anthropicContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// anthropicResponse is the (non-streaming) response from /v1/messages.
type anthropicResponse struct {
	Content []anthropicContentBlock `json:"content"`
	Error   *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// Ask sends a one-shot prompt to the model through the proxy and returns the
// reply text. It always runs without conversation context (a single user
// message); thread history is the bot's concern, not the adapter's.
func (a *ChatAdapter) Ask(ctx context.Context, prompt string) (string, error) {
	return a.sendMessages(ctx, []anthropicMessage{{Role: "user", Content: prompt}})
}

// Chat sends a prompt within a thread's conversation context and returns the
// reply. The thread's history (FIFO, chatMaxHistory turns) is prepended to
// the prompt so the model sees the preceding turns, and the new exchange is
// appended to the history. threadTS "" means no thread: the turn runs without
// context and is not recorded (same as Ask).
//
// Thread aliasing: a thread may be bound to a conversation key (BindThread),
// e.g. a slash-command answer's thread belongs to the user's "user:<id>"
// conversation. When threadTS is aliased, the history is read and written
// under the resolved key, so the thread continues the user's conversation.
func (a *ChatAdapter) Chat(ctx context.Context, threadTS, prompt string) (string, error) {
	if strings.TrimSpace(threadTS) == "" {
		return a.Ask(ctx, prompt)
	}
	a.histMu.Lock()
	key := threadTS
	if convKey, ok := a.threadAlias[threadTS]; ok {
		key = convKey
	}
	hist := append([]anthropicMessage(nil), a.history[key]...)
	a.histMu.Unlock()

	messages := append(hist, anthropicMessage{Role: "user", Content: prompt})
	reply, err := a.sendMessages(ctx, messages)
	if err != nil {
		return "", err
	}

	a.histMu.Lock()
	hist = append(hist,
		anthropicMessage{Role: "user", Content: prompt},
		anthropicMessage{Role: "assistant", Content: reply},
	)
	// FIFO: keep the stored history small enough that the next request
	// (history + the new prompt) never exceeds chatMaxHistory messages. The
	// cap leaves room for the prompt that will be appended on the next turn.
	if len(hist) > chatMaxHistory-1 {
		hist = hist[len(hist)-(chatMaxHistory-1):]
	}
	a.history[key] = hist
	a.histMu.Unlock()
	return reply, nil
}

// BindThread records that threadTS belongs to the conversation convKey:
// subsequent Chat calls on that thread read and write the convKey's history
// (ThreadBinder, implemented for the dispatcher's thread seeding).
func (a *ChatAdapter) BindThread(threadTS, convKey string) {
	if strings.TrimSpace(threadTS) == "" || strings.TrimSpace(convKey) == "" {
		return
	}
	a.histMu.Lock()
	a.threadAlias[threadTS] = convKey
	a.histMu.Unlock()
}

// ClearThread drops the conversation history of one thread. When the thread
// is aliased to a conversation key, only the alias is dropped — the
// conversation's history lives on under its own key (the user's dialogue
// continues).
func (a *ChatAdapter) ClearThread(threadTS string) {
	a.histMu.Lock()
	_, aliased := a.threadAlias[threadTS]
	delete(a.threadAlias, threadTS)
	if !aliased {
		// The thread carries its own history; the aliased case keeps the
		// conversation's history alive under its key.
		delete(a.history, threadTS)
	}
	a.histMu.Unlock()
}

// ClearAll drops every thread's conversation history and every thread alias
// (/llama clear).
func (a *ChatAdapter) ClearAll() {
	a.histMu.Lock()
	a.history = map[string][]anthropicMessage{}
	a.threadAlias = map[string]string{}
	a.histMu.Unlock()
}

// ClearContext implements ContextClearer: /llama clear drops every thread's
// conversation history.
func (a *ChatAdapter) ClearContext() { a.ClearAll() }

// compile-time check that ChatAdapter satisfies the optional clear interface.
var _ ContextClearer = (*ChatAdapter)(nil)

// compile-time check that ChatAdapter satisfies the optional contextual
// interface (Chat(ctx, key, prompt) — the dispatcher's ask|chat path).
var _ ContextualChatter = (*ChatAdapter)(nil)

// compile-time check that ChatAdapter satisfies the optional thread-binding
// interface (BindThread — the dispatcher's thread seeding).
var _ ThreadBinder = (*ChatAdapter)(nil)

// sendMessages POSTs the message list to the proxy's /v1/messages endpoint
// and returns the concatenated text of the response.
func (a *ChatAdapter) sendMessages(ctx context.Context, messages []anthropicMessage) (string, error) {
	body, err := json.Marshal(anthropicRequest{
		Model:    chatModelName,
		MaxToken: chatMaxTokens,
		Messages: messages,
		Stream:   false,
	})
	if err != nil {
		return "", fmt.Errorf("encode chat request: %w", err)
	}

	url := a.baseURL + "/v1/messages"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if a.proxyToken != "" {
		req.Header.Set("Authorization", "Bearer "+a.proxyToken)
	}

	resp, err := a.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("chat request failed: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read chat response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("chat request failed: %s: %s", resp.Status, extractAnthropicError(raw))
	}

	var parsed anthropicResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", fmt.Errorf("decode chat response: %w", err)
	}
	if parsed.Error != nil {
		return "", fmt.Errorf("model error: %s", parsed.Error.Message)
	}

	var b strings.Builder
	for _, block := range parsed.Content {
		if block.Type == "text" {
			b.WriteString(block.Text)
		}
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return "", errors.New("model returned an empty reply")
	}
	return text, nil
}

// extractAnthropicError pulls the message out of an Anthropic-shaped error
// body, falling back to a trimmed copy of the raw body.
func extractAnthropicError(raw []byte) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &e); err == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	s := strings.TrimSpace(string(raw))
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// Models lists the catalog aliases the swapper can launch.
func (a *ChatAdapter) Models() []string {
	if a.swapper == nil {
		return nil
	}
	return a.swapper.CatalogAliases()
}

// CurrentModel names the active alias.
func (a *ChatAdapter) CurrentModel() string {
	if a.swapper == nil {
		return ""
	}
	return a.swapper.CurrentAlias()
}

// SwitchModel switches the active model through the swapper.
func (a *ChatAdapter) SwitchModel(ctx context.Context, alias string) error {
	if a.swapper == nil {
		return ErrUnsupportedMode
	}
	if strings.TrimSpace(alias) == "" {
		return errors.New("model alias required")
	}
	_, err := a.swapper.SwapTo(ctx, alias)
	return err
}

// --- AUTO-mode methods: not applicable in chat mode ---

// Status is not available in chat mode.
func (a *ChatAdapter) Status() (Status, error) { return Status{}, ErrUnsupportedMode }

// Pause is not available in chat mode.
func (a *ChatAdapter) Pause() error { return ErrUnsupportedMode }

// Resume is not available in chat mode.
func (a *ChatAdapter) Resume() error { return ErrUnsupportedMode }

// Abort is not available in chat mode.
func (a *ChatAdapter) Abort() error { return ErrUnsupportedMode }

// Retry is not available in chat mode.
func (a *ChatAdapter) Retry(string) error { return ErrUnsupportedMode }

// Skip is not available in chat mode.
func (a *ChatAdapter) Skip(string) error { return ErrUnsupportedMode }
