package zdeflate

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

// Generate returns the deterministic test input for a vector: kind selects random
// bytes, word text with repetition, long runs, or a mixture of all three.
func Generate(kind string, size int, seed uint64) []byte {
	r := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	words := []string{"font", "Katagami", "Sans", "Mono", "--font-", "var(", ")", ";", "\n", "  ", "@font-face{", "unicode-range:U+", "0", "1", "2", "a", "b", "c", "{", "}", "\"", ":", ",", "woff2"}
	out := make([]byte, 0, size)
	for len(out) < size {
		mode := kind
		if kind == "mix" {
			mode = []string{"random", "text", "runs"}[r.IntN(3)]
		}
		switch mode {
		case "random":
			n := 1 + r.IntN(4096)
			for i := 0; i < n; i++ {
				out = append(out, byte(r.Uint32()))
			}
		case "text":
			n := 1 + r.IntN(512)
			for i := 0; i < n; i++ {
				out = append(out, words[r.IntN(len(words))]...)
			}
			if len(out) > 300 && r.IntN(4) == 0 {
				start := r.IntN(len(out) - 258)
				out = append(out, out[start:start+3+r.IntN(255)]...)
			}
		case "runs":
			out = append(out, bytes.Repeat([]byte{byte(r.IntN(4))}, 1+r.IntN(2000))...)
		}
	}
	return out[:size]
}

type vector struct {
	Kind   string `json:"kind"`
	Size   int    `json:"size"`
	Seed   uint64 `json:"seed"`
	Level  int    `json:"level"`
	Sha256 string `json:"sha256"`
	Length int    `json:"length"`
}

// TestDeflateMatchesZlib checks Deflate against raw deflate streams that CPython's
// zlib 1.3.1 produced for the same generated inputs (testdata/vectors.json, frozen
// from python3 -m gzip [--best] with the 10-byte header and 8-byte trailer removed).
func TestDeflateMatchesZlib(t *testing.T) {
	data, err := os.ReadFile("testdata/vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []vector
	if err := json.Unmarshal(data, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) < 50 {
		t.Fatalf("only %d vectors", len(vectors))
	}
	for _, v := range vectors {
		in := Generate(v.Kind, v.Size, v.Seed)
		out := Deflate(in, v.Level)
		sum := sha256.Sum256(out)
		if hex.EncodeToString(sum[:]) != v.Sha256 || len(out) != v.Length {
			t.Errorf("%s/%d/%d level %d: got %d bytes %x", v.Kind, v.Size, v.Seed, v.Level, len(out), sum)
		}
		round, err := io.ReadAll(flate.NewReader(bytes.NewReader(out)))
		if err != nil || !bytes.Equal(round, in) {
			t.Errorf("%s/%d/%d level %d does not inflate to its input", v.Kind, v.Size, v.Seed, v.Level)
		}
	}
}
