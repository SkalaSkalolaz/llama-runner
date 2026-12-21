package gguf

// This file extends the package's single responsibility — "what does this
// model file declare?" — with the two questions a vision-aware launcher needs:
//
//	Architecture(path)        → the model's general.architecture string
//	IsVisionArchitecture(arch)→ is that architecture a known vision family?
//
// Both degrade to ""/false on any problem (missing file, not GGUF, absent
// key), matching the package-wide rule: unknown means "do nothing", never
// "fail the launch". The vision list is deliberately conservative — see the
// comment on visionArchitectures for why ambiguous families are excluded.

// architectureKey is the GGUF metadata key that names the model family.
const architectureKey = "general.architecture"

// Architecture returns the model's general.architecture string (e.g.
// "qwen3vl", "llama", "gemma3"), or "" when the file is unreadable, not a
// GGUF, or does not declare the key. It is a thin wrapper over MetadataString
// so callers do not hard-code the key.
func Architecture(path string) string {
	return MetadataString(path, architectureKey)
}

// visionArchitectures lists GGUF general.architecture values that denote a
// model family with native or projector-based image input. The list is
// intentionally conservative and best-effort:
//
//   - It includes only families that are vision in essentially every variant
//     (the "vl"/"vlm" suffixes, natively-multimodal families, and the Gemma 3
//     generation). A model whose architecture is NOT here is treated as
//     "unknown", not "text-only" — callers must not infer text-only from a
//     false result.
//   - Ambiguous families are deliberately EXCLUDED to avoid false warnings:
//     minicpm/minicpm3 (MiniCPM text is common; only MiniCPM-V is vision),
//     granite/granitemoe (Granite text is common; Granite Vision is a
//     separate variant), mistral3/mistral4 (mixed text/vision variants), and
//     the llava-style families (llava, smolvlm, moondream, internvl), whose
//     backbones reuse generic text architectures and are only vision when a
//     matching mmproj is present — the architecture alone cannot tell.
//   - gemma3/gemma3n/gemma4 are included as vision families; the rare
//     text-only gemma3-1B variant is an accepted edge case (the warning is
//     soft, and gemma3 vision models are far more common).
//
// When llama.cpp adds a new vision family, append its general.architecture
// value here. The list is matched case-sensitively against the GGUF value.
var visionArchitectures = map[string]bool{
	// Qwen vision-language families (Qwen2-VL and Qwen2.5-VL both use qwen2vl).
	"qwen2vl":    true,
	"qwen3vl":    true,
	"qwen3vlmoe": true,
	// Hunyuan vision-language.
	"hunyuan_vl": true,
	// CogVLM — vision-only.
	"cogvlm": true,
	// Llama 4 — natively multimodal (image input in every variant).
	"llama4": true,
	// Chameleon — early-fusion multimodal.
	"chameleon": true,
	// DOTS — vision/OCR models.
	"dots1":     true,
	"dots3note": true,
	// Gemma 3 / 3n / 4 generation — vision families.
	"gemma3":  true,
	"gemma3n": true,
	"gemma4":  true,
}

// IsVisionArchitecture reports whether arch names a known vision family.
// An empty or unrecognised arch returns false — callers must treat that as
// "unknown", not as proof that the model is text-only (see
// visionArchitectures for why the list is conservative).
func IsVisionArchitecture(arch string) bool {
	return visionArchitectures[arch]
}
