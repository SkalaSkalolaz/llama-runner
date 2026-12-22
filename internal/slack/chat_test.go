package slack

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mockSwapper is a test double for ChatSwapper.
type mockSwapper struct {
	aliases []string
	current string
	// swapErr, when non-nil, is returned by SwapTo.
	swapErr error
	// lastSwap records the alias passed to SwapTo.
	lastSwap string
	// swapCalls counts SwapTo invocations.
	swapCalls int
}

func (m *mockSwapper) SwapTo(_ context.Context, alias string) (string, error) {
	m.lastSwap = alias
	m.swapCalls++
	if m.swapErr != nil {
		return "", m.swapErr
	}
	m.current = alias
	return "http://127.0.0.1:9999", nil
}

func (m *mockSwapper) CurrentAlias() string { return m.current }

func (m *mockSwapper) CatalogAliases() []string { return m.aliases }

func TestChatAdapterAsk(t *testing.T) {
	var gotAuth, gotModel string
	var gotMessages []anthropicMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		var req anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		gotModel = req.Model
		gotMessages = req.Messages
		if req.Stream {
			t.Error("Ask must not stream")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"Hello "},{"type":"text","text":"world"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	reply, err := a.Ask(context.Background(), "hi")
	if err != nil {
		t.Fatalf("Ask returned %v", err)
	}
	if reply != "Hello world" {
		t.Errorf("reply = %q, want %q", reply, "Hello world")
	}
	if gotModel != chatModelName {
		t.Errorf("model = %q, want %q", gotModel, chatModelName)
	}
	if len(gotMessages) != 1 || gotMessages[0].Role != "user" || gotMessages[0].Content != "hi" {
		t.Errorf("messages = %+v", gotMessages)
	}
	if gotAuth != "" {
		t.Errorf("no token must mean no Authorization header, got %q", gotAuth)
	}
}

func TestChatAdapterTool_ToolResultContentOnWire(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte(`var version = "1.14.2"`), 0o644)
	t.Chdir(dir) // Tool берёт workDir из os.Getwd()

	var bodies [][]byte
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, b)
		n++
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			w.Write([]byte(`{"stop_reason":"tool_use","content":[{"type":"tool_use","id":"tu1","name":"read_file","input":{"path":"main.go"}}]}`))
			return
		}
		w.Write([]byte(`{"stop_reason":"end_turn","content":[{"type":"text","text":"1.14.2"}]}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", nil)
	if _, err := a.Tool(context.Background(), "версия?", nil); err != nil {
		t.Fatal(err)
	}
	var req struct {
		Messages []struct {
			Content []map[string]any `json:"content"`
		} `json:"messages"`
	}
	json.Unmarshal(bodies[1], &req)
	if got := req.Messages[2].Content[0]["content"]; got != `var version = "1.14.2"` {
		t.Errorf("tool_result.content = %v, want the file body", got)
	}
}

func TestChatAdapterAskAuthHeader(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "secret-token", &mockSwapper{})
	if _, err := a.Ask(context.Background(), "hi"); err != nil {
		t.Fatalf("Ask returned %v", err)
	}
	if gotAuth != "Bearer secret-token" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer secret-token")
	}
}

func TestChatAdapterAskHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid or missing API token"}}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	_, err := a.Ask(context.Background(), "hi")
	if err == nil {
		t.Fatal("Ask must fail on a non-200 response")
	}
	if !strings.Contains(err.Error(), "invalid or missing API token") {
		t.Errorf("error must carry the Anthropic message, got %v", err)
	}
}

func TestChatAdapterAskAnthropicError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 200 OK but an error body.
		_, _ = w.Write([]byte(`{"error":{"type":"api_error","message":"overloaded"}}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	_, err := a.Ask(context.Background(), "hi")
	if err == nil || !strings.Contains(err.Error(), "overloaded") {
		t.Errorf("Ask must surface the Anthropic error, got %v", err)
	}
}

func TestChatAdapterAskEmptyReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"content":[]}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	if _, err := a.Ask(context.Background(), "hi"); err == nil {
		t.Error("Ask must fail on an empty reply")
	}
}

func TestChatAdapterAskContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Never respond; the client context cancel must unblock Ask.
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	go func() {
		// Cancel once the request has arrived.
		for {
			select {
			case <-ctx.Done():
			default:
			}
			cancel()
			return
		}
	}()
	if _, err := a.Ask(ctx, "hi"); err == nil {
		t.Error("Ask must fail when the context is cancelled")
	}
}

func TestChatAdapterSwapperMethods(t *testing.T) {
	sw := &mockSwapper{aliases: []string{"a", "b"}, current: "a"}
	a := NewChatAdapter("http://x", "", sw)

	if got := a.Models(); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Errorf("Models = %v", got)
	}
	if a.CurrentModel() != "a" {
		t.Errorf("CurrentModel = %q", a.CurrentModel())
	}
	if err := a.SwitchModel(context.Background(), "b"); err != nil {
		t.Fatalf("SwitchModel returned %v", err)
	}
	if sw.lastSwap != "b" || sw.swapCalls != 1 {
		t.Errorf("SwapTo = %q (calls %d), want b (1)", sw.lastSwap, sw.swapCalls)
	}
	if a.CurrentModel() != "b" {
		t.Errorf("CurrentModel after switch = %q", a.CurrentModel())
	}
}

func TestChatAdapterSwitchModelValidation(t *testing.T) {
	a := NewChatAdapter("http://x", "", &mockSwapper{})
	if err := a.SwitchModel(context.Background(), "  "); err == nil {
		t.Error("SwitchModel with a blank alias must error")
	}
	// Nil swapper → unsupported.
	a2 := NewChatAdapter("http://x", "", nil)
	if err := a2.SwitchModel(context.Background(), "b"); err != ErrUnsupportedMode {
		t.Errorf("SwitchModel with nil swapper = %v, want ErrUnsupportedMode", err)
	}
	if a2.Models() != nil {
		t.Error("Models with nil swapper must be nil")
	}
	if a2.CurrentModel() != "" {
		t.Error("CurrentModel with nil swapper must be empty")
	}
}

func TestChatAdapterSwapError(t *testing.T) {
	sw := &mockSwapper{swapErr: errors.New("swap failed")}
	a := NewChatAdapter("http://x", "", sw)
	if err := a.SwitchModel(context.Background(), "b"); err == nil {
		t.Error("SwitchModel must propagate the swap error")
	}
}

func TestChatAdapterAutoMethodsUnsupported(t *testing.T) {
	a := NewChatAdapter("http://x", "", &mockSwapper{})
	if _, err := a.Status(); err != ErrUnsupportedMode {
		t.Errorf("Status in chat mode = %v", err)
	}
	if err := a.Pause(); err != ErrUnsupportedMode {
		t.Errorf("Pause in chat mode = %v", err)
	}
	if err := a.Resume(); err != ErrUnsupportedMode {
		t.Errorf("Resume in chat mode = %v", err)
	}
	if err := a.Abort(); err != ErrUnsupportedMode {
		t.Errorf("Abort in chat mode = %v", err)
	}
	if err := a.Retry("1"); err != ErrUnsupportedMode {
		t.Errorf("Retry in chat mode = %v", err)
	}
	if err := a.Skip("1"); err != ErrUnsupportedMode {
		t.Errorf("Skip in chat mode = %v", err)
	}
}

func TestChatAdapterTrimsBaseURL(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	// A trailing slash must not produce a double slash in the path.
	a := NewChatAdapter(srv.URL+"/", "", &mockSwapper{})
	if _, err := a.Ask(context.Background(), "hi"); err != nil {
		t.Fatalf("Ask returned %v", err)
	}
	if path != "/v1/messages" {
		t.Errorf("path = %q, want /v1/messages", path)
	}
}

