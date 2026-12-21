package routerpreset

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

func TestGenerate_AutoChatTemplateQwen(t *testing.T) {
	home := t.TempDir()
	tpl := filepath.Join(home, "qwen-fixed.jinja")
	os.WriteFile(tpl, []byte("x"), 0o600)
	profiles := map[string]*config.Config{
		"qwen3.8-root": {
			Model:        "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf",
			ChatTemplate: "auto", ChatTemplateFallback: "~/qwen-fixed.jinja",
		},
	}
	out, err := Generate(profiles, nil, home)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "chat-template-file = "+tpl) {
		t.Errorf("auto qwen template not resolved:\n%s", out)
	}
}

func TestGenerate_EmptyProfiles(t *testing.T) {
	_, err := Generate(nil, nil, "/home/test")
	if err == nil {
		t.Fatal("expected error for empty profiles")
	}
}

func TestGenerate_BasicSections(t *testing.T) {
	profiles := map[string]*config.Config{
		"qwen4-coder": {
			Model:      "/models/coder.gguf",
			CtxSize:    "196608",
			Temp:       "0.2",
			Parallel:   "1",
			CacheTypeK: "q8_0",
			CacheTypeV: "q8_0",
			Jinja:      true,
			Tools:      "all",
		},
		"qwen4-deep": {
			Model:           "/models/deep.gguf",
			CtxSize:         "196608",
			Temp:            "0.2",
			Parallel:        "1",
			Reasoning:       "on",
			ReasoningBudget: "2048",
			Jinja:           true,
			Tools:           "all",
		},
	}
	root := &config.Config{
		Tools:     "all",
		Jinja:     true,
		FlashAttn: "auto",
	}

	out, err := Generate(profiles, root, "/home/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)

	// Check sections exist (sorted: deep before coder alphabetically? no: "qwen4-coder" < "qwen4-deep")
	if !strings.Contains(s, "[qwen4-coder]") {
		t.Error("missing [qwen4-coder] section")
	}
	if !strings.Contains(s, "[qwen4-deep]") {
		t.Error("missing [qwen4-deep] section")
	}
	if !strings.Contains(s, "[*]") {
		t.Error("missing [*] section")
	}

	// Check model paths
	if !strings.Contains(s, "model = /models/coder.gguf") {
		t.Error("missing model path for coder")
	}
	if !strings.Contains(s, "model = /models/deep.gguf") {
		t.Error("missing model path for deep")
	}

	// Check per-model params
	if !strings.Contains(s, "c = 196608") {
		t.Error("missing ctx-size")
	}
	if !strings.Contains(s, "reasoning = on") {
		t.Error("missing reasoning for deep")
	}
	if !strings.Contains(s, "reasoning-budget = 2048") {
		t.Error("missing reasoning-budget for deep")
	}
	if !strings.Contains(s, "cache-type-k = q8_0") {
		t.Error("missing cache-type-k")
	}

	// Check that router-controlled keys are NOT emitted
	if strings.Contains(s, "host =") {
		t.Error("must not emit host")
	}
	if strings.Contains(s, "port =") {
		t.Error("must not emit port")
	}
	if strings.Contains(s, "-m ") || strings.Contains(s, "model = -m") {
		t.Error("must not emit -m as a key")
	}

	// Check deterministic order: qwen4-coder before qwen4-deep
	coderIdx := strings.Index(s, "[qwen4-coder]")
	deepIdx := strings.Index(s, "[qwen4-deep]")
	if coderIdx > deepIdx {
		t.Error("sections not sorted alphabetically")
	}
}

func TestGenerate_OverrideKV(t *testing.T) {
	profiles := map[string]*config.Config{
		"test": {
			Model:      "/models/test.gguf",
			OverrideKV: []string{"tokenizer.ggml.pre=qwen4", "special.key=int:42"},
		},
	}
	out, err := Generate(profiles, nil, "/home/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	if !strings.Contains(s, "override-kv = tokenizer.ggml.pre=qwen4,special.key=int:42") {
		t.Errorf("override-kv not joined correctly, got:\n%s", s)
	}
}

func TestGenerate_TildeExpansion(t *testing.T) {
	profiles := map[string]*config.Config{
		"test": {
			Model: "~/GGUF/model.gguf",
		},
	}
	out, err := Generate(profiles, nil, "/home/user")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	// Should be absolute, not contain ~
	if strings.Contains(s, "~/GGUF") {
		t.Error("tilde not expanded")
	}
	if !strings.Contains(s, "/home/user/GGUF/model.gguf") {
		t.Errorf("expected absolute path, got:\n%s", s)
	}
}

func TestGenerate_SkipsEmptyFields(t *testing.T) {
	profiles := map[string]*config.Config{
		"minimal": {
			Model: "/models/min.gguf",
		},
	}
	out, err := Generate(profiles, nil, "/home/test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(out)
	// Should only have model line, no empty keys
	if strings.Contains(s, "c = \n") || strings.Contains(s, "temp = \n") {
		t.Error("empty fields should be skipped")
	}
}

func TestGenerate_Mmproj(t *testing.T) {
	home := t.TempDir()
	mm := filepath.Join(home, "mmproj-F16.gguf")
	if err := os.WriteFile(mm, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	profiles := map[string]*config.Config{
		"vision": {Model: "/models/v.gguf", Mmproj: "~/mmproj-F16.gguf"},
		"broken": {Model: "/models/b.gguf", Mmproj: "~/absent.gguf"},
		"text":   {Model: "/models/t.gguf"},
	}
	out, err := Generate(profiles, nil, home)
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "mmproj = "+mm) {
		t.Errorf("existing mmproj not emitted with absolute path:\n%s", s)
	}
	if strings.Contains(s, "absent.gguf") {
		t.Errorf("missing mmproj file must be skipped, not written:\n%s", s)
	}
	if n := strings.Count(s, "mmproj = "); n != 1 {
		t.Errorf("mmproj lines = %d, want exactly 1 (text profile has none):\n%s", n, s)
	}
}

func TestGenerate_MmprojUrl(t *testing.T) {
	const url = "https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf"
	profiles := map[string]*config.Config{
		"vision": {Model: "/models/v.gguf", MmprojURL: url},
	}
	out, err := Generate(profiles, nil, "/home/test")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	if !strings.Contains(s, "mmproj-url = "+url) {
		t.Errorf("mmproj-url not emitted verbatim:\n%s", s)
	}
	if strings.Contains(s, "mmproj = ") {
		t.Errorf("no local mmproj expected when only the URL is set:\n%s", s)
	}
}
