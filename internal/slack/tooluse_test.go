package slack

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFileToolExecutorReadFile(t *testing.T) {
	dir := t.TempDir()
	testFile := filepath.Join(dir, "test.txt")
	if err := os.WriteFile(testFile, []byte("hello"), 0o644); err != nil {
		t.Fatalf("setup: %v", err)
	}

	e := NewFileToolExecutor(dir)
	content, err := e.Execute(context.Background(), ToolUse{
		Name:  "read_file",
		Input: map[string]any{"path": "test.txt"},
	})
	if err != nil {
		t.Fatalf("read_file: %v", err)
	}
	if content != "hello" {
		t.Errorf("content = %q, want %q", content, "hello")
	}
}

func TestFileToolExecutorWriteFile(t *testing.T) {
	dir := t.TempDir()
	e := NewFileToolExecutor(dir)

	result, err := e.Execute(context.Background(), ToolUse{
		Name: "write_file",
		Input: map[string]any{
			"path":    "subdir/test.txt",
			"content": "world",
		},
	})
	if err != nil {
		t.Fatalf("write_file: %v", err)
	}
	if !strings.Contains(result, "wrote 5 bytes") {
		t.Errorf("result = %q, want 'wrote 5 bytes'", result)
	}

	// Verify the file was created.
	data, err := os.ReadFile(filepath.Join(dir, "subdir", "test.txt"))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "world" {
		t.Errorf("file content = %q, want %q", string(data), "world")
	}
}

func TestFileToolExecutorListDir(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	os.MkdirAll(filepath.Join(dir, "subdir"), 0o755)

	e := NewFileToolExecutor(dir)
	result, err := e.Execute(context.Background(), ToolUse{
		Name:  "list_dir",
		Input: map[string]any{"path": "."},
	})
	if err != nil {
		t.Fatalf("list_dir: %v", err)
	}
	if !strings.Contains(result, "a.txt") {
		t.Errorf("result = %q, want 'a.txt'", result)
	}
	if !strings.Contains(result, "subdir/") {
		t.Errorf("result = %q, want 'subdir/'", result)
	}
}

func TestFileToolExecutorPathEscape(t *testing.T) {
	dir := t.TempDir()
	e := NewFileToolExecutor(dir)

	// Absolute path must be rejected.
	_, err := e.Execute(context.Background(), ToolUse{
		Name:  "read_file",
		Input: map[string]any{"path": "/etc/passwd"},
	})
	if err == nil {
		t.Error("absolute path must be rejected")
	}

	// Path escaping via .. must be rejected.
	_, err = e.Execute(context.Background(), ToolUse{
		Name:  "read_file",
		Input: map[string]any{"path": "../secret.txt"},
	})
	if err == nil {
		t.Error("path escaping via .. must be rejected")
	}
}

func TestFileToolExecutorMissingPath(t *testing.T) {
	dir := t.TempDir()
	e := NewFileToolExecutor(dir)

	_, err := e.Execute(context.Background(), ToolUse{
		Name:  "read_file",
		Input: map[string]any{},
	})
	if err == nil {
		t.Error("missing path must error")
	}
}

func TestCommandToolExecutorRun(t *testing.T) {
	dir := t.TempDir()
	e := NewCommandToolExecutor(dir, 5*time.Second, 1024)

	result, err := e.Execute(context.Background(), ToolUse{
		Name:  "run_command",
		Input: map[string]any{"command": "echo hello"},
	})
	if err != nil {
		t.Fatalf("run_command: %v", err)
	}
	if !strings.Contains(result, "hello") {
		t.Errorf("result = %q, want 'hello'", result)
	}
}