func TestChatAdapterChatThreadHistory(t *testing.T) {
	var gotMessages []anthropicMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req anthropicRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode: %v", err)
		}
		gotMessages = req.Messages
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"reply"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	ctx := context.Background()

	// First turn in thread "111.222": no history yet.
	if _, err := a.Chat(ctx, "111.222", "first"); err != nil {
		t.Fatalf("Chat 1: %v", err)
	}
	if len(gotMessages) != 1 || gotMessages[0].Content != "first" {
		t.Errorf("turn 1 messages = %+v, want just the prompt", gotMessages)
	}

	// Second turn in the same thread: history must carry the first exchange.
	if _, err := a.Chat(ctx, "111.222", "second"); err != nil {
		t.Fatalf("Chat 2: %v", err)
	}
	if len(gotMessages) != 3 {
		t.Fatalf("turn 2 messages = %+v, want 3 (user, assistant, user)", gotMessages)
	}
	if gotMessages[0].Role != "user" || gotMessages[0].Content != "first" {
		t.Errorf("history[0] = %+v", gotMessages[0])
	}
	if gotMessages[1].Role != "assistant" || gotMessages[1].Content != "reply" {
		t.Errorf("history[1] = %+v", gotMessages[1])
	}
	if gotMessages[2].Role != "user" || gotMessages[2].Content != "second" {
		t.Errorf("history[2] = %+v", gotMessages[2])
	}

	// A different thread has its own (empty) history.
	if _, err := a.Chat(ctx, "333.444", "other"); err != nil {
		t.Fatalf("Chat other: %v", err)
	}
	if len(gotMessages) != 1 || gotMessages[0].Content != "other" {
		t.Errorf("other thread messages = %+v, want isolated history", gotMessages)
	}
}

func TestChatAdapterChatEmptyThreadIsStateless(t *testing.T) {
	var gotMessages []anthropicMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req anthropicRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotMessages = req.Messages
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"r"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	// Empty threadTS behaves like Ask: stateless, nothing recorded.
	if _, err := a.Chat(context.Background(), "", "q"); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if len(gotMessages) != 1 {
		t.Errorf("messages = %+v, want a single prompt", gotMessages)
	}
	// A second empty-thread turn must not accumulate history.
	if _, err := a.Chat(context.Background(), "", "q2"); err != nil {
		t.Fatalf("Chat 2: %v", err)
	}
	if len(gotMessages) != 1 || gotMessages[0].Content != "q2" {
		t.Errorf("messages = %+v, want stateless (only q2)", gotMessages)
	}
}

func TestChatAdapterChatHistoryFIFO(t *testing.T) {
	var lastCount int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req anthropicRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		lastCount = len(req.Messages)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"r"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	ctx := context.Background()
	// chatMaxHistory is 20; push well past it and confirm the request never
	// exceeds the cap (FIFO eviction keeps the most recent turns).
	for i := 0; i < chatMaxHistory+5; i++ {
		if _, err := a.Chat(ctx, "t", "q"); err != nil {
			t.Fatalf("Chat %d: %v", i, err)
		}
	}
	if lastCount > chatMaxHistory {
		t.Errorf("last request carried %d messages, want <= %d (FIFO cap)", lastCount, chatMaxHistory)
	}
	if lastCount < 2 {
		t.Errorf("last request carried %d messages, want at least a pair", lastCount)
	}
}

func TestChatAdapterClear(t *testing.T) {
	var gotMessages []anthropicMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req anthropicRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotMessages = req.Messages
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"r"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	ctx := context.Background()
	if _, err := a.Chat(ctx, "t1", "q1"); err != nil {
		t.Fatalf("Chat: %v", err)
	}

	// ClearThread drops one thread.
	a.ClearThread("t1")
	if _, err := a.Chat(ctx, "t1", "q1b"); err != nil {
		t.Fatalf("Chat after clear: %v", err)
	}
	if len(gotMessages) != 1 {
		t.Errorf("after ClearThread messages = %+v, want history dropped", gotMessages)
	}

	// Rebuild history, then ClearAll drops everything.
	if _, err := a.Chat(ctx, "t1", "x"); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	if _, err := a.Chat(ctx, "t1", "y"); err != nil {
		t.Fatalf("Chat: %v", err)
	}
	a.ClearAll()
	if _, err := a.Chat(ctx, "t1", "z"); err != nil {
		t.Fatalf("Chat after ClearAll: %v", err)
	}
	if len(gotMessages) != 1 {
		t.Errorf("after ClearAll messages = %+v, want history dropped", gotMessages)
	}
}

