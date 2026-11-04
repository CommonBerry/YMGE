package ymgl

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ymge/internal/ymas"
)

const simpleSong = `metadata {
  bpm: 120
  ticks_per_beat: 4
}

instruments {
  bass: { style: "heavy_bass" }
}

track main {
  ch1 { instrument: bass, notes: "C2 - - ." }
}

play {
  run: main
}
`

func compile(t *testing.T, src string) []byte {
	t.Helper()
	out, err := Compile([]byte(src))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	return out
}

func compileCode(t *testing.T, src string) string {
	t.Helper()
	_, err := Compile([]byte(src))
	if err == nil {
		t.Fatalf("Compile succeeded, want error")
	}
	var diag *Error
	if !errors.As(err, &diag) {
		t.Fatalf("error type %T (%v), want *ymgl.Error", err, err)
	}
	return diag.Code
}

func TestLex(t *testing.T) {
	tokens, err := Lex([]byte("// leading\nmetadata { title: \"a\\\"b\", bpm: 0x78 }"))
	if err != nil {
		t.Fatalf("Lex: %v", err)
	}
	want := []struct {
		kind Kind
		text string
	}{
		{TokWord, "metadata"},
		{TokLBrace, "{"},
		{TokWord, "title"},
		{TokColon, ":"},
		{TokString, `a"b`},
		{TokComma, ","},
		{TokWord, "bpm"},
		{TokColon, ":"},
		{TokWord, "0x78"},
		{TokRBrace, "}"},
		{TokEOF, ""},
	}
	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(tokens), len(want))
	}
	for i, w := range want {
		if tokens[i].Kind != w.kind || tokens[i].Text != w.text {
			t.Errorf("token %d = %v %q, want %v %q", i, tokens[i].Kind, tokens[i].Text, w.kind, w.text)
		}
	}
}

func TestLexErrors(t *testing.T) {
	for _, src := range []string{
		"@",
		`"unterminated`,
		`"bad \q escape"`,
		"// ok\n /",
	} {
		if _, err := Lex([]byte(src)); err == nil {
			t.Errorf("Lex(%q) succeeded, want error", src)
		}
	}
}

func TestParseTimeline(t *testing.T) {
	events, length, err := parseTimeline("C2 - - . | E4", Position{Line: 1, Col: 1})
	if err != nil {
		t.Fatalf("parseTimeline: %v", err)
	}
	if length != 5 {
		t.Fatalf("length = %d, want 5", length)
	}
	if len(events) != 3 {
		t.Fatalf("got %d events, want 3", len(events))
	}
	if events[0].Tick != 0 || events[0].Rest {
		t.Errorf("event 0 = %+v, want note at tick 0", events[0])
	}
	if events[1].Tick != 3 || !events[1].Rest {
		t.Errorf("event 1 = %+v, want rest at tick 3", events[1])
	}
	if events[2].Tick != 4 || events[2].Rest {
		t.Errorf("event 2 = %+v, want note at tick 4", events[2])
	}
}

func TestParseTimelineEmpty(t *testing.T) {
	events, length, err := parseTimeline(" |  | ", Position{Line: 1, Col: 1})
	if err != nil {
		t.Fatalf("parseTimeline: %v", err)
	}
	if length != 0 || len(events) != 0 {
		t.Fatalf("events=%v length=%d, want empty timeline", events, length)
	}
}

func TestParseTimelineErrors(t *testing.T) {
	for _, src := range []string{"H2", "G#6", "C-1", "C10"} {
		if _, _, err := parseTimeline(src, Position{Line: 1, Col: 1}); err == nil {
			t.Errorf("parseTimeline(%q) succeeded, want error", src)
		}
	}
}

