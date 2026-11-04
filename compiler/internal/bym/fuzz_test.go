package bym

import (
	"os"
	"path/filepath"
	"testing"
)

// FuzzDecode checks that the bytecode decoder never panics and that anything
// it accepts can be encoded and disassembled again. Run with:
//
//	go test ./internal/bym -fuzz=FuzzDecode -fuzztime=30s
func FuzzDecode(f *testing.F) {
	seeds, _ := filepath.Glob("../ymas/testdata/*.bym")
	for _, path := range seeds {
		if data, err := os.ReadFile(path); err == nil {
			f.Add(data)
		}
	}
	f.Add([]byte("BYM1"))
	f.Add(make([]byte, HeaderSize))

	f.Fuzz(func(t *testing.T, data []byte) {
		file, err := Decode(data)
		if err != nil {
			return
		}

		if _, err := file.Encode(); err != nil {
			t.Fatalf("Decode accepted an image that Encode rejects: %v", err)
		}

		text, err := Disassemble(data)
		if err != nil {
			t.Fatalf("Disassemble failed on a decoded image: %v", err)
		}
		if text == "" {
			t.Fatal("Disassemble returned empty output")
		}
	})
}
