package ymgl

import (
	"os"
	"path/filepath"
	"testing"

	"ymge/internal/ymas"
)

// FuzzCompile checks that the .ymgl front end never panics and that every
// successful compile emits .ymas that the assembler accepts. Run with:
//
//	go test ./internal/ymgl -fuzz=FuzzCompile -fuzztime=30s
func FuzzCompile(f *testing.F) {
	seeds, _ := filepath.Glob("../../../examples/*.ymgl")
	for _, path := range seeds {
		if data, err := os.ReadFile(path); err == nil {
			f.Add(data)
		}
	}
	f.Add([]byte("metadata { bpm: 120 }\n"))
	f.Add([]byte("track main { ch1 { instrument: bass, notes: \"C4 - - -\" } }\n"))

	f.Fuzz(func(t *testing.T, src []byte) {
		asm, err := Compile(src)
		if err != nil {
			return
		}

		prog, err := ymas.Parse(asm)
		if err != nil {
			t.Fatalf("Compile emitted .ymas the parser rejects: %v\n%s", err, asm)
		}
		file, err := ymas.Assemble(prog)
		if err != nil {
			t.Fatalf("Compile emitted .ymas the assembler rejects: %v\n%s", err, asm)
		}
		if _, err := file.Encode(); err != nil {
			t.Fatalf("assembled output does not encode: %v", err)
		}
	})
}
