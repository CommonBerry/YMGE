package ymgl

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"ymge/internal/ymas"
)

// repoRoot resolves the repository root from compiler/internal/ymgl.
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// compileToBym runs the full .ymgl -> .ymas -> .bym chain in memory.
func compileToBym(t *testing.T, src []byte) []byte {
	t.Helper()
	asm, err := Compile(src)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	prog, err := ymas.Parse(asm)
	if err != nil {
		t.Fatalf("Parse .ymas: %v\n%s", err, asm)
	}
	file, err := ymas.Assemble(prog)
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	data, err := file.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return data
}

// TestGoldenChain pins the complete text-to-bytecode chain for every example.
// The PCM side of the same goldens is checked by bym_golden_test (C++).
//
// Regenerate after an intentional format/compiler change with:
//
//	scripts/update-goldens.sh
func TestGoldenChain(t *testing.T) {
	root := repoRoot(t)
	goldenDir := filepath.Join(root, "tests", "golden")

	examples, err := filepath.Glob(filepath.Join(root, "examples", "*.ymgl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(examples) == 0 {
		t.Fatal("no .ymgl examples found")
	}
	sort.Strings(examples)

	for _, path := range examples {
		name := strings.TrimSuffix(filepath.Base(path), ".ymgl")
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got := compileToBym(t, src)

		goldenPath := filepath.Join(goldenDir, name+".bym")
		want, err := os.ReadFile(goldenPath)
		if err != nil {
			t.Fatalf("%s: missing golden %s (run scripts/update-goldens.sh)",
				name, goldenPath)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: .bym differs from golden (got %d bytes, want %d)",
				name, len(got), len(want))
		}
	}

	// A golden without a source example would silently rot; flag it.
	goldens, err := filepath.Glob(filepath.Join(goldenDir, "*.bym"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range goldens {
		name := strings.TrimSuffix(filepath.Base(path), ".bym")
		source := filepath.Join(root, "examples", name+".ymgl")
		if _, err := os.Stat(source); err != nil {
			t.Errorf("golden %s has no examples/%s.ymgl", path, name)
		}
	}
}
