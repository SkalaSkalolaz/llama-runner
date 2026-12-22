package proxy

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/convert"
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// REQUIRED: passthrough flushes SSE via http.NewResponseController, which
// only finds the underlying Flusher through Unwrap. Without this method
// streaming breaks.
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

func (s *statusRecorder) Write(p []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(p)
}

// handleMessagesRouter is the router-mode branch of handleMessages. It
// rewrites the model field to the active model (resolving switch-to: prefixes)
// and forwards to the router without any process restart.
//
// Exactly ONE upstream request per incoming request: the switch is resolved
// locally, the body is rewritten, and only THEN is the request forwarded.
// The active model is committed after a successful response, so a failed
// load leaves the session on the model that still works.
func (h *proxyHandler) handleMessagesRouter(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			convert.WriteAnthropicError(w, http.StatusRequestEntityTooLarge,
				"request_too_large", strings.TrimSuffix(i18n.TF(i18n.MsgBodyTooLarge, maxErr.Limit), "\n"))
			return
		}
		convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	defer r.Body.Close()

	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error",
			strings.TrimSuffix(i18n.TF(i18n.MsgInvalidJSON, err), "\n"))
		return
	}

	model, _ := req["model"].(string)
	model = strings.TrimSpace(model)

	// switchTarget is non-empty only for an explicit switch-to: request.
	switchTarget := ""
	if target, ok := strings.CutPrefix(model, config.SwitchPrefix); ok {
		target = strings.TrimSpace(target)
		if !h.routerModelInCatalog(target) {
			convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error",
				strings.TrimSuffix(i18n.TF(i18n.MsgErrUnknownProfile, target), "\n"))
			return
		}
		switchTarget, model = target, target
	} else {
		model = h.getActiveModel()
	}

	// Runtime vision check: if this request carries image blocks but the model
	// that will serve it has no projector configured, surface it under -v. The
	// local route is a verbatim passthrough, so the conversion statistics that
	// cover the hybrid route would never see these images.
	h.warnIfImagesWithoutVision(req, model)

	req["model"] = model
	rewritten, _ := json.Marshal(req)
	r.Body = io.NopCloser(bytes.NewReader(rewritten))

	// When the server runs with --no-models-autoload, override the flag per
	// request so llama-server loads the target model on demand.
	if !h.cfg.ModelsAutoload {
		q := r.URL.Query()
		q.Set("autoload", "true")
		r.URL.RawQuery = q.Encode()
	}

	if switchTarget == "" {
		h.passthrough(w, r)
		return
	}

	prev := h.getActiveModel()
	rec := &statusRecorder{ResponseWriter: w}
	h.passthrough(rec, r)
	if rec.status == 0 || rec.status < 400 {
		h.setActiveModel(switchTarget)
		h.logf(i18n.T(i18n.MsgSwapVerbose), prev, switchTarget)
	}
}

