package mcpswitch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMCP_Initialize(t *testing.T) {
	s := NewServer("http://localhost:9999", "token", []string{"coder", "deep"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`))
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d", w.Code)
	}

	var resp mcpResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error != nil {
		t.Fatalf("error: %v", resp.Error)
	}
	result, ok := resp.Result.(map[string]any)
	if !ok {
		t.Fatal("result is not a map")
	}
	if result["protocolVersion"] != "2024-11-05" {
		t.Errorf("protocolVersion = %v", result["protocolVersion"])
	}
}

func TestMCP_ToolsList(t *testing.T) {
	s := NewServer("http://localhost:9999", "token", []string{"qwen4-coder", "qwen4-deep"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d", w.Code)
	}

	var resp mcpResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error != nil {
		t.Fatalf("error: %v", resp.Error)
	}

	result := resp.Result.(map[string]any)
	tools := result["tools"].([]any)
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool, got %d", len(tools))
	}

	tool := tools[0].(map[string]any)
	if tool["name"] != "switch_model" {
		t.Errorf("tool name = %v", tool["name"])
	}
	desc := tool["description"].(string)
	if !strings.Contains(desc, "qwen4-coder") || !strings.Contains(desc, "qwen4-deep") {
		t.Errorf("description missing catalog: %s", desc)
	}
}

func TestMCP_ToolsCall_Success(t *testing.T) {
	// Fake proxy that accepts the switch.
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/switch" {
			http.Error(w, "not found", 404)
			return
		}
		var payload struct{ Alias string }
		json.NewDecoder(r.Body).Decode(&payload)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"active":  payload.Alias,
			"prev":    "old-model",
		})
	}))
	defer proxy.Close()

	s := NewServer(proxy.URL, "token", []string{"coder", "deep"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"switch_model","arguments":{"alias":"deep"}}}`))
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("code = %d, body = %s", w.Code, w.Body.String())
	}

	var resp mcpResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error != nil {
		t.Fatalf("error: %v", resp.Error.Message)
	}

	result := resp.Result.(map[string]any)
	content := result["content"].([]any)
	if len(content) == 0 {
		t.Fatal("empty content")
	}
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, "deep") {
		t.Errorf("result text missing model name: %s", text)
	}
	if !strings.Contains(text, "/model switch-to:") {
		t.Errorf("result text missing switch hint: %s", text)
	}
}

func TestMCP_ToolsCall_ProxyError(t *testing.T) {
	// Fake proxy that rejects the switch.
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":"unknown model"}`))
	}))
	defer proxy.Close()

	s := NewServer(proxy.URL, "token", []string{"coder"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"switch_model","arguments":{"alias":"nonexistent"}}}`))
	s.Handler().ServeHTTP(w, req)

	var resp mcpResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error == nil {
		t.Fatal("expected error for failed switch")
	}
	if !strings.Contains(resp.Error.Message, "switch failed") {
		t.Errorf("error message = %s", resp.Error.Message)
	}
}

func TestMCP_ToolsCall_MissingAlias(t *testing.T) {
	s := NewServer("http://localhost:9999", "token", []string{"coder"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"switch_model","arguments":{}}}`))
	s.Handler().ServeHTTP(w, req)

	var resp mcpResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error == nil {
		t.Fatal("expected error for missing alias")
	}
}

func TestMCP_UnknownMethod(t *testing.T) {
	s := NewServer("http://localhost:9999", "token", nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"jsonrpc":"2.0","id":6,"method":"unknown/method"}`))
	s.Handler().ServeHTTP(w, req)

	var resp mcpResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Error == nil || resp.Error.Code != -32601 {
		t.Fatal("expected method not found error")
	}
}

func TestMCP_MethodNotAllowed(t *testing.T) {
	s := NewServer("http://localhost:9999", "token", nil)
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/", nil)
	s.Handler().ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("code = %d, want 405", w.Code)
	}
}
