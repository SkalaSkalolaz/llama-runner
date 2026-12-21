package app

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

func TestResolvePaths_MmprojTextArchWarns(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(home, "text-model.gguf")
	writeMinimalGGUF(t, model, "qwen4exp")
	mm := filepath.Join(home, "mmproj.gguf")
	if err := os.WriteFile(mm, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultConfig()
	cfg.ServerBin, cfg.Model, cfg.Mmproj, cfg.ChatTemplate = bin, model, mm, ""
	var stderr strings.Builder
	_, code := ResolvePaths(cfg, home, &strings.Builder{}, &stderr)
	if code != 0 {
		t.Fatalf("code = %d, want 0 (warning must not fail)", code)
	}
	if !strings.Contains(stderr.String(), "qwen4exp") {
		t.Errorf("mismatch warning missing: %q", stderr.String())
	}
}

// writeMinimalGGUF writes a GGUF v3 header declaring only general.architecture.
// It mirrors the gguf package's test builder but lives here so the app package
// stays independent of gguf's unexported test helpers.
func writeMinimalGGUF(t *testing.T, path, arch string) {
	t.Helper()
	var b []byte
	b = append(b, []byte("GGUF")...)
	b = binary.LittleEndian.AppendUint32(b, 3) // version
	b = binary.LittleEndian.AppendUint64(b, 0) // tensor_count
	b = binary.LittleEndian.AppendUint64(b, 1) // kv_count
	// key: general.architecture (string)
	key := "general.architecture"
	b = binary.LittleEndian.AppendUint64(b, uint64(len(key)))
	b = append(b, key...)
	b = binary.LittleEndian.AppendUint32(b, 8) // type: STRING
	// value: arch (string)
	b = binary.LittleEndian.AppendUint64(b, uint64(len(arch)))
	b = append(b, arch...)

	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestResolvePaths_VisionWarningNoMmproj verifies that launching a model whose
// GGUF declares a vision architecture, without -mmproj, prints the
// "images will be dropped" warning to stderr but still succeeds (exit 0).
func TestResolvePaths_VisionWarningNoMmproj(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(home, "vision-model.gguf")
	writeMinimalGGUF(t, model, "qwen3vl")

	cfg := config.DefaultConfig()
	cfg.ServerBin = bin
	cfg.Model = model
	cfg.Mmproj = ""
	cfg.ChatTemplate = "" // avoid the qwen auto-template fallback path

	var stderr strings.Builder
	p, code := ResolvePaths(cfg, home, &strings.Builder{}, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 (warning must not fail the launch); stderr: %s", code, stderr.String())
	}
	if p.Model != model {
		t.Errorf("resolved model = %q, want %q", p.Model, model)
	}
	out := stderr.String()
	if !strings.Contains(out, "qwen3vl") {
		t.Errorf("stderr missing vision warning naming the architecture; got: %q", out)
	}
	if !strings.Contains(out, "mmproj") {
		t.Errorf("stderr warning should mention -mmproj; got: %q", out)
	}
}

// TestResolvePaths_VisionNoWarningWhenMmprojSet verifies that a vision model
// launched WITH -mmproj produces no vision warning.
func TestResolvePaths_VisionNoWarningWhenMmprojSet(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(home, "vision-model.gguf")
	writeMinimalGGUF(t, model, "qwen3vl")
	mmproj := filepath.Join(home, "mmproj.gguf")
	writeMinimalGGUF(t, mmproj, "qwen3vl")

	cfg := config.DefaultConfig()
	cfg.ServerBin = bin
	cfg.Model = model
	cfg.Mmproj = mmproj
	cfg.ChatTemplate = ""

	var stderr strings.Builder
	_, code := ResolvePaths(cfg, home, &strings.Builder{}, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr: %s", code, stderr.String())
	}
	if strings.Contains(stderr.String(), "vision") {
		t.Errorf("unexpected vision warning when mmproj is set; got: %q", stderr.String())
	}
}

// TestResolvePaths_TextModelNoWarning verifies that a text-only model
// (non-vision architecture) produces no vision warning even without mmproj.
func TestResolvePaths_TextModelNoWarning(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(home, "text-model.gguf")
	writeMinimalGGUF(t, model, "qwen4exp") // the currently-running text arch

	cfg := config.DefaultConfig()
	cfg.ServerBin = bin
	cfg.Model = model
	cfg.Mmproj = ""
	cfg.ChatTemplate = ""

	var stderr strings.Builder
	_, code := ResolvePaths(cfg, home, &strings.Builder{}, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr: %s", code, stderr.String())
	}
	if strings.Contains(stderr.String(), "vision") {
		t.Errorf("unexpected vision warning for a text model; got: %q", stderr.String())
	}
}

// TestResolvePaths_VisionNoWarningWhenMmprojUrlSet verifies that a vision
// model launched with -mmproj-url (projector fetched by the server at load
// time) produces no vision warning — the projector IS configured, just not
// as a local file.
func TestResolvePaths_VisionNoWarningWhenMmprojUrlSet(t *testing.T) {
	home := t.TempDir()
	bin := filepath.Join(home, "llama-server")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	model := filepath.Join(home, "vision-model.gguf")
	writeMinimalGGUF(t, model, "qwen3vl")

	cfg := config.DefaultConfig()
	cfg.ServerBin = bin
	cfg.Model = model
	cfg.Mmproj = ""
	cfg.MmprojURL = "https://huggingface.co/org/repo/resolve/main/mmproj-model-f16.gguf"
	cfg.ChatTemplate = ""

	var stderr strings.Builder
	_, code := ResolvePaths(cfg, home, &strings.Builder{}, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr: %s", code, stderr.String())
	}
	if strings.Contains(stderr.String(), "vision") {
		t.Errorf("unexpected vision warning when mmproj-url is set; got: %q", stderr.String())
	}
}
