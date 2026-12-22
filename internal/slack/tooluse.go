package slack

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Tool definitions for the agent loop. Each tool has a name, description, and
// input schema. The model sees these in the /v1/messages request and can emit
// tool_use blocks to invoke them.

// ToolDefinition is one tool's schema sent to the model.
type ToolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

// ToolUse is one tool invocation the model requested.
type ToolUse struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

// ToolResult is the outcome of executing one tool_use.
type ToolResult struct {
	Type      string `json:"type"` // always "tool_result"
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
	IsError   bool   `json:"is_error,omitempty"`
}

// ToolExecutor executes one tool_use and returns the result.
type ToolExecutor interface {
	// Execute runs the tool and returns the result content (text) and error.
	Execute(ctx context.Context, toolUse ToolUse) (content string, err error)
}

// FileToolExecutor executes file operations (read, write, list) confined to
// a working directory.
type FileToolExecutor struct {
	workDir string
}

// NewFileToolExecutor builds a file executor confined to workDir.
func NewFileToolExecutor(workDir string) *FileToolExecutor {
	return &FileToolExecutor{workDir: workDir}
}

// Execute runs one file tool (read_file, write_file, list_dir).
func (e *FileToolExecutor) Execute(ctx context.Context, tu ToolUse) (string, error) {
	switch tu.Name {
	case "read_file":
		return e.readFile(ctx, tu.Input)
	case "write_file":
		return e.writeFile(ctx, tu.Input)
	case "list_dir":
		return e.listDir(ctx, tu.Input)
	default:
		return "", fmt.Errorf("unknown file tool: %s", tu.Name)
	}
}

// readFile reads a file's content.
func (e *FileToolExecutor) readFile(_ context.Context, input map[string]any) (string, error) {
	path, ok := input["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("read_file: path required")
	}
	abs, err := e.resolve(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "", fmt.Errorf("read_file: %w", err)
	}
	return string(data), nil
}

// writeFile writes content to a file.
func (e *FileToolExecutor) writeFile(_ context.Context, input map[string]any) (string, error) {
	path, ok := input["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("write_file: path required")
	}
	content, ok := input["content"].(string)
	if !ok {
		return "", fmt.Errorf("write_file: content required")
	}
	abs, err := e.resolve(path)
	if err != nil {
		return "", err
	}
	// Ensure the parent directory exists.
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return "", fmt.Errorf("write_file: mkdir: %w", err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("write_file: %w", err)
	}
	return fmt.Sprintf("wrote %d bytes to %s", len(content), path), nil
}

// listDir lists the entries of a directory.
func (e *FileToolExecutor) listDir(_ context.Context, input map[string]any) (string, error) {
	path, ok := input["path"].(string)
	if !ok || path == "" {
		path = "."
	}
	abs, err := e.resolve(path)
	if err != nil {
		return "", err
	}
	entries, err := os.ReadDir(abs)
	if err != nil {
		return "", fmt.Errorf("list_dir: %w", err)
	}
	var b strings.Builder
	for _, entry := range entries {
		suffix := ""
		if entry.IsDir() {
			suffix = "/"
		}
		b.WriteString(entry.Name() + suffix + "\n")
	}
	return b.String(), nil
}

// resolve resolves a path relative to workDir and ensures it stays inside.
func (e *FileToolExecutor) resolve(path string) (string, error) {
	// Reject absolute paths and paths that escape via ..
	if filepath.IsAbs(path) {
		return "", fmt.Errorf("path must be relative: %s", path)
	}
	abs := filepath.Join(e.workDir, path)
	// Clean and verify it's still under workDir.
	clean := filepath.Clean(abs)
	if !strings.HasPrefix(clean, filepath.Clean(e.workDir)) {
		return "", fmt.Errorf("path escapes workDir: %s", path)
	}
	return clean, nil
}

// CommandToolExecutor executes shell commands.
type CommandToolExecutor struct {
	workDir   string
	timeout   time.Duration
	maxOutput int
}

// NewCommandToolExecutor builds a command executor with a timeout and output cap.
func NewCommandToolExecutor(workDir string, timeout time.Duration, maxOutput int) *CommandToolExecutor {
	return &CommandToolExecutor{
		workDir:   workDir,
		timeout:   timeout,
		maxOutput: maxOutput,
	}
}

// Execute runs one command tool (run_command).
func (e *CommandToolExecutor) Execute(ctx context.Context, tu ToolUse) (string, error) {
	if tu.Name != "run_command" {
		return "", fmt.Errorf("unknown command tool: %s", tu.Name)
	}
	cmd, ok := tu.Input["command"].(string)
	if !ok || cmd == "" {
		return "", fmt.Errorf("run_command: command required")
	}
	return e.run(ctx, cmd)
}

// run executes a shell command with timeout and output cap.
func (e *CommandToolExecutor) run(ctx context.Context, command string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	c := exec.CommandContext(ctx, "sh", "-c", command)
	c.Dir = e.workDir

	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr

	err := c.Run()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("command timed out after %v", e.timeout)
		}
		// Command ran but exited non-zero: return stderr + stdout.
		out := stderr.String()
		if stdout.Len() > 0 {
			out += "\n" + stdout.String()
		}
		return out, fmt.Errorf("command failed: %w", err)
	}

	out := stdout.String()
	if stderr.Len() > 0 {
		out += "\n" + stderr.String()
	}
	// Cap the output.
	if e.maxOutput > 0 && len(out) > e.maxOutput {
		out = out[:e.maxOutput] + "\n... (truncated)"
	}
	return out, nil
}

// ToolDefinitions returns the schemas for the file and command tools.
func ToolDefinitions() []ToolDefinition {
	return []ToolDefinition{
		{
			Name:        "read_file",
			Description: "Read the content of a file. Path is relative to the working directory.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Relative path to the file to read",
					},
				},
				"required": []string{"path"},
			},
		},
		{
			Name:        "write_file",
			Description: "Write content to a file. Path is relative to the working directory. Creates parent directories if needed.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Relative path to the file to write",
					},
					"content": map[string]any{
						"type":        "string",
						"description": "Content to write",
					},
				},
				"required": []string{"path", "content"},
			},
		},
		{
			Name:        "list_dir",
			Description: "List the entries of a directory. Path is relative to the working directory.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"path": map[string]any{
						"type":        "string",
						"description": "Relative path to the directory (default: current directory)",
					},
				},
			},
		},
		{
			Name:        "run_command",
			Description: "Execute a shell command in the working directory. Returns stdout and stderr.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"command": map[string]any{
						"type":        "string",
						"description": "Shell command to execute",
					},
				},
				"required": []string{"command"},
			},
		},
	}
}

// ToolUseFromContentBlock extracts a ToolUse from an Anthropic content block
// of type "tool_use". Returns false if the block is not a tool_use.
func ToolUseFromContentBlock(block map[string]any) (ToolUse, bool) {
	t, _ := block["type"].(string)
	if t != "tool_use" {
		return ToolUse{}, false
	}
	id, _ := block["id"].(string)
	name, _ := block["name"].(string)
	input, _ := block["input"].(map[string]any)
	if input == nil {
		input = make(map[string]any)
	}
	return ToolUse{ID: id, Name: name, Input: input}, true
}

// ToolResultBlock converts a ToolResult to an Anthropic content block.
func ToolResultBlock(tr ToolResult) map[string]any {
	block := map[string]any{
		"type":        "tool_result",
		"tool_use_id": tr.ToolUseID,
		"content":     tr.Content,
	}
	if tr.IsError {
		block["is_error"] = true
	}
	return block
}
