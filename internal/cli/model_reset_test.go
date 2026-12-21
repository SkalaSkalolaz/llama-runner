package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const modelBoundConfig = `{
	"model": "~/GGUF/a.gguf",
	"mmproj": "~/GGUF/mmproj-F16.gguf",
	"mmprojUrl": "https://example.com/mmproj.gguf",
	"overrideKV": ["tokenizer.ggml.pre=str:qwen35"],
	"specType": "draft-mtp",
	"specDraftModel": "~/GGUF/draft.gguf",
	"chatTemplate": "/custom/t.jinja",
	"parallel": "4"
}`

func writeModelBoundConfig(t *testing.T) (string, string) {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "config.json")
	if err := os.WriteFile(p, []byte(modelBoundConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir, p
}

func TestParseFlags_CLIModelResetsModelBoundSettings(t *testing.T) {
	dir, p := writeModelBoundConfig(t)
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome(
		[]string{"-config", p, "-model", "~/GGUF/Ornith-1.5-9B-Q6_K.gguf"}, &buf, dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mmproj != "" || cfg.MmprojURL != "" {
		t.Errorf("projector leaked: mmproj=%q url=%q", cfg.Mmproj, cfg.MmprojURL)
	}
	if len(cfg.OverrideKV) != 0 {
		t.Errorf("OverrideKV leaked: %v", cfg.OverrideKV)
	}
	if cfg.SpecType != "" || cfg.SpecDraftModel != "" {
		t.Errorf("spec leaked: type=%q draft=%q", cfg.SpecType, cfg.SpecDraftModel)
	}
	if cfg.ChatTemplate != "auto" || cfg.ChatTemplateSet {
		t.Errorf("chatTemplate=%q set=%v, want auto/false", cfg.ChatTemplate, cfg.ChatTemplateSet)
	}
	if cfg.Parallel != "1" {
		t.Errorf("Parallel=%q, want 1", cfg.Parallel)
	}
}

func TestParseFlags_CLIModelExplicitFlagsBeatReset(t *testing.T) {
	dir, p := writeModelBoundConfig(t)
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome([]string{"-config", p,
		"-model", "~/GGUF/b.gguf",
		"-mmproj", "~/GGUF/own.gguf",
		"-chat-template", "/custom/t.jinja",
		"-spec-draft-model", "~/GGUF/own-draft.gguf",
		"-parallel", "2"}, &buf, dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mmproj != "~/GGUF/own.gguf" {
		t.Errorf("explicit -mmproj lost: %q", cfg.Mmproj)
	}
	if cfg.ChatTemplate != "/custom/t.jinja" || !cfg.ChatTemplateSet {
		t.Errorf("explicit -chat-template lost: %q set=%v", cfg.ChatTemplate, cfg.ChatTemplateSet)
	}
	if cfg.SpecDraftModel != "~/GGUF/own-draft.gguf" || cfg.Parallel != "2" {
		t.Errorf("explicit spec/parallel lost: %q / %q", cfg.SpecDraftModel, cfg.Parallel)
	}
	if len(cfg.OverrideKV) != 0 {
		t.Errorf("OverrideKV must reset (no CLI flag): %v", cfg.OverrideKV)
	}
}

func TestParseFlags_NoCLIModelKeepsFileSettings(t *testing.T) {
	dir, p := writeModelBoundConfig(t)
	var buf bytes.Buffer
	cfg, err := ParseFlagsWithHome([]string{"-config", p}, &buf, dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mmproj == "" || len(cfg.OverrideKV) != 1 || cfg.ChatTemplate != "/custom/t.jinja" || cfg.Parallel != "4" {
		t.Errorf("file settings clobbered without -model: %+v", cfg)
	}
}
