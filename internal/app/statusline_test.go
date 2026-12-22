package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWriteStatuslineScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("statusline.sh is POSIX-only")
	}
	home := t.TempDir()
	path, err := writeStatuslineScript(home)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".config", "llama-runner", "statusline.sh")
	if path != want {
		t.Errorf("path = %s, want %s", path, want)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("mode = %v, want 0755", info.Mode().Perm())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "/internal/model") {
		t.Error("script does not reference /internal/model")
	}
	// Idempotent overwrite.
	if _, err := writeStatuslineScript(home); err != nil {
		t.Fatal(err)
	}
}

func TestStatuslineScript_WithCurlStub(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("statusline.sh is POSIX-only")
	}
	home := t.TempDir()
	path, err := writeStatuslineScript(home)
	if err != nil {
		t.Fatal(err)
	}

	// PATH stub: curl returns the proxy response.
	stubDir := t.TempDir()
	stub := filepath.Join(stubDir, "curl")
	stubBody := "#!/bin/sh\nprintf '{\"active\":\"qwen4-coder\",\"context\":196608}'\n"
	if err := os.WriteFile(stub, []byte(stubBody), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("sh", path)
	cmd.Env = append(os.Environ(),
		"PATH="+stubDir+":"+os.Getenv("PATH"),
		"ANTHROPIC_BASE_URL=http://127.0.0.1:9",
		"ANTHROPIC_AUTH_TOKEN=test-token",
	)
	cmd.Stdin = strings.NewReader(`{"model":{"display_name":"Claude"},"workspace":{"current_dir":"/home/user/project"}}`)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("script failed: %v", err)
	}
	if !strings.Contains(string(out), "qwen4-coder") {
		t.Errorf("output = %q, want it to contain qwen4-coder", out)
	}
	if !strings.Contains(string(out), "project") {
		t.Errorf("output = %q, want it to contain project", out)
	}
}

func TestStatuslineScript_FallbackWithoutCurl(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("statusline.sh is POSIX-only")
	}
	home := t.TempDir()
	path, err := writeStatuslineScript(home)
	if err != nil {
		t.Fatal(err)
	}

	// PATH stub without curl: the script must fall back to display_name.
	// The stub dir comes FIRST so curl is not found, but the real PATH
	// stays available for cat/sed/head/basename.
	stubDir := t.TempDir()
	cmd := exec.Command("sh", path)
	cmd.Env = append(os.Environ(),
		"PATH="+stubDir+":"+os.Getenv("PATH"),
		"ANTHROPIC_BASE_URL=http://127.0.0.1:9",
	)
	cmd.Stdin = strings.NewReader(`{"model":{"display_name":"Startup-Model"},"workspace":{"current_dir":"/tmp"}}`)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("script failed: %v", err)
	}
	if !strings.Contains(string(out), "Startup-Model") {
		t.Errorf("output = %q, want fallback to Startup-Model", out)
	}
}
