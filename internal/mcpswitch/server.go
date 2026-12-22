// Package mcpswitch implements a minimal MCP (Model Context Protocol) HTTP
// server that exposes a single tool: switch_model. This allows the active LLM
// in a Claude Code session to switch the local model without the /model menu.
//
// The server implements only the three MCP methods needed for tool invocation:
// initialize, tools/list, and tools/call. It proxies switch requests to the
// llama-runner proxy's /internal/switch endpoint.
package mcpswitch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Server is a minimal MCP HTTP server exposing the switch_model tool.
type Server struct {
	// ProxyURL is the base URL of the llama-runner proxy (e.g. "http://127.0.0.1:8082").
	ProxyURL string
	// ProxyToken is the bearer token for authenticating with the proxy.
	ProxyToken string
	// Catalog is the list of available model aliases (for the tool description).
	Catalog []string
	// client is the HTTP client for proxying requests.
	client *http.Client
}

// NewServer creates a new MCP switch server.
func NewServer(proxyURL, proxyToken string, catalog []string) *Server {
	return &Server{
		ProxyURL:   proxyURL,
		ProxyToken: proxyToken,
		Catalog:    catalog,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Handler returns an http.Handler that serves the MCP protocol.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(s.handleMCP)
}

// mcpRequest is a JSON-RPC 2.0 request.
type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// mcpResponse is a JSON-RPC 2.0 response.
type mcpResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *mcpError `json:"error,omitempty"`
}

// mcpError is a JSON-RPC 2.0 error object.
type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// toolDef describes the switch_model tool.
type toolDef struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema inputSchema `json:"inputSchema"`
}

// inputSchema is the JSON Schema for the tool's input.
type inputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]property `json:"properties"`
	Required   []string            `json:"required"`
}

// property describes one input parameter.
type property struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

// handleMCP dispatches MCP requests.
func (s *Server) handleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeError(w, nil, -32700, "parse error")
		return
	}
	defer r.Body.Close()

	var req mcpRequest
	if err := json.Unmarshal(body, &req); err != nil {
		s.writeError(w, nil, -32700, "parse error")
		return
	}

	switch req.Method {
	case "initialize":
		s.handleInitialize(w, &req)
	case "tools/list":
		s.handleToolsList(w, &req)
	case "tools/call":
		s.handleToolsCall(w, &req)
	default:
		s.writeError(w, req.ID, -32601, "method not found")
	}
}

// handleInitialize responds to the MCP initialize request.
func (s *Server) handleInitialize(w http.ResponseWriter, req *mcpRequest) {
	result := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities": map[string]any{
			"tools": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    "llama-runner-switch",
			"version": "1.0.0",
		},
	}
	s.writeResult(w, req.ID, result)
}

// handleToolsList responds with the available tools.
func (s *Server) handleToolsList(w http.ResponseWriter, req *mcpRequest) {
	catalogDesc := ""
	for i, a := range s.Catalog {
		if i > 0 {
			catalogDesc += ", "
		}
		catalogDesc += a
	}

	tool := toolDef{
		Name:        "switch_model",
		Description: fmt.Sprintf("Switch the active local model. Available models: %s.", catalogDesc),
		InputSchema: inputSchema{
			Type: "object",
			Properties: map[string]property{
				"alias": {
					Type:        "string",
					Description: "The model alias to switch to (e.g. 'qwen4-coder', 'qwen4-deep').",
				},
			},
			Required: []string{"alias"},
		},
	}

	result := map[string]any{
		"tools": []toolDef{tool},
	}
	s.writeResult(w, req.ID, result)
}

// handleToolsCall executes the switch_model tool.
func (s *Server) handleToolsCall(w http.ResponseWriter, req *mcpRequest) {
	var params struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &params); err != nil {
		s.writeError(w, req.ID, -32602, "invalid params")
		return
	}

	if params.Name != "switch_model" {
		s.writeError(w, req.ID, -32602, fmt.Sprintf("unknown tool: %s", params.Name))
		return
	}

	alias, ok := params.Arguments["alias"].(string)
	if !ok || alias == "" {
		s.writeError(w, req.ID, -32602, "alias is required")
		return
	}

	// Proxy the switch request to the llama-runner proxy.
	result, err := s.callSwitch(alias)
	if err != nil {
		s.writeError(w, req.ID, -32603, fmt.Sprintf("switch failed: %v", err))
		return
	}

	s.writeResult(w, req.ID, result)
}

// callSwitch sends the switch request to the proxy's /internal/switch endpoint.
func (s *Server) callSwitch(alias string) (map[string]any, error) {
	payload, _ := json.Marshal(map[string]string{"alias": alias})
	url := s.ProxyURL + "/internal/switch"

	httpReq, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if s.ProxyToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+s.ProxyToken)
	}

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("proxy returned %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	// Format as MCP tool result.
	msg := fmt.Sprintf("Switched to model: %s", alias)
	if prev, ok := result["prev"].(string); ok && prev != "" {
		msg = fmt.Sprintf("Switched from %s to %s", prev, alias)
	}
	// The Claude Code UI label is pinned at launch and does not follow the
	// proxy's routing; tell the model how the user can sync it. English
	// literal on purpose: this text is model input, not user-facing UI.
	msg += fmt.Sprintf(" NOTE: the Claude Code UI label still shows the startup model; to sync it, the user can run /model switch-to:%s.", alias)

	return map[string]any{
		"content": []map[string]any{
			{"type": "text", "text": msg},
		},
	}, nil
}

// writeResult sends a successful JSON-RPC response.
func (s *Server) writeResult(w http.ResponseWriter, id any, result any) {
	resp := mcpResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// writeError sends a JSON-RPC error response.
func (s *Server) writeError(w http.ResponseWriter, id any, code int, message string) {
	resp := mcpResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &mcpError{Code: code, Message: message},
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