func TestCommandToolExecutorTimeout(t *testing.T) {
	dir := t.TempDir()
	e := NewCommandToolExecutor(dir, 100*time.Millisecond, 1024)

	_, err := e.Execute(context.Background(), ToolUse{
		Name:  "run_command",
		Input: map[string]any{"command": "sleep 1"},
	})
	if err == nil {
		t.Error("timeout must error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Errorf("error = %v, want 'timed out'", err)
	}
}

func TestCommandToolExecutorNonZeroExit(t *testing.T) {
	dir := t.TempDir()
	e := NewCommandToolExecutor(dir, 5*time.Second, 1024)

	_, err := e.Execute(context.Background(), ToolUse{
		Name:  "run_command",
		Input: map[string]any{"command": "exit 1"},
	})
	if err == nil {
		t.Error("non-zero exit must error")
	}
}

func TestCommandToolExecutorOutputCap(t *testing.T) {
	dir := t.TempDir()
	e := NewCommandToolExecutor(dir, 5*time.Second, 50)

	// Generate output larger than the cap.
	result, err := e.Execute(context.Background(), ToolUse{
		Name:  "run_command",
		Input: map[string]any{"command": "seq 1 1000"},
	})
	if err != nil {
		t.Fatalf("run_command: %v", err)
	}
	if len(result) > 100 { // cap + truncation marker
		t.Errorf("output not capped: len = %d", len(result))
	}
	if !strings.Contains(result, "truncated") {
		t.Errorf("result = %q, want 'truncated' marker", result)
	}
}

func TestToolDefinitions(t *testing.T) {
	defs := ToolDefinitions()
	if len(defs) != 4 {
		t.Errorf("ToolDefinitions = %d, want 4", len(defs))
	}

	names := make(map[string]bool)
	for _, d := range defs {
		names[d.Name] = true
		if d.Description == "" {
			t.Errorf("tool %s has no description", d.Name)
		}
		if d.InputSchema == nil {
			t.Errorf("tool %s has no input schema", d.Name)
		}
	}

	want := []string{"read_file", "write_file", "list_dir", "run_command"}
	for _, w := range want {
		if !names[w] {
			t.Errorf("missing tool definition: %s", w)
		}
	}
}

func TestToolUseFromContentBlock(t *testing.T) {
	block := map[string]any{
		"type":  "tool_use",
		"id":    "toolu_123",
		"name":  "read_file",
		"input": map[string]any{"path": "test.txt"},
	}
	tu, ok := ToolUseFromContentBlock(block)
	if !ok {
		t.Fatal("ToolUseFromContentBlock returned false")
	}
	if tu.ID != "toolu_123" {
		t.Errorf("ID = %q, want 'toolu_123'", tu.ID)
	}
	if tu.Name != "read_file" {
		t.Errorf("Name = %q, want 'read_file'", tu.Name)
	}
	if tu.Input["path"] != "test.txt" {
		t.Errorf("Input = %v, want path=test.txt", tu.Input)
	}

	// Non-tool_use block returns false.
	textBlock := map[string]any{"type": "text", "text": "hello"}
	_, ok = ToolUseFromContentBlock(textBlock)
	if ok {
		t.Error("text block must return false")
	}
}

func TestToolResultBlock(t *testing.T) {
	tr := ToolResult{
		Type:      "tool_result",
		ToolUseID: "toolu_123",
		Content:   "file content",
	}
	block := ToolResultBlock(tr)
	if block["type"] != "tool_result" {
		t.Errorf("type = %v, want 'tool_result'", block["type"])
	}
	if block["tool_use_id"] != "toolu_123" {
		t.Errorf("tool_use_id = %v, want 'toolu_123'", block["tool_use_id"])
	}
	if block["content"] != "file content" {
		t.Errorf("content = %v, want 'file content'", block["content"])
	}
	if _, hasErr := block["is_error"]; hasErr {
		t.Error("is_error must not be present when false")
	}

	// Error result includes is_error.
	trErr := ToolResult{
		Type:      "tool_result",
		ToolUseID: "toolu_456",
		Content:   "error message",
		IsError:   true,
	}
	blockErr := ToolResultBlock(trErr)
	if blockErr["is_error"] != true {
		t.Errorf("is_error = %v, want true", blockErr["is_error"])
	}
}
