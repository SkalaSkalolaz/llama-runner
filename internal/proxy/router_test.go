package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// routerUpstream is a fake router that captures the model field and the raw
// query string from requests.
type routerUpstream struct {
	srv      *httptest.Server
	captured []string
	queries  []string
}

func TestRouter_SwitchTo_OneUpstreamRequest(t *testing.T) {
	var calls int32
	var mu sync.Mutex
	var bodies []string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(b))
		mu.Unlock()
		if len(b) == 0 { // реальный роутер отклоняет пустое тело
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"type":"message"}`))
	}))
	defer up.Close()

	h := &proxyHandler{
		llamaServerURL: up.URL,
		cfg:            &config.Config{RouterMode: true, Alias: "a", ModelsAutoload: true},
		localClient:    up.Client(),
	}
	h.initRouterState([]string{"a", "b"})
	w := httptest.NewRecorder()
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"switch-to:b","messages":[]}`)))

	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("upstream calls = %d, want exactly 1", n)
	}
	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}
	mu.Lock()
	defer mu.Unlock()
	if strings.Contains(bodies[0], "switch-to:") || !strings.Contains(bodies[0], `"model":"b"`) {
		t.Errorf("upstream body not rewritten: %s", bodies[0])
	}
	if h.getActiveModel() != "b" {
		t.Errorf("active = %q, want b", h.getActiveModel())
	}
}

func TestRouter_FailedSwitchKeepsActive(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"code":500,"message":"failed to load"}}`))
	}))
	defer up.Close()

	h := &proxyHandler{
		llamaServerURL: up.URL,
		cfg:            &config.Config{RouterMode: true, Alias: "a", ModelsAutoload: true},
		localClient:    up.Client(),
	}
	h.initRouterState([]string{"a", "b"})
	w := httptest.NewRecorder()
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"switch-to:b","messages":[]}`)))

	if h.getActiveModel() != "a" {
		t.Errorf("active = %q, want a: a failed load must not break the session", h.getActiveModel())
	}
}

func newRouterUpstream(t *testing.T) *routerUpstream {
	t.Helper()
	ru := &routerUpstream{}
	ru.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		_ = json.Unmarshal(body, &req)
		if m, ok := req["model"].(string); ok {
			ru.captured = append(ru.captured, m)
		}
		ru.queries = append(ru.queries, r.URL.RawQuery)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"type": "message", "model": req["model"]})
	}))
	t.Cleanup(ru.srv.Close)
	return ru
}

func TestRouter_SwitchToRewritesModel(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode: true,
			Alias:      "qwen4-coder",
			Profiles: map[string]*config.Config{
				"qwen4-coder": {},
				"qwen4-deep":  {},
			},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder", "qwen4-deep"})

	w := httptest.NewRecorder()
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"switch-to:qwen4-deep","messages":[]}`)))

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}
	if len(up.captured) == 0 {
		t.Fatal("upstream was not reached")
	}
	if up.captured[0] != "qwen4-deep" {
		t.Errorf("model = %q, want %q", up.captured[0], "qwen4-deep")
	}
	if h.getActiveModel() != "qwen4-deep" {
		t.Errorf("activeModel = %q, want %q", h.getActiveModel(), "qwen4-deep")
	}
}

func TestRouter_NonSwitchRequestUsesActiveModel(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode: true,
			Alias:      "qwen4-coder",
			Profiles: map[string]*config.Config{
				"qwen4-coder": {},
				"qwen4-deep":  {},
			},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder", "qwen4-deep"})
	h.setActiveModel("qwen4-deep")

	w := httptest.NewRecorder()
	// Request with a different model name — should be rewritten to active.
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"qwen4-coder","messages":[]}`)))

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d", w.Code)
	}
	if len(up.captured) == 0 {
		t.Fatal("upstream was not reached")
	}
	if up.captured[0] != "qwen4-deep" {
		t.Errorf("model = %q, want %q (active)", up.captured[0], "qwen4-deep")
	}
}

