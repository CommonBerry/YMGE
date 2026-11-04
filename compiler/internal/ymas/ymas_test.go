package ymas

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ymge/internal/bym"
)

const goodHeader = ".format 1\n.bpm 120\n.ticks_per_beat 4\n"

func presetBlock(name string) string {
	return fmt.Sprintf(`.preset %s {
  algo 0
  fb 0
  pan 3
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op4 { dt 0, mul 1, tl   0, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
}
`, name)
}

func assembleSource(t *testing.T, src string) (*bym.File, []byte) {
	t.Helper()
	prog, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	file, err := Assemble(prog)
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	data, err := file.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	return file, data
}

func sourceError(t *testing.T, src string) *Error {
	t.Helper()
	prog, err := Parse([]byte(src))
	if err == nil {
		_, err = Assemble(prog)
	}
	if err == nil {
		t.Fatal("source assembled successfully, want error")
	}
	var diag *Error
	if !errors.As(err, &diag) {
		t.Fatalf("error %v is not a *ymas.Error", err)
	}
	return diag
}

func TestExampleGoldens(t *testing.T) {
	tests := []struct {
		source string
		golden string
	}{
		{"../../../examples/hello.ymas", "testdata/hello.bym"},
		{"../../../examples/raw.ymas", "testdata/raw.bym"},
	}
	for _, test := range tests {
		src, err := os.ReadFile(test.source)
		if err != nil {
			t.Fatal(err)
		}
		prog, err := Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", test.source, err)
		}
		file, err := Assemble(prog)
		if err != nil {
			t.Fatalf("%s: %v", test.source, err)
		}
		got, err := file.Encode()
		if err != nil {
			t.Fatalf("%s: %v", test.source, err)
		}
		want, err := os.ReadFile(test.golden)
		if err != nil {
			t.Fatalf("%s: %v", test.golden, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s: encoded bytes differ from %s\ngot  % X\nwant % X", test.source, test.golden, got, want)
		}
	}
}

func TestInsByNameAndID(t *testing.T) {
	byName := goodHeader + presetBlock("lead") + "ch 1\nins lead\nnote A4\nend\n"
	byID := goodHeader + presetBlock("lead") + "ch 1\nins 0\nnote A4\nend\n"
	_, a := assembleSource(t, byName)
	_, b := assembleSource(t, byID)
	if !bytes.Equal(a, b) {
		t.Errorf("ins by name and ID differ:\nname % X\nid   % X", a, b)
	}
}

func TestPresetDefaults(t *testing.T) {
	src := goodHeader + `.preset bare {
  algo 0
  fb 0
  op1 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op2 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op3 { dt 0, mul 1, tl 127, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
  op4 { dt 0, mul 1, tl 0, ar 31, d1r 0, d2r 0, sl 0, rr 15, ssg 0 }
}
end
`
	file, _ := assembleSource(t, src)
	if len(file.Presets) != 1 {
		t.Fatalf("presets = %d, want 1", len(file.Presets))
	}
	preset := file.Presets[0]
	if preset.Pan != 3 || preset.AMS != 0 || preset.PMS != 0 {
		t.Errorf("defaults = pan %d ams %d pms %d, want 3 0 0", preset.Pan, preset.AMS, preset.PMS)
	}
}

func TestLabelsAndEntry(t *testing.T) {
	src := goodHeader + ".entry second\nfirst:\n  wait 1\nsecond:\n  wait 2\nend\n"
	file, data := assembleSource(t, src)
	if file.Entry != 1 {
		t.Errorf("entry = %d, want 1", file.Entry)
	}
	if want := []byte{0x81, 0x82, 0xFF}; !bytes.Equal(file.Code, want) {
		t.Errorf("code = % X, want % X", file.Code, want)
	}
	if len(data) == 0 {
		t.Fatal("empty file")
	}
}

func TestLoopDefaultsToEntry(t *testing.T) {
	src := goodHeader + ".loop on\n.entry second\nfirst:\n  wait 1\nsecond:\n  wait 2\nend\n"
	file, _ := assembleSource(t, src)
	if !file.Loop {
		t.Fatal("Loop = false, want true")
	}
	if file.LoopPoint != file.Entry {
		t.Errorf("loop point = %d, want entry %d", file.LoopPoint, file.Entry)
	}
}

func TestRegEncoding(t *testing.T) {
	src := goodHeader + presetBlock("lead") + "ch 1\nins lead\nreg 0x022, 0x08\nend\n"
	file, _ := assembleSource(t, src)
	want := []byte{0x01, 0x07, 0x00, 0x0A, 0x22, 0x00, 0x08, 0xFF}
	if !bytes.Equal(file.Code, want) {
		t.Errorf("code = % X, want % X", file.Code, want)
	}
}

func TestDeterminism(t *testing.T) {
	src, err := os.ReadFile("../../../examples/raw.ymas")
	if err != nil {
		t.Fatal(err)
	}
	prog, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	first, err := Assemble(prog)
	if err != nil {
		t.Fatal(err)
	}
	a, err := first.Encode()
	if err != nil {
		t.Fatal(err)
	}
	prog2, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Assemble(prog2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := second.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("assembly is not deterministic")
	}
}

