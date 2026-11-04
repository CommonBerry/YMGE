package bym

import (
	"encoding/binary"
	"strings"
	"testing"
)

func testPreset() Preset {
	return Preset{
		Algo: 5,
		FB:   3,
		Pan:  2,
		AMS:  1,
		PMS:  6,
		Ops: [4]Operator{
			{DT: 1, MUL: 2, TL: 3, AR: 4, D1R: 5, D2R: 6, SL: 7, RR: 8, SSG: 9},
			{DT: 2, MUL: 3, TL: 4, AR: 5, D1R: 6, D2R: 7, SL: 8, RR: 9, SSG: 10},
			{DT: 3, MUL: 4, TL: 5, AR: 6, D1R: 7, D2R: 8, SL: 9, RR: 10, SSG: 11},
			{DT: 4, MUL: 5, TL: 6, AR: 7, D1R: 8, D2R: 9, SL: 10, RR: 11, SSG: 12},
		},
	}
}

func TestPresetPack(t *testing.T) {
	got := testPreset().Pack()
	want := [PresetSize]byte{
		0x12, 0x23, 0x34, 0x45,
		3, 4, 5, 6,
		4, 5, 6, 7,
		5, 6, 7, 8,
		6, 7, 8, 9,
		0x78, 0x89, 0x9A, 0xAB,
		9, 10, 11, 12,
		0x1D, 0x96, 0x00, 0x00,
	}
	if got != want {
		t.Fatalf("Pack() = % X, want % X", got, want)
	}
}

func testFile() File {
	return File{
		BPM:          120,
		TicksPerBeat: 4,
		Channels:     1,
		Presets:      []Preset{testPreset()},
		Code:         []byte{0x01, 0x07, 0x00, 0x49, 0x84, 0x00, 0x84, 0x49, 0x84, 0xFF},
		Entry:        0,
	}
}

func TestEncodeHeader(t *testing.T) {
	data, err := testFile().Encode()
	if err != nil {
		t.Fatal(err)
	}
	if string(data[0:4]) != Magic {
		t.Fatalf("magic = %q, want %q", data[0:4], Magic)
	}
	packed := testPreset().Pack()
	checks := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"version", uint32(data[4]), Version},
		{"flags", uint32(data[5]), 0},
		{"channels", uint32(data[6]), 1},
		{"ticks", uint32(data[7]), 4},
		{"bpm", uint32(binary.LittleEndian.Uint16(data[8:10])), 120},
		{"presets", uint32(data[10]), 1},
		{"reserved", uint32(data[11]), 0},
		{"loop_offset", binary.LittleEndian.Uint32(data[12:16]), 0},
		{"entry_offset", binary.LittleEndian.Uint32(data[16:20]), 68},
		{"code_offset", binary.LittleEndian.Uint32(data[20:24]), 68},
		{"code_size", binary.LittleEndian.Uint32(data[24:28]), 10},
		{"preset_offset", binary.LittleEndian.Uint32(data[28:32]), 36},
		{"file_size", binary.LittleEndian.Uint32(data[32:36]), uint32(len(data))},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s = %d, want %d", check.name, check.got, check.want)
		}
	}
	if len(data) != 78 {
		t.Fatalf("file size = %d, want 78", len(data))
	}
	if got := data[36:68]; string(got) != string(packed[:]) {
		t.Errorf("preset table = % X, want % X", got, packed)
	}
	if got := data[68:]; string(got) != string(testFile().Code) {
		t.Errorf("code = % X, want % X", got, testFile().Code)
	}
}