func TestRouter_UnknownAliasReturns400(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode: true,
			Alias:      "qwen4-coder",
			Profiles:   map[string]*config.Config{"qwen4-coder": {}},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder"})

	w := httptest.NewRecorder()
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"switch-to:nonexistent","messages":[]}`)))

	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", w.Code)
	}
	if h.getActiveModel() != "qwen4-coder" {
		t.Errorf("activeModel changed on error: %q", h.getActiveModel())
	}
}

func TestRouter_InternalSwitchEndpoint(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode: true,
			Alias:      "qwen4-coder",
			Profiles: map[string]*config.Config{
				"qwen4-coder": {},
				"qwen4-deep":  {},
			},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder", "qwen4-deep"})

	w := httptest.NewRecorder()
	h.handleInternalSwitch(w, httptest.NewRequest("POST", "/internal/switch",
		strings.NewReader(`{"alias":"qwen4-deep"}`)))

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["success"] != true {
		t.Errorf("success = %v", resp["success"])
	}
	if resp["active"] != "qwen4-deep" {
		t.Errorf("active = %v", resp["active"])
	}
	if h.getActiveModel() != "qwen4-deep" {
		t.Errorf("activeModel = %q", h.getActiveModel())
	}
}

func TestRouter_InternalSwitchUnknownAlias(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode: true,
			Alias:      "qwen4-coder",
			Profiles:   map[string]*config.Config{"qwen4-coder": {}},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder"})

	w := httptest.NewRecorder()
	h.handleInternalSwitch(w, httptest.NewRequest("POST", "/internal/switch",
		strings.NewReader(`{"alias":"nonexistent"}`)))

	if w.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", w.Code)
	}
}

func TestRouter_InternalSwitchRequiresPost(t *testing.T) {
	h := &proxyHandler{
		cfg: &config.Config{RouterMode: true, Alias: "x"},
	}
	h.initRouterState([]string{"x"})

	w := httptest.NewRecorder()
	h.handleInternalSwitch(w, httptest.NewRequest("GET", "/internal/switch", nil))

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("code = %d, want 405", w.Code)
	}
}

func TestRouter_AutoloadQueryWhenAutoloadDisabled(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode:     true,
			Alias:          "qwen4-coder",
			ModelsAutoload: false, // server started with --no-models-autoload
			Profiles:       map[string]*config.Config{"qwen4-coder": {}, "qwen4-deep": {}},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder", "qwen4-deep"})

	w := httptest.NewRecorder()
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"switch-to:qwen4-deep","messages":[]}`)))

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}
	if len(up.queries) == 0 {
		t.Fatal("upstream was not reached")
	}
	if !strings.Contains(up.queries[0], "autoload=true") {
		t.Errorf("query = %q, want autoload=true", up.queries[0])
	}
}

func TestRouter_NoAutoloadQueryWhenAutoloadEnabled(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode:     true,
			Alias:          "qwen4-coder",
			ModelsAutoload: true, // default: server started with --models-autoload
			Profiles:       map[string]*config.Config{"qwen4-coder": {}, "qwen4-deep": {}},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder", "qwen4-deep"})

	w := httptest.NewRecorder()
	h.handleMessages(w, httptest.NewRequest("POST", "/v1/messages",
		strings.NewReader(`{"model":"switch-to:qwen4-deep","messages":[]}`)))

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}
	if len(up.queries) == 0 {
		t.Fatal("upstream was not reached")
	}
	if strings.Contains(up.queries[0], "autoload") {
		t.Errorf("query = %q, want no autoload param", up.queries[0])
	}
}

