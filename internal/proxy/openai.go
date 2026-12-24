package proxy

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/convert"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// writeOpenAIError emits an OpenAI-shaped error body. The Anthropic shape
// must not be used on this route: OpenCode parses {"error":{...}}.
func writeOpenAIError(w http.ResponseWriter, status int, kind, msg string) {
	convert.WriteJSON(w, status, map[string]any{
		"error": map[string]any{"message": msg, "type": kind, "code": status},
	})
}

// handleChatCompletions is the OpenAI frontend used by OpenCode. It mirrors
// handleMessages, with one deliberate difference: selecting a model in
// OpenCode is an explicit user action, so a BARE catalog alias different
// from the active one triggers a switch. Background traffic is pinned to
// small_model in the generated config and therefore never swaps.
func (h *proxyHandler) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	if !h.externalMode() && h.swapper == nil && (h.cfg == nil || !h.cfg.RouterMode) {
		h.passthrough(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeOpenAIError(w, http.StatusRequestEntityTooLarge, "request_too_large",
				strings.TrimSuffix(i18n.TF(i18n.MsgBodyTooLarge, maxErr.Limit), "\n"))
			return
		}
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	defer r.Body.Close()

	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error",
			strings.TrimSuffix(i18n.TF(i18n.MsgInvalidJSON, err), "\n"))
		return
	}
	model, _ := req["model"].(string)
	model = strings.TrimSpace(model)
	model = strings.TrimPrefix(model, "llama/")

	target := ""
	if t, ok := strings.CutPrefix(model, config.SwitchPrefix); ok {
		target = strings.TrimSpace(t)
	} else if h.cfg != nil && h.cfg.AutoMode() {
		if model != "" && model != h.getActiveModel() {
			h.logf(i18n.T(i18n.MsgAutoSwitchIgnored), model)
		}
		model = h.getActiveModel()
	} else if model != "" && h.knownAlias(model) && !strings.EqualFold(model, h.activeAlias()) {
		target = model
	} else {
		model = h.activeAlias()
	}
	if target != "" {
		model = target
	}

	h.warnIfImagesWithoutVision(req, model)
	req["model"] = model
	rewritten, _ := json.Marshal(req)
	r.Body = io.NopCloser(bytes.NewReader(rewritten))

	if h.cfg != nil && h.cfg.RouterMode {
		if !h.cfg.ModelsAutoload {
			q := r.URL.Query()
			q.Set("autoload", "true")
			r.URL.RawQuery = q.Encode()
		}
		if target == "" {
			h.passthrough(w, r)
			return
		}
		if !h.routerModelInCatalog(target) {
			writeOpenAIError(w, http.StatusBadRequest, "invalid_request_error",
				strings.TrimSuffix(i18n.TF(i18n.MsgErrUnknownProfile, target), "\n"))
			return
		}
		prev := h.getActiveModel()
		rec := &statusRecorder{ResponseWriter: w}
		h.passthrough(rec, r)
		if rec.status == 0 || rec.status < 400 {
			h.setActiveModel(target)
			h.logf(i18n.T(i18n.MsgSwapVerbose), prev, target)
		}
		return
	}

	if h.swapper != nil {
		h.swapper.IncInflight()
		defer h.swapper.DecInflight()
	}
	if target != "" && h.swapper != nil && !strings.EqualFold(target, h.swapper.CurrentAlias()) {
		h.swapMu.Lock()
		newURL, serr := h.swapper.SwapTo(r.Context(), target)
		if serr == nil {
			h.setServerURL(newURL)
		}
		h.swapMu.Unlock()
		if serr != nil {
			writeOpenAIError(w, http.StatusBadGateway, "api_error",
				strings.TrimSuffix(i18n.TF(i18n.MsgSwapFailed, target, serr), "\n"))
			return
		}
	}
	if h.externalMode() && !h.isLocalModel(model) {
		h.forwardOpenAIUpstream(w, r, rewritten)
		return
	}
	h.passthrough(w, r)
}

// knownAlias reports whether name is in the swapper's or router's catalog.
func (h *proxyHandler) knownAlias(name string) bool {
	if h.cfg != nil && h.cfg.RouterMode {
		return h.routerModelInCatalog(name)
	}
	if h.swapper == nil {
		return false
	}
	for _, a := range h.swapper.CatalogAliases() {
		if strings.EqualFold(a, name) {
			return true
		}
	}
	return false
}

func (h *proxyHandler) activeAlias() string {
	if h.cfg != nil && h.cfg.RouterMode {
		return h.getActiveModel()
	}
	if h.swapper != nil {
		return h.swapper.CurrentAlias()
	}
	if h.cfg != nil {
		return h.cfg.Alias
	}
	return ""
}

func (h *proxyHandler) isLocalModel(name string) bool {
	return strings.EqualFold(name, localModelName) ||
		(h.cfg != nil && h.cfg.Alias != "" && strings.EqualFold(name, h.cfg.Alias)) ||
		h.knownAlias(name)
}

// forwardOpenAIUpstream sends an OpenAI body to the external provider
// unchanged — no dialect conversion is needed on this route.
func (h *proxyHandler) forwardOpenAIUpstream(w http.ResponseWriter, r *http.Request, body []byte) {
	target := openAIEndpoint(h.cfg.OpenAIBaseURL, h.cfg.OpenAIPath)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		writeOpenAIError(w, http.StatusInternalServerError, "api_error", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	if h.cfg.OpenAIKey != "" {
		req.Header.Set("Authorization", "Bearer "+h.cfg.OpenAIKey)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		writeOpenAIError(w, http.StatusBadGateway, "api_error",
			strings.TrimSuffix(i18n.TF(i18n.MsgUpstreamOpenai, err), "\n"))
		return
	}
	defer resp.Body.Close()
	streamUpstream(w, resp)
}
