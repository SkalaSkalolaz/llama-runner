package gguf

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

type kvEntry struct {
	key string
	typ uint32
	val []byte
}

func encCount(n uint64, wide bool) []byte {
	if wide {
		return binary.LittleEndian.AppendUint64(nil, n)
	}
	return binary.LittleEndian.AppendUint32(nil, uint32(n))
}

func encStr(s string, wide bool) []byte {
	return append(encCount(uint64(len(s)), wide), s...)
}

func encF32Array(xs []float32, wide bool) []byte {
	b := binary.LittleEndian.AppendUint32(nil, 6) // elem type FLOAT32
	b = append(b, encCount(uint64(len(xs)), wide)...)
	for _, x := range xs {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(x))
	}
	return b
}

func encStrArray(ss []string, wide bool) []byte {
	b := binary.LittleEndian.AppendUint32(nil, 8) // elem type STRING
	b = append(b, encCount(uint64(len(ss)), wide)...)
	for _, s := range ss {
		b = append(b, encStr(s, wide)...)
	}
	return b
}

func buildGGUF(ver uint32, kvs ...kvEntry) []byte {
	wide := ver >= 2
	b := append([]byte("GGUF"), binary.LittleEndian.AppendUint32(nil, ver)...)
	b = append(b, encCount(0, wide)...)                // tensor_count
	b = append(b, encCount(uint64(len(kvs)), wide)...) // kv_count
	for _, e := range kvs {
		b = append(b, encStr(e.key, wide)...)
		b = binary.LittleEndian.AppendUint32(b, e.typ)
		b = append(b, e.val...)
	}
	return b
}

func writeGGUF(t *testing.T, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "model.gguf")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMetadataString_Versions(t *testing.T) {
	for _, ver := range []uint32{1, 2, 3} {
		wide := ver >= 2
		data := buildGGUF(ver,
			kvEntry{"general.architecture", 8, encStr("qwen3moe", wide)},
			kvEntry{"tokenizer.ggml.scores", 9, encF32Array([]float32{1, 2, 3}, wide)},
			kvEntry{"tokenizer.ggml.pre", 8, encStr("qwen4", wide)},
			kvEntry{"tokenizer.ggml.tokens", 9, encStrArray([]string{"a", "b"}, wide)},
		)
		if got := MetadataString(writeGGUF(t, data), "tokenizer.ggml.pre"); got != "qwen4" {
			t.Errorf("v%d: got %q, want qwen4", ver, got)
		}
	}
}

func TestMetadataString_KeyAfterStringArray(t *testing.T) {
	data := buildGGUF(3,
		kvEntry{"tokenizer.ggml.tokens", 9, encStrArray([]string{"a", "b", "c"}, true)},
		kvEntry{"tokenizer.ggml.pre", 8, encStr("qwen4", true)},
	)
	if got := MetadataString(writeGGUF(t, data), "tokenizer.ggml.pre"); got != "qwen4" {
		t.Errorf("got %q, want qwen4 (string array must be skipped)", got)
	}
}

func TestMetadataString_Degrades(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"absent key", buildGGUF(3, kvEntry{"general.architecture", 8, encStr("llama", true)})},
		{"not gguf", []byte("hello world, definitely not a model")},
		{"truncated", buildGGUF(3, kvEntry{"tokenizer.ggml.pre", 8, encStr("qwen4", true)})[:12]},
		{"key not a string", buildGGUF(3, kvEntry{"tokenizer.ggml.pre", 4, binary.LittleEndian.AppendUint32(nil, 7)})},
	}
	for _, c := range cases {
		if got := MetadataString(writeGGUF(t, c.data), "tokenizer.ggml.pre"); got != "" {
			t.Errorf("%s: got %q, want empty", c.name, got)
		}
	}
	if got := MetadataString(filepath.Join(t.TempDir(), "missing.gguf"), "tokenizer.ggml.pre"); got != "" {
		t.Errorf("missing file: got %q, want empty", got)
	}
}
