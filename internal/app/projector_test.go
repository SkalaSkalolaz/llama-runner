package app

import (
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

func projCfg() *config.Config {
	return &config.Config{
		Alias: "qwen4-root",
		Model: "~/GGUF/qwen4.gguf",
		Profiles: map[string]*config.Config{
			"qwen4-root":  {Alias: "qwen4-root", Model: "~/GGUF/qwen4.gguf"},
			"qwen4-coder": {Alias: "qwen4-coder", Model: "~/GGUF/qwen4.gguf"},
			"author":      {Alias: "author", Model: "~/GGUF/gigachat4.gguf"},
		},
	}
}

func TestApplyCLIProjector_RunningProfileCLIWins(t *testing.T) {
	cfg := projCfg()
	cfg.Mmproj = "~/GGUF/mmproj-F16.gguf"
	cfg.Profiles["qwen4-root"].Mmproj = "~/GGUF/old.gguf"
	applyCLIProjector(cfg)
	if got := cfg.Profiles["qwen4-root"].Mmproj; got != cfg.Mmproj {
		t.Errorf("running profile Mmproj = %q, want the CLI value %q", got, cfg.Mmproj)
	}
}

func TestApplyCLIProjector_SameModelInheritsForeignUntouched(t *testing.T) {
	cfg := projCfg()
	cfg.Mmproj = "~/GGUF/mmproj-F16.gguf"
	applyCLIProjector(cfg)
	if got := cfg.Profiles["qwen4-coder"].Mmproj; got != cfg.Mmproj {
		t.Errorf("same-model profile Mmproj = %q, want %q", got, cfg.Mmproj)
	}
	if got := cfg.Profiles["author"].Mmproj; got != "" {
		t.Errorf("foreign-model profile Mmproj = %q, want empty", got)
	}
}

func TestApplyCLIProjector_KeepsOwnValueOnOtherProfiles(t *testing.T) {
	cfg := projCfg()
	cfg.Mmproj = "~/GGUF/mmproj-F16.gguf"
	cfg.Profiles["qwen4-coder"].Mmproj = "~/GGUF/own.gguf"
	applyCLIProjector(cfg)
	if got := cfg.Profiles["qwen4-coder"].Mmproj; got != "~/GGUF/own.gguf" {
		t.Errorf("profile's own Mmproj overwritten: %q", got)
	}
}

func TestApplyCLIProjector_MmprojURL(t *testing.T) {
	cfg := projCfg()
	cfg.MmprojURL = "https://example.com/mmproj.gguf"
	applyCLIProjector(cfg)
	if got := cfg.Profiles["qwen4-root"].MmprojURL; got != cfg.MmprojURL {
		t.Errorf("running profile MmprojURL = %q, want %q", got, cfg.MmprojURL)
	}
}

func TestApplyCLIProjector_NoProjectorNoChange(t *testing.T) {
	cfg := projCfg()
	cfg.Profiles["qwen4-root"].Mmproj = "~/GGUF/own.gguf"
	applyCLIProjector(cfg)
	if got := cfg.Profiles["qwen4-root"].Mmproj; got != "~/GGUF/own.gguf" {
		t.Errorf("profile Mmproj changed without a CLI projector: %q", got)
	}
}

func TestApplyCLIProjector_NilSafe(t *testing.T) {
	applyCLIProjector(nil)
	applyCLIProjector(&config.Config{Mmproj: "~/m.gguf"}) // no catalog — no panic
}
