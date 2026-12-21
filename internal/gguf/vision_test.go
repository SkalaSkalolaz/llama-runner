package gguf

import (
	"path/filepath"
	"testing"
)

func TestArchitecture_ReadsGeneralArchitecture(t *testing.T) {
	data := buildGGUF(3,
		kvEntry{"general.architecture", 8, encStr("qwen3vl", true)},
		kvEntry{"general.name", 8, encStr("Qwen3-VL-8B", true)},
	)
	if got := Architecture(writeGGUF(t, data)); got != "qwen3vl" {
		t.Errorf("got %q, want qwen3vl", got)
	}
}

func TestArchitecture_Degrades(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"absent key", buildGGUF(3, kvEntry{"general.name", 8, encStr("x", true)})},
		{"not gguf", []byte("hello world")},
		{"truncated", buildGGUF(3, kvEntry{"general.architecture", 8, encStr("llama", true)})[:10]},
	}
	for _, c := range cases {
		if got := Architecture(writeGGUF(t, c.data)); got != "" {
			t.Errorf("%s: got %q, want empty", c.name, got)
		}
	}
	if got := Architecture(filepath.Join(t.TempDir(), "missing.gguf")); got != "" {
		t.Errorf("missing file: got %q, want empty", got)
	}
}

func TestIsVisionArchitecture(t *testing.T) {
	vision := []string{
		"qwen2vl", "qwen3vl", "qwen3vlmoe",
		"hunyuan_vl", "cogvlm", "llama4", "chameleon",
		"dots1", "dots3note",
		"gemma3", "gemma3n", "gemma4",
	}
	for _, arch := range vision {
		if !IsVisionArchitecture(arch) {
			t.Errorf("IsVisionArchitecture(%q) = false, want true", arch)
		}
	}

	// Text-only and ambiguous families must NOT be flagged as vision.
	nonVision := []string{
		"llama", "qwen3", "qwen3moe", "qwen4exp", "deepseek32",
		// Ambiguous families deliberately excluded (see visionArchitectures).
		"minicpm", "minicpm3", "granite", "mistral3",
		// Unknown / empty must be false ("unknown", not "text-only").
		"", "some-new-arch",
	}
	for _, arch := range nonVision {
		if IsVisionArchitecture(arch) {
			t.Errorf("IsVisionArchitecture(%q) = true, want false", arch)
		}
	}
}