func TestErrors(t *testing.T) {
	manyPresets := goodHeader
	for i := 0; i < 65; i++ {
		manyPresets += presetBlock(fmt.Sprintf("p%d", i))
	}

	silentPreset := strings.Replace(presetBlock("silent"), "tl   0", "tl 127", 1)

	tests := []struct {
		name string
		src  string
		code string
	}{
		{"empty", "", "E_MISSING_DIRECTIVE"},
		{"format order", ".bpm 120\n.ticks_per_beat 4\n", "E_DIRECTIVE_ORDER"},
		{"duplicate bpm", goodHeader + ".bpm 90\n", "E_DUPLICATE_DIRECTIVE"},
		{"missing bpm", ".format 1\n.ticks_per_beat 4\n", "E_MISSING_DIRECTIVE"},
		{"missing ticks", ".format 1\n.bpm 120\n", "E_MISSING_DIRECTIVE"},
		{"bad format version", ".format 2\n.bpm 120\n.ticks_per_beat 4\n", "E_RANGE"},
		{"channel range", goodHeader + "ch 7\nend\n", "E_CHANNEL"},
		{"channel exceeds declared", goodHeader + ".channels 1\nch 2\nend\n", "E_CHANNEL"},
		{"unknown preset id", goodHeader + "ch 1\nins 0\nend\n", "E_UNKNOWN_PRESET"},
		{"unknown preset name", goodHeader + "ch 1\nins nope\nend\n", "E_UNKNOWN_PRESET"},
		{"note without channel", goodHeader + "note A4\nend\n", "E_NO_CHANNEL"},
		{"note without preset", goodHeader + "ch 1\nnote A4\nend\n", "E_NO_PRESET"},
		{"rest without channel", goodHeader + "rest\nend\n", "E_NO_CHANNEL"},
		{"ins without channel", goodHeader + "ins 0\nend\n", "E_NO_CHANNEL"},
		{"vol without channel", goodHeader + "vol 10\nend\n", "E_NO_CHANNEL"},
		{"vol without preset", goodHeader + "ch 1\nvol 10\nend\n", "E_NO_PRESET"},
		{"note range", goodHeader + "note C7\nend\n", "E_NOTE_RANGE"},
		{"wait zero", goodHeader + "wait 0\nend\n", "E_RANGE"},
		{"wait too long", goodHeader + "wait 127\nend\n", "E_RANGE"},
		{"volume range", goodHeader + "ch 1\nvol 128\nend\n", "E_RANGE"},
		{"register range", goodHeader + "reg 0x200, 0\nend\n", "E_RANGE"},
		{"register value range", goodHeader + "reg 0, 0x100\nend\n", "E_RANGE"},
		{"end not last", goodHeader + "end\nch 1\nend\n", "E_END"},
		{"end missing", goodHeader + "ch 1\n", "E_END"},
		{"duplicate label", goodHeader + "start:\nstart:\nend\n", "E_DUPLICATE_LABEL"},
		{"label without instruction", goodHeader + "ch 1\nend\ntail:\n", "E_LABEL_TARGET"},
		{"unknown entry", goodHeader + ".entry nope\nch 1\nend\n", "E_UNKNOWN_LABEL"},
		{"unknown loop point", goodHeader + ".loop on\n.loop_point nope\nch 1\nend\n", "E_UNKNOWN_LABEL"},
		{"duplicate preset", goodHeader + presetBlock("lead") + presetBlock("lead") + "end\n", "E_DUPLICATE_PRESET"},
		{"preset limit", manyPresets + "end\n", "E_PRESET_LIMIT"},
		{"preset fields", goodHeader + ".preset x { algo 0 fb 0 }\nend\n", "E_SYNTAX"},
		{"preset range", goodHeader + strings.Replace(presetBlock("x"), "algo 0", "algo 8", 1) + "end\n", "E_RANGE"},
		{"silent preset", goodHeader + silentPreset + "end\n", "E_PRESET"},
		{"directive after code", goodHeader + "ch 1\n.bpm 90\nend\n", "E_DIRECTIVE_ORDER"},
		{"lexer", goodHeader + "ch 1\n@bad\nend\n", "E_LEX"},
		{"unknown mnemonic", goodHeader + "ch 1\nbogus\nend\n", "E_SYNTAX"},
		{"unknown directive", goodHeader + ".bogus 1\nend\n", "E_SYNTAX"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			diag := sourceError(t, test.src)
			if diag.Code != test.code {
				t.Errorf("code = %s, want %s (%v)", diag.Code, test.code, diag)
			}
			if diag.Pos.Line == 0 {
				t.Errorf("diagnostic has no line: %v", diag)
			}
		})
	}
}

func TestErrorFormat(t *testing.T) {
	diag := sourceError(t, goodHeader+"ch 7\nend\n")
	if got := diag.Error(); !strings.HasPrefix(got, "4:4: E_CHANNEL:") {
		t.Errorf("Error() = %q, want line:col prefix", got)
	}
}

func TestGoldenPathsExist(t *testing.T) {
	matches, err := filepath.Glob("testdata/*.bym")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("goldens = %v, want hello.bym and raw.bym", matches)
	}
}