func TestCompileSimple(t *testing.T) {
	out := string(compile(t, simpleSong))
	for _, want := range []string{
		".format 1\n",
		".bpm 120\n",
		".ticks_per_beat 4\n",
		".loop off\n",
		".channels 1\n",
		".entry main\n",
		"main:\n",
		"  ch 1\n",
		"  ins bass\n",
		"  note C2\n",
		"  wait 3\n",
		"  rest\n",
		"  wait 1\n",
		"end\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n---\n%s", want, out)
		}
	}
	if strings.Contains(out, ".loop_point") {
		t.Errorf("unexpected .loop_point in non-looping song\n%s", out)
	}
}

func TestCompileDeduplicatesIdenticalStyles(t *testing.T) {
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments {
  first: { style: "heavy_bass" }
  alias: { style: "heavy_bass" }
}
track main {
  ch1 { instrument: first, notes: "C2" }
  ch2 { instrument: alias, notes: "E2" }
}
play { run: main }
`
	out := string(compile(t, src))
	if got := strings.Count(out, ".preset "); got != 1 {
		t.Fatalf("emitted %d presets, want one deduplicated preset\n%s", got, out)
	}
	if !strings.Contains(out, "ins first") {
		t.Fatalf("canonical preset reference missing\n%s", out)
	}
	if strings.Contains(out, "ins alias") {
		t.Fatalf("duplicate alias emitted as a preset reference\n%s", out)
	}
}

func TestCompileExplicitPreset(t *testing.T) {
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments {
  custom: {
    algo: 0, fb: 2, pan: 3, ams: 1, pms: 2,
    op1: { dt: 0, mul: 1, tl: 40, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op2: { dt: 0, mul: 2, tl: 28, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op3: { dt: 0, mul: 3, tl: 16, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 },
    op4: { dt: 0, mul: 1, tl: 0, ar: 31, d1r: 8, d2r: 4, sl: 3, rr: 8, ssg: 0 }
  }
}
track main { ch1 { instrument: custom, notes: "A4 - - -" } }
play { run: main }
`
	asm := compile(t, src)
	if !strings.Contains(string(asm), ".preset custom {") {
		t.Fatalf("explicit preset missing from emitted .ymas\n%s", asm)
	}
	prog, err := ymas.Parse(asm)
	if err != nil {
		t.Fatalf("explicit preset output does not parse: %v", err)
	}
	if _, err := ymas.Assemble(prog); err != nil {
		t.Fatalf("explicit preset output does not assemble: %v", err)
	}
}

func TestExplicitPresetErrors(t *testing.T) {
	base := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { %s } }