func TestChatAdapterBindThreadSeesUserHistory(t *testing.T) {
	var gotMessages []anthropicMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req anthropicRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotMessages = req.Messages
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"r"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	ctx := context.Background()

	// The user's conversation accumulates history under "user:U1".
	if _, err := a.Chat(ctx, "user:U1", "q1"); err != nil {
		t.Fatalf("Chat user: %v", err)
	}

	// A thread bound to the conversation sees the user's history.
	a.BindThread("111.222", "user:U1")
	if _, err := a.Chat(ctx, "111.222", "q2"); err != nil {
		t.Fatalf("Chat thread: %v", err)
	}
	if len(gotMessages) != 3 {
		t.Fatalf("thread messages = %+v, want 3 (user history + new turn)", gotMessages)
	}
	if gotMessages[0].Content != "q1" || gotMessages[2].Content != "q2" {
		t.Errorf("thread messages = %+v, want the user conversation continued", gotMessages)
	}

	// The thread's turn is recorded under the resolved key: a second thread
	// turn sees the first thread's exchange too.
	if _, err := a.Chat(ctx, "111.222", "q3"); err != nil {
		t.Fatalf("Chat thread 2: %v", err)
	}
	if len(gotMessages) != 5 {
		t.Errorf("second thread turn messages = %+v, want 5", gotMessages)
	}
}

func TestChatAdapterClearThreadAliasedKeepsConversation(t *testing.T) {
	var gotMessages []anthropicMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req anthropicRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		gotMessages = req.Messages
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"r"}],"role":"assistant"}`))
	}))
	defer srv.Close()

	a := NewChatAdapter(srv.URL, "", &mockSwapper{})
	ctx := context.Background()
	if _, err := a.Chat(ctx, "user:U1", "q1"); err != nil {
		t.Fatalf("Chat user: %v", err)
	}
	a.BindThread("111.222", "user:U1")

	// ClearThread on an aliased thread drops only the alias: the
	// conversation's history lives on.
	a.ClearThread("111.222")
	if _, err := a.Chat(ctx, "111.222", "q2"); err != nil {
		t.Fatalf("Chat after clear: %v", err)
	}
	if len(gotMessages) != 1 || gotMessages[0].Content != "q2" {
		t.Errorf("after ClearThread on alias messages = %+v, want the alias dropped (stateless thread)", gotMessages)
	}
	// The user conversation still carries its history.
	if _, err := a.Chat(ctx, "user:U1", "q3"); err != nil {
		t.Fatalf("Chat user after clear: %v", err)
	}
	if len(gotMessages) != 3 {
		t.Errorf("user conversation messages = %+v, want history kept", gotMessages)
	}

	// ClearAll drops both maps: the conversation and the aliases.
	a.BindThread("222.333", "user:U1")
	a.ClearAll()
	if _, err := a.Chat(ctx, "user:U1", "q4"); err != nil {
		t.Fatalf("Chat after ClearAll: %v", err)
	}
	if len(gotMessages) != 1 || gotMessages[0].Content != "q4" {
		t.Errorf("after ClearAll messages = %+v, want history dropped", gotMessages)
	}
	if _, err := a.Chat(ctx, "222.333", "q5"); err != nil {
		t.Fatalf("Chat alias after ClearAll: %v", err)
	}
	if len(gotMessages) != 1 || gotMessages[0].Content != "q5" {
		t.Errorf("after ClearAll alias messages = %+v, want alias dropped", gotMessages)
	}
}

func TestChatAdapterClearContextInterface(t *testing.T) {
	a := NewChatAdapter("http://x", "", &mockSwapper{})
	var cc ContextClearer = a // compile-time interface satisfaction
	cc.ClearContext()
}