// TestEncodeExplicitLittleEndian pins the on-disk byte order of every
// multi-byte header field. Reading the bytes directly (instead of through
// binary.LittleEndian) catches an accidental big-endian encoder.
func TestEncodeExplicitLittleEndian(t *testing.T) {
	code := make([]byte, 300)
	for i := range code {
		code[i] = 0x84 // wait 4
	}
	code[len(code)-1] = 0xFF

	file := File{
		BPM:          0x1234,
		TicksPerBeat: 7,
		Channels:     1,
		Code:         code,
		Entry:        0,
	}
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}

	// preset_offset = 36 (0x24), code_offset = 36 (0x24),
	// code_size = 300 (0x0000012C), file_size = 336 (0x00000150).
	checks := []struct {
		name string
		got  []byte
		want []byte
	}{
		{"bpm", data[8:10], []byte{0x34, 0x12}},
		{"preset_offset", data[28:32], []byte{0x24, 0x00, 0x00, 0x00}},
		{"code_offset", data[20:24], []byte{0x24, 0x00, 0x00, 0x00}},
		{"code_size", data[24:28], []byte{0x2C, 0x01, 0x00, 0x00}},
		{"file_size", data[32:36], []byte{0x50, 0x01, 0x00, 0x00}},
	}
	for _, check := range checks {
		if string(check.got) != string(check.want) {
			t.Errorf("%s = % X, want % X", check.name, check.got, check.want)
		}
	}

	decoded, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if decoded.BPM != 0x1234 {
		t.Errorf("decoded bpm = 0x%04X, want 0x1234", decoded.BPM)
	}
	if decoded.TicksPerBeat != 7 {
		t.Errorf("decoded ticks = %d, want 7", decoded.TicksPerBeat)
	}
}

func TestEncodeLoopOffset(t *testing.T) {
	file := testFile()
	file.Code = []byte{0x84, 0x00, 0x84, 0x49, 0x84, 0xFF}
	file.Loop = true
	file.LoopPoint = 3
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if flags := data[5]; flags != FlagLoop {
		t.Errorf("flags = 0x%02X, want 0x%02X", flags, FlagLoop)
	}
	want := uint32(68 + 3)
	if got := binary.LittleEndian.Uint32(data[12:16]); got != want {
		t.Errorf("loop_offset = %d, want %d", got, want)
	}
}

func TestEncodeNoPresets(t *testing.T) {
	file := File{BPM: 1, TicksPerBeat: 1, Channels: 1, Code: []byte{0xFF}}
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if got := binary.LittleEndian.Uint32(data[28:32]); got != 36 {
		t.Errorf("preset_offset = %d, want 36", got)
	}
	if got := binary.LittleEndian.Uint32(data[20:24]); got != 36 {
		t.Errorf("code_offset = %d, want 36", got)
	}
}

func TestEncodeValidation(t *testing.T) {
	valid := testFile()
	tests := []struct {
		name string
		edit func(*File)
		want string
	}{
		{"bpm", func(f *File) { f.BPM = 0 }, "bpm"},
		{"ticks", func(f *File) { f.TicksPerBeat = 0 }, "ticks_per_beat"},
		{"channels low", func(f *File) { f.Channels = 0 }, "channel count"},
		{"channels high", func(f *File) { f.Channels = 7 }, "channel count"},
		{"empty code", func(f *File) { f.Code = nil }, "empty"},
		{"no end", func(f *File) { f.Code = []byte{0x01} }, "0xFF"},
		{"end not final", func(f *File) { f.Code = []byte{0xFF, 0x01} }, "not final"},
		{"unknown opcode", func(f *File) { f.Code = []byte{0x09, 0xFF} }, "opcode"},
		{"truncated preset", func(f *File) { f.Code = []byte{0x07} }, "truncated"},
		{"preset out of range", func(f *File) {
			f.Presets = nil
			f.Code = []byte{0x07, 0x00, 0xFF}
		}, "preset id"},
		{"volume out of range", func(f *File) { f.Code = []byte{0x08, 0x80, 0xFF} }, "volume"},
		{"register out of range", func(f *File) { f.Code = []byte{0x0A, 0x00, 0x02, 0x00, 0xFF} }, "register"},
		{"entry mid-instruction", func(f *File) {
			f.Code = []byte{0x07, 0x00, 0xFF}
			f.Entry = 1
		}, "entry"},
		{"loop mid-instruction", func(f *File) {
			f.Code = []byte{0x07, 0x00, 0xFF}
			f.Loop = true
			f.LoopPoint = 1
		}, "loop"},
		{"too many presets", func(f *File) {
			f.Presets = make([]Preset, MaxPresets+1)
		}, "presets"},
	}
	for _, test := range tests {
		file := valid
		file.Presets = append([]Preset(nil), valid.Presets...)
		file.Code = append([]byte(nil), valid.Code...)
		test.edit(&file)
		_, err := file.Encode()
		if err == nil {
			t.Errorf("%s: Encode succeeded, want error", test.name)
			continue
		}
		if !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: error %q does not contain %q", test.name, err, test.want)
		}
	}
}
