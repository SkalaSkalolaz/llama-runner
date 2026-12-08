package proxy

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// routerUpstream is a fake router that captures the model field from requests.
type routerUpstream struct {
	srv      *httptest.Server
	captured []string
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
