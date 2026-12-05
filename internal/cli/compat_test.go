package cli

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/SkalaSkalolaz/llama-runner/internal/config"
)

// fakeModel writes a minimal GGUF v3 header with the given pre-tokenizer.
func fakeModel(t *testing.T, pre string) string {
	t.Helper()
	str := func(s string) []byte {
		b := binary.LittleEndian.AppendUint64(nil, uint64(len(s)))
		return append(b, s...)
	}
	var b []byte
	b = append(b, "GGUF"...)
	b = binary.LittleEndian.AppendUint32(b, 3)
	b = binary.LittleEndian.AppendUint64(b, 0) // tensors
	b = binary.LittleEndian.AppendUint64(b, 1) // kv count
	b = append(b, str("tokenizer.ggml.pre")...)
	b = binary.LittleEndian.AppendUint32(b, 8) // STRING
	b = append(b, str(pre)...)
	p := filepath.Join(t.TempDir(), "model.gguf")
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestModelCompatArgs(t *testing.T) {
	qwen4 := fakeModel(t, "qwen4")
	qwen35 := fakeModel(t, "qwen35")
	cases := []struct {
		name   string
		model  string
		userKV []string
		want   []string
	}{
		{"qwen4 → fallback", qwen4, nil,
			[]string{"--override-kv", "tokenizer.ggml.pre=str:qwen35"}},
		{"qwen35 untouched", qwen35, nil, nil},
		{"missing file untouched", "/no/such/model.gguf", nil, nil},
		{"user pre wins", qwen4, []string{"tokenizer.ggml.pre=str:qwen4"},
			[]string{"--override-kv", "tokenizer.ggml.pre=str:qwen4"}},
		{"user other key coexists", qwen4, []string{"general.name=str:x"},
			[]string{"--override-kv", "general.name=str:x",
				"--override-kv", "tokenizer.ggml.pre=str:qwen35"}},
	}
	for _, c := range cases {
		got := modelCompatArgs(c.model, c.userKV)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestBuildServerArgs_Qwen4Override(t *testing.T) {
	model := fakeModel(t, "qwen4")
	other := fakeModel(t, "qwen35") // та же сборка аргументов, но без fallback
	cfg := &config.Config{Host: "127.0.0.1", Port: "8080", Tools: "all",
		CtxSize: "8192", BatchSize: "512", UbatchSize: "128",
		FlashAttn: "auto", Parallel: "1"}
	args := BuildServerArgs(cfg, ServerPaths{Model: model})
	n := len(args)
	if n < 2 || args[n-2] != "--override-kv" || args[n-1] != "tokenizer.ggml.pre=str:qwen35" {
		t.Fatalf("override not appended last: %v", args)
	}
	base := BuildServerArgs(cfg, ServerPaths{Model: other})
	if len(base) < 2 {
		t.Fatalf("baseline too short: %v", base)
	}
	// args[0:2] — это "-m <путь>"; файлы разные, поэтому сравнивается
	// всё ПОСЛЕ них: ни один другой аргумент не должен измениться.
	if !reflect.DeepEqual(args[2:n-2], base[2:]) {
		t.Errorf("args after -m changed:\n%v\n%v", args[2:n-2], base[2:])
	}
}

func TestBuildServerArgs_UserOverrideKV(t *testing.T) {
	model := fakeModel(t, "qwen4")
	cfg := &config.Config{Host: "h", Port: "1", Tools: "all",
		CtxSize: "1", BatchSize: "1", UbatchSize: "1",
		FlashAttn: "auto", Parallel: "1",
		OverrideKV: []string{"tokenizer.ggml.pre=str:qwen4"}}
	joined := strings.Join(BuildServerArgs(cfg, ServerPaths{Model: model}), " ")
	if strings.Count(joined, "tokenizer.ggml.pre=") != 1 {
		t.Errorf("auto override duplicated the user's: %s", joined)
	}
	if !strings.Contains(joined, "tokenizer.ggml.pre=str:qwen4") {
		t.Errorf("user value lost: %s", joined)
	}
}