track main { ch1 { instrument: x, notes: "A4" } }
play { run: main }
`
	for _, test := range []struct {
		name string
		body string
		code string
	}{
		{"style mixed with patch", `style: "pad", algo: 0`, "E_SYNTAX"},
		{"missing operators", `algo: 0, fb: 0`, "E_SYNTAX"},
		{"operator field range", `algo: 0, fb: 0, op1: { dt: 8, mul: 1, tl: 0, ar: 1, d1r: 1, d2r: 1, sl: 1, rr: 1, ssg: 0 }, op2: { dt: 0, mul: 1, tl: 0, ar: 1, d1r: 1, d2r: 1, sl: 1, rr: 1, ssg: 0 }, op3: { dt: 0, mul: 1, tl: 0, ar: 1, d1r: 1, d2r: 1, sl: 1, rr: 1, ssg: 0 }, op4: { dt: 0, mul: 1, tl: 0, ar: 1, d1r: 1, d2r: 1, sl: 1, rr: 1, ssg: 0 }`, "E_RANGE"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := compileCode(t, fmt.Sprintf(base, test.body)); got != test.code {
				t.Fatalf("code = %s, want %s", got, test.code)
			}
		})
	}
}

func TestCompileDemoGolden(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "demo.ymgl"))
	if err != nil {
		t.Fatalf("read demo: %v", err)
	}
	got, err := Compile(src)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "demo.ymas"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("demo.ymas mismatch\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestCompileDemoAssembles(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "demo.ymgl"))
	if err != nil {
		t.Fatalf("read demo: %v", err)
	}
	asm, err := Compile(src)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	prog, err := ymas.Parse(asm)
	if err != nil {
		t.Fatalf("generated .ymas does not parse: %v\n%s", err, asm)
	}
	file, err := ymas.Assemble(prog)
	if err != nil {
		t.Fatalf("generated .ymas does not assemble: %v\n%s", err, asm)
	}
	data, err := file.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if len(data) < 36 || string(data[:4]) != "BYM1" {
		t.Fatalf("encoded file has no BYM1 header: % x", data[:min(len(data), 8)])
	}
}

func TestPresetShowcaseAssembles(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "preset-showcase.ymgl"))
	if err != nil {
		t.Fatalf("read preset showcase: %v", err)
	}
	asm, err := Compile(src)
	if err != nil {
		t.Fatalf("compile preset showcase: %v", err)
	}
	if got := strings.Count(string(asm), ".preset "); got != 9 {
		t.Fatalf("showcase contains %d preset blocks, want 9", got)
	}
	prog, err := ymas.Parse(asm)
	if err != nil {
		t.Fatalf("showcase .ymas does not parse: %v", err)
	}
	if _, err := ymas.Assemble(prog); err != nil {
		t.Fatalf("showcase .ymas does not assemble: %v", err)
	}
}

func TestXenonsRuinsAssembles(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "examples", "the-xenons-ruins.ymgl"))
	if err != nil {
		t.Fatalf("read main theme: %v", err)
	}
	asm, err := Compile(src)
	if err != nil {
		t.Fatalf("compile main theme: %v", err)
	}
	for _, want := range []string{".bpm 138", ".loop on", ".loop_point theme", ".channels 6"} {
		if !strings.Contains(string(asm), want) {
			t.Errorf("main theme .ymas missing %q", want)
		}
	}
	prog, err := ymas.Parse(asm)
	if err != nil {
		t.Fatalf("main theme .ymas does not parse: %v", err)
	}
	file, err := ymas.Assemble(prog)
	if err != nil {
		t.Fatalf("main theme .ymas does not assemble: %v", err)
	}
	data, err := file.Encode()
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if len(data) < 36 || string(data[:4]) != "BYM1" {
		t.Fatalf("encoded main theme has no BYM1 header: % x", data[:min(len(data), 8)])
	}
}

func TestLoopOnlyTrack(t *testing.T) {
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments { bass: { style: "heavy_bass" } }
track drums { ch6 { instrument: bass, notes: "C2" } }
play { loop: drums }
`
	out := string(compile(t, src))
	for _, want := range []string{
		".loop on\n",
		".entry drums\n",
		"drums:\n",
		"  ch 6\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, ".loop_point") {
		t.Errorf("loop to entry should omit .loop_point\n%s", out)
	}
}

func TestLoopTargetAppended(t *testing.T) {
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments { bass: { style: "heavy_bass" } }
track main { ch1 { instrument: bass, notes: "C2" } }
track drums { ch6 { instrument: bass, notes: "C2" } }
play { run: main, loop: drums }
`
	out := string(compile(t, src))
	for _, want := range []string{
		".loop on\n",
		".loop_point drums\n",
		".entry main\n",
		"main:\n",
		"drums:\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\n%s", want, out)
		}
	}
	if strings.Index(out, "main:") > strings.Index(out, "drums:") {
		t.Errorf("run track must precede the appended loop track\n%s", out)
	}
}

func TestRunTwiceSuffixesLabels(t *testing.T) {
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments { bass: { style: "heavy_bass" } }
track main { ch1 { instrument: bass, notes: "C2" } }
play { run: main, run: main }
`
	out := string(compile(t, src))
	if !strings.Contains(out, "main_2:\n") {
		t.Errorf("second run should get a unique label\n%s", out)
	}
	if strings.Contains(out, ".loop_point") {
		t.Errorf("unexpected .loop_point\n%s", out)
	}
}

