package proxy

import (
	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// This file gives the proxy a runtime vision check for the local routes
// (router mode and the switched local route), where requests are forwarded to
// llama-server verbatim and the proxy's own conversion statistics do not
// apply. When a request carries image blocks but the model that will serve it
// has no multimodal projector configured, the pixels reach a server that
// cannot process them; this surfaces that as a -v log line instead of leaving
// it silent.
//
// The check is config-based on purpose: the profile catalog (cfg.Profiles,
// keyed by alias) is the source of truth for how each model instance is
// launched, so no per-request network call to /props is needed and the
// zero-copy passthrough of the single-model route stays untouched. The check
// runs only where the request body is already parsed (router mode), so it
// adds no I/O.

// requestHasImages reports whether an Anthropic Messages request body carries
// at least one image content block. It scans user/assistant message content
// arrays and, recursively, the content arrays of tool_result blocks (where a
// tool such as a screenshot reader returns images). A plain-string content or
// a body without messages yields false.
func requestHasImages(req map[string]any) bool {
	msgs, ok := req["messages"].([]any)
	if !ok {
		return false
	}
	for _, m := range msgs {
		msg, ok := m.(map[string]any)
		if !ok {
			continue
		}
		if contentHasImages(msg["content"]) {
			return true
		}
	}
	return false
}

// contentHasImages reports whether a message content value (string or block
// array) contains an image block, descending into tool_result content arrays.
func contentHasImages(content any) bool {
	blocks, ok := content.([]any)
	if !ok {
		return false
	}
	for _, b := range blocks {
		block, ok := b.(map[string]any)
		if !ok {
			continue
		}
		if t, _ := block["type"].(string); t == "image" {
			return true
		}
		// tool_result blocks nest their own content array, which may hold
		// images (e.g. a tool that read an image file).
		if t, _ := block["type"].(string); t == "tool_result" {
			if contentHasImages(block["content"]) {
				return true
			}
		}
	}
	return false
}

func requestHasImagesOpenAI(req map[string]any) bool {
	msgs, ok := req["messages"].([]any)
	if !ok {
		return false
	}
	for _, m := range msgs {
		msg, ok := m.(map[string]any)
		if !ok {
			continue
		}
		blocks, ok := msg["content"].([]any)
		if !ok {
			continue
		}
		for _, b := range blocks {
			if bm, ok := b.(map[string]any); ok {
				if t, _ := bm["type"].(string); t == "image_url" {
					return true
				}
			}
		}
	}
	return false
}

// modelHasVision reports whether the model instance behind alias is launched
// with a multimodal projector — either a local file (Mmproj) or a URL the
// server fetches at load time (MmprojURL). The profile catalog is keyed by
// alias; a model that is not a named profile falls back to the root config's
// projector settings (the single-model launch case). An empty alias or a
// missing catalog yields the root fallback.
func (h *proxyHandler) modelHasVision(alias string) bool {
	if h.cfg == nil {
		return false
	}
	if h.cfg.Profiles != nil {
		if pc, ok := h.cfg.Profiles[alias]; ok && pc != nil {
			return pc.Mmproj != "" || pc.MmprojURL != ""
		}
	}
	return h.cfg.Mmproj != "" || h.cfg.MmprojURL != ""
}

// warnIfImagesWithoutVision logs a -v diagnostic when req carries image blocks
// but the model that will serve it (alias) has no projector configured. It is
// a no-op when the request has no images or the model can process them, so
// callers can invoke it unconditionally on the local routes.
func (h *proxyHandler) warnIfImagesWithoutVision(req map[string]any, alias string) {
	if (!requestHasImages(req) && !requestHasImagesOpenAI(req)) || h.modelHasVision(alias) {
		return
	}
	h.logf(i18n.TF(i18n.MsgProxyVisionNoProj, alias))
}
