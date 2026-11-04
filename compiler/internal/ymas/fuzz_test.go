package ymas

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ymge/internal/bym"
)

// FuzzParseAssemble checks that the .ymas front end never panics and that any
// program it assembles survives an encode/decode/encode cycle. Run with:
//
//	go test ./internal/ymas -fuzz=FuzzParseAssemble -fuzztime=30s
func FuzzParseAssemble(f *testing.F) {
	seeds, _ := filepath.Glob("../../../examples/*.ymas")
	for _, path := range seeds {
		if data, err := os.ReadFile(path); err == nil {
			f.Add(data)
		}
	}
	f.Add([]byte(".format 1\n.bpm 120\n.ticks_per_beat 4\n.channels 1\nstart:\n  wait 1\n  end\n"))
	f.Add([]byte(".format 1\n"))

	f.Fuzz(func(t *testing.T, src []byte) {
		prog, err := Parse(src)
		if err != nil {
			return
		}
		file, err := Assemble(prog)
		if err != nil {
			return
		}
		data, err := file.Encode()
		if err != nil {
			t.Fatalf("Assemble accepted a program that Encode rejects: %v", err)
		}

		decoded, err := bym.Decode(data)
		if err != nil {
			t.Fatalf("Encode produced an image Decode rejects: %v", err)
		}
		again, err := decoded.Encode()
		if err != nil {
			t.Fatalf("re-Encode failed: %v", err)
		}
		if !bytes.Equal(data, again) {
			t.Fatalf("encode/decode round-trip changed the image")
		}
	})
}