// handleInternalSwitch handles POST /internal/switch — the endpoint called
// by the MCP switch_model tool. It validates the alias, updates the active
// model, and optionally pre-warms via POST /models/load.
func (h *proxyHandler) handleInternalSwitch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		convert.WriteAnthropicError(w, http.StatusMethodNotAllowed, "invalid_request_error", "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB is plenty for a switch request
	body, err := io.ReadAll(r.Body)
	if err != nil {
		convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	defer r.Body.Close()

	var payload struct {
		Alias string `json:"alias"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}

	alias := strings.TrimSpace(payload.Alias)
	if alias == "" {
		convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error", "alias is required")
		return
	}
	if !h.routerModelInCatalog(alias) {
		convert.WriteAnthropicError(w, http.StatusBadRequest, "invalid_request_error",
			strings.TrimSuffix(i18n.TF(i18n.MsgErrUnknownProfile, alias), "\n"))
		return
	}

	prev := h.getActiveModel()
	h.setActiveModel(alias)
	h.logf(i18n.T(i18n.MsgSwapVerbose), prev, alias)

	// Best-effort pre-warm: POST /models/load to the router.
	// Non-blocking on error — the model will autoload on first request anyway.
	go h.prewarmModel(alias)

	convert.WriteJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"active":  alias,
		"prev":    prev,
	})
}

// handleInternalModel handles GET /internal/model — the read-side companion
// to /internal/switch. It reports the model the proxy currently routes to
// (routerActive in router mode, the launch alias otherwise) so external
// controllers (the Slack CHAT adapter, the MCP switch tool) can display the
// active model without guessing. GET only; anything else is 405.
func (h *proxyHandler) handleInternalModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		convert.WriteAnthropicError(w, http.StatusMethodNotAllowed, "invalid_request_error", "method not allowed")
		return
	}
	active := h.getActiveModel()
	if active == "" && h.cfg != nil {
		active = h.cfg.Alias
	}
	resp := map[string]any{"active": active}
	if ctx, par := h.activeModelBudget(); ctx > 0 && par > 0 {
		resp["context"] = ctx
		resp["parallel"] = par
	}
	convert.WriteJSON(w, http.StatusOK, resp)
}

// activeModelBudget returns the per-slot context window and slot count of
// the currently active model, mirroring cli.ContextTokensPerSlot semantics
// without importing the cli package: CtxSize / Parallel, where an empty
// Parallel means one slot. Both values are 0 when the active model has no
// known profile or its numbers are not positive integers ("auto", "-1",
// garbage) — callers then omit the fields from the response.
//
// Profiles is immutable after startup, so no lock is taken for its read;
// the active alias is fetched via getActiveModel (which takes routerMu
// itself) before this function touches cfg.
func (h *proxyHandler) activeModelBudget() (ctx, parallel int) {
	if h.cfg == nil {
		return 0, 0
	}
	pc := h.cfg.Profiles[h.getActiveModel()]
	if pc == nil {
		return 0, 0
	}
	c, err := strconv.Atoi(strings.TrimSpace(pc.CtxSize))
	if err != nil || c <= 0 {
		return 0, 0
	}
	p := 1
	if s := strings.TrimSpace(pc.Parallel); s != "" {
		v, err := strconv.Atoi(s)
		if err != nil || v <= 0 {
			return 0, 0
		}
		p = v
	}
	return c / p, p
}

// prewarmModel sends POST /models/load to the router. Errors are logged but
// not propagated — autoload handles the case where pre-warm fails.
func (h *proxyHandler) prewarmModel(alias string) {
	url := h.currentServerURL() + "/models/load"
	payload, _ := json.Marshal(map[string]string{"model": alias})
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		h.logf("prewarm: request build error: %v", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.local().Do(req)
	if err != nil {
		h.logf("prewarm: %s: %v", alias, err)
		return
	}
	resp.Body.Close()
	h.logf("prewarm: %s: status %d", alias, resp.StatusCode)
}

// routerModelInCatalog checks whether alias is a known model.
func (h *proxyHandler) routerModelInCatalog(alias string) bool {
	h.routerMu.RLock()
	defer h.routerMu.RUnlock()
	for _, a := range h.routerCatalog {
		if strings.EqualFold(a, alias) {
			return true
		}
	}
	return false
}

// getActiveModel returns the current active model name.
func (h *proxyHandler) getActiveModel() string {
	h.routerMu.RLock()
	defer h.routerMu.RUnlock()
	return h.routerActive
}

// setActiveModel updates the active model.
func (h *proxyHandler) setActiveModel(alias string) {
	h.routerMu.Lock()
	defer h.routerMu.Unlock()
	h.routerActive = alias
}

// initRouterState initializes the router-mode state on the proxy handler.
// Called from Start when cfg.RouterMode is true.
func (h *proxyHandler) initRouterState(catalog []string) {
	h.routerMu.Lock()
	defer h.routerMu.Unlock()
	h.routerActive = h.cfg.Alias // start with the launch model
	h.routerCatalog = catalog
}