func TestWaitSplit(t *testing.T) {
	notes := "C2 " + strings.Repeat("- ", 130)
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments { bass: { style: "heavy_bass" } }
track main { ch1 { instrument: bass, notes: "` + notes + `" } }
play { run: main }
`
	out := string(compile(t, src))
	if !strings.Contains(out, "  wait 126\n") || !strings.Contains(out, "  wait 5\n") {
		t.Errorf("long gap must be split into waits of at most 126 ticks\n%s", out)
	}
}

func TestChannelWithSpace(t *testing.T) {
	src := `metadata { bpm: 120, ticks_per_beat: 4 }
instruments { bass: { style: "heavy_bass" } }
track main { ch 1 { instrument: bass, notes: "C2" } }
play { run: main }
`
	out := string(compile(t, src))
	if !strings.Contains(out, "  ch 1\n") {
		t.Errorf("`ch 1` should be accepted\n%s", out)
	}
}

func TestDeterministic(t *testing.T) {
	first := compile(t, simpleSong)
	second := compile(t, simpleSong)
	if !bytes.Equal(first, second) {
		t.Fatalf("Compile is not deterministic")
	}
}

func TestCompileErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		code string
	}{
		{
			"unknown style",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "nope" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_UNKNOWN_STYLE",
		},
		{
			"unknown track",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: missing }
`,
			"E_UNKNOWN_TRACK",
		},
		{
			"unknown loop track",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t, loop: missing }
`,
			"E_UNKNOWN_TRACK",
		},
		{
			"timeline length mismatch",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t {
  ch1 { instrument: x, notes: "C2 -" }
  ch2 { instrument: x, notes: "C2" }
}
play { run: t }
`,
			"E_TIMELINE_LENGTH",
		},
		{
			"empty timeline",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "|" } }
play { run: t }
`,
			"E_TIMELINE_LENGTH",
		},
		{
			"note out of range",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "G#6" } }
play { run: t }
`,
			"E_NOTE_RANGE",
		},
		{
			"channel out of range",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch7 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_CHANNEL",
		},
		{
			"duplicate track",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
track t { ch2 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"duplicate channel",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t {
  ch1 { instrument: x, notes: "C2" }
  ch1 { instrument: x, notes: "C2" }
}
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"missing bpm",
			`metadata { ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"bpm out of range",
			`metadata { bpm: 0, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_RANGE",
		},
		{
			"ticks per beat out of range",
			`metadata { bpm: 120, ticks_per_beat: 256 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_RANGE",
		},
		{
			"missing instruments",
			`metadata { bpm: 120, ticks_per_beat: 4 }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"missing play",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
`,
			"E_SYNTAX",
		},
		{
			"empty play",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { }
`,
			"E_SYNTAX",
		},
		{
			"loop not last",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { loop: t, run: t }
`,
			"E_SYNTAX",
		},
		{
			"duplicate loop",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t, loop: t, loop: t }
`,
			"E_SYNTAX",
		},
		{
			"unknown instrument in channel",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: y, notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"missing instrument field",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"missing notes field",
			`metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"duplicate metadata block",
			`metadata { bpm: 120, ticks_per_beat: 4 }
metadata { bpm: 120, ticks_per_beat: 4 }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"unknown block",
			`metadata { bpm: 120, ticks_per_beat: 4 }
bogus { }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { run: t }
`,
			"E_SYNTAX",
		},
		{
			"loop flag without run",
			`metadata { bpm: 120, ticks_per_beat: 4, loop: true }
instruments { x: { style: "heavy_bass" } }
track t { ch1 { instrument: x, notes: "C2" } }
play { }
`,
			"E_SYNTAX",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := compileCode(t, test.src); got != test.code {
				t.Errorf("error code = %s, want %s", got, test.code)
			}
		})
	}
}
