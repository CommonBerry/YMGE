package bym_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"ymge/internal/bym"
	"ymge/internal/ymas"
	"ymge/internal/ymgl"
)

func assemble(t *testing.T, src []byte) []byte {
	t.Helper()
	prog, err := ymas.Parse(src)
	if err != nil {
		t.Fatalf("Parse: %v", err)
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

func roundTrip(t *testing.T, name string, data []byte) {
	t.Helper()
	src, err := bym.Disassemble(data)
	if err != nil {
		t.Fatalf("%s: Disassemble: %v", name, err)
	}
	got := assemble(t, []byte(src))
	if !bytes.Equal(got, data) {
		t.Errorf("%s: round-trip is not byte-identical\n--- .ymas ---\n%s", name, src)
	}
}

func TestRoundTripGoldens(t *testing.T) {
	matches, err := filepath.Glob("../ymas/testdata/*.bym")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no .bym goldens found")
	}
	for _, path := range matches {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(t, path, data)
	}
}

func TestRoundTripHandWrittenYmas(t *testing.T) {
	matches, err := filepath.Glob("../../../examples/*.ymas")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no .ymas examples found")
	}
	for _, path := range matches {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(t, path, assemble(t, src))
	}
}

func TestRoundTripCompiledYmgl(t *testing.T) {
	matches, err := filepath.Glob("../../../examples/*.ymgl")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 {
		t.Fatal("no .ymgl examples found")
	}
	for _, path := range matches {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		asm, err := ymgl.Compile(src)
		if err != nil {
			t.Fatalf("%s: Compile: %v", path, err)
		}
		roundTrip(t, path, assemble(t, asm))
	}
}

func TestDecodeRejectsBadImages(t *testing.T) {
	valid := assemble(t, []byte(`.format 1
.bpm 120
.ticks_per_beat 4
.channels 1
start:
  wait 1
  end
`))

	tests := []struct {
		name string
		edit func([]byte) []byte
	}{
		{"short", func(d []byte) []byte { return d[:bym.HeaderSize-1] }},
		{"magic", func(d []byte) []byte { d[0] = 'X'; return d }},
		{"version 0", func(d []byte) []byte { d[4] = 0; return d }},
		{"version 2", func(d []byte) []byte { d[4] = 2; return d }},
		{"version 255", func(d []byte) []byte { d[4] = 255; return d }},
		{"flags", func(d []byte) []byte { d[5] = 0x02; return d }},
		{"reserved", func(d []byte) []byte { d[11] = 1; return d }},
		{"size", func(d []byte) []byte { return d[:len(d)-1] }},
		{"truncated code", func(d []byte) []byte {
			d[24]--
			d[32]--
			return d[:len(d)-1]
		}},
		{"bad entry", func(d []byte) []byte { d[16] = 0; return d }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := append([]byte(nil), valid...)
			if _, err := bym.Decode(test.edit(data)); err == nil {
				t.Fatal("Decode succeeded, want error")
			}
		})
	}
}
