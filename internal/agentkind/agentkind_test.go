package agentkind

import (
	"strings"
	"testing"
)

func TestParseKind(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    Kind
		wantErr bool
	}{
		{"empty means default", "", KindOpenCode, false},
		{"opencode", "opencode", KindOpenCode, false},
		{"case insensitive", "OpenCode", KindOpenCode, false},
		{"trimmed", "  opencode\t", KindOpenCode, false},
		{"claude", "claude", KindClaude, false},
		{"claude upper trimmed", "  CLAUDE  ", KindClaude, false},
		{"unknown", "claude-code", "", true},
		{"typo", "claud", "", true},
		{"garbage", "gpt", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseKind(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseKind(%q) = %q, want an error", tt.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseKind(%q): unexpected error %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("ParseKind(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// The offending value must reach the user: a bare "invalid agent" message
// leaves them guessing which of -agent/-claude/config produced it.
func TestParseKind_ErrorNamesTheValue(t *testing.T) {
	_, err := ParseKind("claude-code")
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "claude-code") {
		t.Errorf("error does not name the bad value: %v", err)
	}
}

func TestDefaultBin(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{KindOpenCode, "opencode"},
		{KindClaude, "claude"},
		{Kind(""), "opencode"},
		{Kind("weird"), "opencode"},
	}
	for _, tt := range tests {
		if got := DefaultBin(tt.kind); got != tt.want {
			t.Errorf("DefaultBin(%q) = %q, want %q", tt.kind, got, tt.want)
		}
	}
}
