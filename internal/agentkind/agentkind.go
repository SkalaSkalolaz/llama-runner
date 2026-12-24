// Package agentkind names the coding frontend (OpenCode or Claude Code).
// It lives apart from internal/agent so internal/cli can resolve the kind
// without importing agent — agent imports cli, and that would be a cycle.
package agentkind

import (
	"strings"

	"github.com/SkalaSkalolaz/llama-runner/internal/i18n"
)

// Kind names the coding frontend.
type Kind string

const (
	KindOpenCode Kind = "opencode"
	KindClaude   Kind = "claude"
)

// ParseKind normalises a user-supplied kind; empty means the default.
func ParseKind(s string) (Kind, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", string(KindOpenCode):
		return KindOpenCode, nil
	case string(KindClaude):
		return KindClaude, nil
	}
	return "", i18n.Errorv(i18n.MsgErrAgentBad, s)
}

// DefaultBin is the executable name of a kind.
func DefaultBin(k Kind) string {
	if k == KindClaude {
		return "claude"
	}
	return "opencode"
}
