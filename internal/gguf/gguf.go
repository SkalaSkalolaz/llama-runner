// Package gguf reads string metadata from GGUF model headers.
//
// One responsibility: answer "what does this model file declare?" for
// launch-time decisions (currently the pre-tokenizer compatibility check in
// internal/cli). Only the header is walked, and only until the requested key
// is found — the large tokens/scores/merges arrays are skipped, never parsed.
//
// Every failure (missing file, not GGUF, unsupported version, truncated
// header, absent key) returns "": callers must treat unknown as "do nothing",
// never as a reason to fail a launch.
package gguf

import (
	"encoding/binary"
	"io"
	"os"
)

const (
	maxKV     = 4096    // header walk bound on a corrupt file
	maxString = 1 << 20 // single string allocation bound

	typeString = 8
	typeArray  = 9
)

// fixedSize is the byte width of every fixed-size GGUF value type
// (0=UINT8 … 12=FLOAT64). STRING and ARRAY are variable-size.
var fixedSize = map[uint32]int64{
	0: 1, 1: 1,
	2: 2, 3: 2,
	4: 4, 5: 4, 6: 4,
	7:  1,
	10: 8, 11: 8, 12: 8,
}

// MetadataString returns the string value of key from the GGUF header at
// path. Supports GGUF versions 1–3. Returns "" on any problem, or when the
// key is absent or not a string.
func MetadataString(path, key string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	return headerString(f, key)
}

func headerString(f *os.File, key string) string {
	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil || string(magic[:]) != "GGUF" {
		return ""
	}
	ver, ok := readU32(f)
	if !ok || ver < 1 || ver > 3 {
		return ""
	}
	wide := ver >= 2                      // v1: uint32 counts/lengths; v2/v3: uint64
	if _, ok := readCount(f, wide); !ok { // tensor_count
		return ""
	}
	nkv, ok := readCount(f, wide)
	if !ok {
		return ""
	}
	if nkv > maxKV {
		nkv = maxKV
	}
	for i := uint64(0); i < nkv; i++ {
		k, ok := readStr(f, wide)
		if !ok {
			return ""
		}
		t, ok := readU32(f)
		if !ok {
			return ""
		}
		if k == key && t == typeString {
			v, _ := readStr(f, wide)
			return v
		}
		if !skipValue(f, t, wide) {
			return ""
		}
	}
	return ""
}

func readU32(f *os.File) (uint32, bool) {
	var b [4]byte
	if _, err := io.ReadFull(f, b[:]); err != nil {
		return 0, false
	}
	return binary.LittleEndian.Uint32(b[:]), true
}

func readCount(f *os.File, wide bool) (uint64, bool) {
	if !wide {
		v, ok := readU32(f)
		return uint64(v), ok
	}
	var b [8]byte
	if _, err := io.ReadFull(f, b[:]); err != nil {
		return 0, false
	}
	return binary.LittleEndian.Uint64(b[:]), true
}

func readStr(f *os.File, wide bool) (string, bool) {
	n, ok := readCount(f, wide)
	if !ok || n > maxString {
		return "", false
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(f, b); err != nil {
		return "", false
	}
	return string(b), true
}

// skipValue advances past one value of type t without materialising it.
// Fixed-size arrays are seeked over; string/nested arrays are walked.
func skipValue(f *os.File, t uint32, wide bool) bool {
	if t == typeString {
		_, ok := readStr(f, wide)
		return ok
	}
	if sz, ok := fixedSize[t]; ok {
		_, err := f.Seek(sz, io.SeekCurrent)
		return err == nil
	}
	if t != typeArray {
		return false
	}
	et, ok := readU32(f)
	if !ok {
		return false
	}
	n, ok := readCount(f, wide)
	if !ok {
		return false
	}
	if sz, fixed := fixedSize[et]; fixed {
		_, err := f.Seek(int64(n)*sz, io.SeekCurrent)
		return err == nil
	}
	for i := uint64(0); i < n; i++ {
		if !skipValue(f, et, wide) {
			return false
		}
	}
	return true
}
