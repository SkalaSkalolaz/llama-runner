package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestParseFlags_WarnsOnExtraArgsWithoutLeakingThem(t *testing.T) {
	var buf bytes.Buffer
	cfg, err := ParseFlags([]string{"-config", "", "export", "xapp-secret"}, &buf)
	if err != nil {
		t.Fatal(err)
	}
	if cfg == nil {
		t.Fatal("cfg = nil")
	}
	if buf.Len() == 0 {
		t.Error("нет предупреждения о лишних аргументах")
	}
	if strings.Contains(buf.String(), "xapp-secret") {
		t.Error("значения лишних аргументов печатать нельзя")
	}
}
