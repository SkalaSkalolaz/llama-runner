// Package agent adapts the launcher to a concrete coding frontend (OpenCode
// or Claude Code): how to start it interactively and how to run one headless
// plan step. Everything frontend-specific lives here so app/orchestrator
// stay agent-agnostic.
package agent

import (
	"github.com/SkalaSkalolaz/llama-runner/internal/agentkind"
	"github.com/SkalaSkalolaz/llama-runner/internal/config"
	"github.com/SkalaSkalolaz/llama-runner/internal/proc"
)

// Kind names the coding frontend. Aliased from agentkind so cli and agent
// agree on the type without an import cycle.
type Kind = agentkind.Kind

const (
	KindOpenCode = agentkind.KindOpenCode
	KindClaude   = agentkind.KindClaude
)

// ParseKind normalises a user-supplied kind; empty means the default.
func ParseKind(s string) (Kind, error) { return agentkind.ParseKind(s) }

// DefaultBin is the executable name of a kind.
func DefaultBin(k Kind) string { return agentkind.DefaultBin(k) }

// Launch is everything the caller needs to spawn the agent. Bin is NOT
// resolved through PATH here — the caller owns runner.LookPath.
type Launch struct {
	Bin           string
	Args          []string
	Env           []string
	Dir           string
	NeedsTTY      bool   // interactive TUI requires a terminal
	HeadlessGroup bool   // safe to Setpgid: kill children on timeout
	ConfigPath    string // generated config, for -v (opencode only)
	Cleanup       func() // removes the generated config, if any
}

// InteractiveInput describes a TUI session.
type InteractiveInput struct {
	Cfg           *config.Config
	Home          string
	BaseURL       string // the PROXY address
	WorkDir       string
	MCP           []proc.MCPServerEntry
	MCPConfigPath string // claude only
	BaseEnv       []string
}

// StepInput describes one headless plan step.
type StepInput struct {
	Cfg     *config.Config // already shaped by stepConfig
	Home    string
	BaseURL string // the DIRECT llama-server URL, changes on every swap
	WorkDir string
	Prompt  string
	Alias   string
	BaseEnv []string
}

// Agent is the frontend contract.
type Agent interface {
	Kind() Kind
	Interactive(InteractiveInput) (Launch, error)
	Step(StepInput) (Launch, error)
}

// New builds the implementation for kind.
func New(k Kind) Agent {
	if k == KindClaude {
		return claudeAgent{}
	}
	return openCodeAgent{}
}

// binName falls back to the kind default when nothing was configured.
func binName(cfg *config.Config, k Kind) string {
	if cfg != nil && cfg.ClaudeBin != "" {
		return cfg.ClaudeBin
	}
	return DefaultBin(k)
}
