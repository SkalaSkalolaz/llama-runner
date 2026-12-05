package cli

import (
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/gguf"
)

// This module owns one responsibility: per-model llama-server compatibility
// arguments derived from the GGUF metadata — the Go counterpart of the same
// fix in gguf_skill_bench.py. A GGUF may declare a pre-tokenizer type the
// installed llama.cpp binary does not know yet (Qwen4 ships
// tokenizer.ggml.pre=qwen4 while older builds only know qwen35). Loading such
// a model fails with "unknown pre-tokenizer type"; the cure is a metadata
// override, not a different offload or context.
//
// The override is applied ONLY when the model file itself declares the
// unknown type and the user has not set tokenizer.ggml.pre via overrideKV.
// Every other model gets a byte-identical command line.
//
// When llama.cpp learns the type natively, delete its entry from
// preTokenizerFallbacks — nothing else needs to change. Until then, a user on
// a native-support build can pin the real value per profile:
// "overrideKV": ["tokenizer.ggml.pre=str:qwen4"].

const preTokenizerKey = "tokenizer.ggml.pre"

// preTokenizerFallbacks maps a GGUF pre-tokenizer type to a compatible one
// the binary knows. Keep it minimal: an entry also changes tokenization on
// binaries that DO support the original type natively.
var preTokenizerFallbacks = map[string]string{
	"qwen4": "qwen35",
}

// modelCompatArgs returns the --override-kv pairs for one model: the user's
// overrideKV entries verbatim, plus the automatic pre-tokenizer fallback when
// needed. A user entry for tokenizer.ggml.pre suppresses the automatic one
// (explicit intent wins).
func modelCompatArgs(modelPath string, userKV []string) []string {
	var args []string
	for _, kv := range userKV {
		if kv == "" {
			continue
		}
		args = append(args, "--override-kv", kv)
	}
	if hasKVKey(userKV, preTokenizerKey) {
		return args
	}
	pre := gguf.MetadataString(modelPath, preTokenizerKey)
	if fb, ok := preTokenizerFallbacks[pre]; ok {
		args = append(args, "--override-kv", preTokenizerKey+"=str:"+fb)
	}
	return args
}

// hasKVKey reports whether an overrideKV list already sets key. Entries are
// raw llama.cpp "key=type:value" strings.
func hasKVKey(list []string, key string) bool {
	for _, kv := range list {
		if strings.HasPrefix(kv, key+"=") {
			return true
		}
	}
	return false
}