func TestRouter_InternalModelEndpoint(t *testing.T) {
	up := newRouterUpstream(t)
	h := &proxyHandler{
		llamaServerURL: up.srv.URL,
		cfg: &config.Config{
			RouterMode: true,
			Alias:      "qwen4-coder",
			Profiles: map[string]*config.Config{
				"qwen4-coder": {},
				"qwen4-deep":  {},
			},
		},
		localClient: up.srv.Client(),
	}
	h.initRouterState([]string{"qwen4-coder", "qwen4-deep"})

	// Before any switch: the launch alias is active.
	w := httptest.NewRecorder()
	h.handleInternalModel(w, httptest.NewRequest("GET", "/internal/model", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}
	var resp map[string]any
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["active"] != "qwen4-coder" {
		t.Errorf("active = %v, want qwen4-coder", resp["active"])
	}

	// After a switch: the new alias is reported.
	w = httptest.NewRecorder()
	h.handleInternalSwitch(w, httptest.NewRequest("POST", "/internal/switch",
		strings.NewReader(`{"alias":"qwen4-deep"}`)))
	w = httptest.NewRecorder()
	h.handleInternalModel(w, httptest.NewRequest("GET", "/internal/model", nil))
	json.NewDecoder(w.Body).Decode(&resp)
	if resp["active"] != "qwen4-deep" {
		t.Errorf("active = %v after switch, want qwen4-deep", resp["active"])
	}
}

func TestRouter_InternalModelRequiresGet(t *testing.T) {
	h := &proxyHandler{
		cfg: &config.Config{RouterMode: true, Alias: "x"},
	}
	h.initRouterState([]string{"x"})

	w := httptest.NewRecorder()
	h.handleInternalModel(w, httptest.NewRequest("POST", "/internal/model", nil))

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("code = %d, want 405", w.Code)
	}
}

func TestRouter_InternalModelBudget(t *testing.T) {
	tests := []struct {
		name       string
		profiles   map[string]*config.Config
		active     string
		wantCtx    float64 // expected "context" field; 0 means absent
		wantPar    float64 // expected "parallel" field; 0 means absent
		wantAbsent bool    // expect neither field in the response
	}{
		{
			name: "router mode with profiles",
			profiles: map[string]*config.Config{
				"qwen4-coder": {CtxSize: "196608", Parallel: "1"},
			},
			active:  "qwen4-coder",
			wantCtx: 196608,
			wantPar: 1,
		},
		{
			name: "parallel=2 splits context per slot",
			profiles: map[string]*config.Config{
				"qwen4-coder": {CtxSize: "196608", Parallel: "2"},
			},
			active:  "qwen4-coder",
			wantCtx: 98304,
			wantPar: 2,
		},
		{
			name:       "unknown profile keeps old shape",
			profiles:   map[string]*config.Config{},
			active:     "qwen4-coder",
			wantAbsent: true,
		},
		{
			name: "garbage ctx keeps old shape",
			profiles: map[string]*config.Config{
				"qwen4-coder": {CtxSize: "auto"},
			},
			active:     "qwen4-coder",
			wantAbsent: true,
		},
		{
			name: "empty parallel means one slot",
			profiles: map[string]*config.Config{
				"qwen4-coder": {CtxSize: "65536"},
			},
			active:  "qwen4-coder",
			wantCtx: 65536,
			wantPar: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &proxyHandler{
				cfg: &config.Config{
					RouterMode: true,
					Alias:      tt.active,
					Profiles:   tt.profiles,
				},
			}
			h.initRouterState([]string{tt.active})

			w := httptest.NewRecorder()
			h.handleInternalModel(w, httptest.NewRequest("GET", "/internal/model", nil))
			if w.Code != http.StatusOK {
				t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
			}
			var resp map[string]any
			json.NewDecoder(w.Body).Decode(&resp)
			if resp["active"] != tt.active {
				t.Errorf("active = %v, want %s", resp["active"], tt.active)
			}
			if tt.wantAbsent {
				if _, ok := resp["context"]; ok {
					t.Errorf("context = %v, want absent", resp["context"])
				}
				if _, ok := resp["parallel"]; ok {
					t.Errorf("parallel = %v, want absent", resp["parallel"])
				}
				return
			}
			if got, ok := resp["context"].(float64); !ok || got != tt.wantCtx {
				t.Errorf("context = %v, want %v", resp["context"], tt.wantCtx)
			}
			if got, ok := resp["parallel"].(float64); !ok || got != tt.wantPar {
				t.Errorf("parallel = %v, want %v", resp["parallel"], tt.wantPar)
			}
		})
	}
}
