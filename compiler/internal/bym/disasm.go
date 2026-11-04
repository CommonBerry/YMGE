package bym

import (
	"encoding/binary"
	"fmt"
	"strings"

	"ymge/internal/notes"
)

// UnpackPreset expands a 32-byte preset image into its register fields.
func UnpackPreset(blob []byte) Preset {
	var p Preset
	for i := 0; i < 4; i++ {
		p.Ops[i] = Operator{
			DT:  blob[i] >> 4,
			MUL: blob[i] & 0x0F,
			TL:  blob[4+i],
			AR:  blob[8+i],
			D1R: blob[12+i],
			D2R: blob[16+i],
			SL:  blob[20+i] >> 4,
			RR:  blob[20+i] & 0x0F,
			SSG: blob[24+i] & 0x0F,
		}
	}
	p.FB = blob[28] >> 3
	p.Algo = blob[28] & 0x07
	p.Pan = blob[29] >> 6
	p.AMS = (blob[29] >> 4) & 0x03
	p.PMS = blob[29] & 0x07
	return p
}

// Decode validates a BYM1 image and returns it as an in-memory File. Entry and
// LoopPoint are relative to the start of Code, matching File.Encode.
func Decode(data []byte) (*File, error) {
	if len(data) < HeaderSize {
		return nil, fmt.Errorf("file is shorter than the %d-byte header", HeaderSize)
	}
	if string(data[0:4]) != Magic {
		return nil, fmt.Errorf("bad magic")
	}
	if data[4] != Version {
		return nil, fmt.Errorf("unsupported version %d", data[4])
	}

	flags := data[5]
	if flags & ^byte(FlagLoop) != 0 {
		return nil, fmt.Errorf("unknown flag bits 0x%02X", flags)
	}
	if data[11] != 0 {
		return nil, fmt.Errorf("reserved header byte must be zero")
	}

	channels := data[6]
	ticksPerBeat := data[7]
	bpm := binary.LittleEndian.Uint16(data[8:10])
	presetCount := int(data[10])
	loopOffset := binary.LittleEndian.Uint32(data[12:16])
	entryOffset := binary.LittleEndian.Uint32(data[16:20])
	codeOffset := binary.LittleEndian.Uint32(data[20:24])
	codeSize := binary.LittleEndian.Uint32(data[24:28])
	presetOffset := binary.LittleEndian.Uint32(data[28:32])
	fileSize := binary.LittleEndian.Uint32(data[32:36])

	if channels < 1 || channels > 6 {
		return nil, fmt.Errorf("channel count must be 1..6, got %d", channels)
	}
	if ticksPerBeat == 0 {
		return nil, fmt.Errorf("ticks_per_beat must be 1..255")
	}
	if bpm == 0 {
		return nil, fmt.Errorf("bpm must be 1..65535")
	}
	if presetCount > MaxPresets {
		return nil, fmt.Errorf("preset count %d exceeds %d", presetCount, MaxPresets)
	}
	if int(fileSize) != len(data) {
		return nil, fmt.Errorf("file_size is %d but the buffer has %d bytes", fileSize, len(data))
	}
	if fileSize > MaxFileSize {
		return nil, fmt.Errorf("file exceeds the %d-byte limit", MaxFileSize)
	}
	if presetOffset != HeaderSize {
		return nil, fmt.Errorf("preset section must start at offset %d", HeaderSize)
	}

	expectedCode := HeaderSize + PresetSize*presetCount
	if int(codeOffset) != expectedCode {
		return nil, fmt.Errorf("code offset is %d, want %d", codeOffset, expectedCode)
	}
	if codeSize == 0 {
		return nil, fmt.Errorf("code stream is empty")
	}
	if codeSize > MaxCodeSize {
		return nil, fmt.Errorf("code stream exceeds the %d-byte limit", MaxCodeSize)
	}
	if int(codeOffset)+int(codeSize) != len(data) {
		return nil, fmt.Errorf("code_size does not match the end of the file")
	}

	codeEnd := codeOffset + codeSize
	if entryOffset < codeOffset || entryOffset >= codeEnd {
		return nil, fmt.Errorf("entry offset is outside the code stream")
	}

	loop := flags&FlagLoop != 0
	if loop {
		if loopOffset < codeOffset || loopOffset >= codeEnd {
			return nil, fmt.Errorf("loop offset is outside the code stream")
		}
	} else if loopOffset != 0 {
		return nil, fmt.Errorf("loop offset must be zero when the loop flag is clear")
	}

	presets := make([]Preset, presetCount)
	for i := 0; i < presetCount; i++ {
		start := HeaderSize + i*PresetSize
		presets[i] = UnpackPreset(data[start : start+PresetSize])
	}

	code := append([]byte(nil), data[codeOffset:]...)
	file := &File{
		BPM:          bpm,
		TicksPerBeat: ticksPerBeat,
		Channels:     channels,
		Loop:         loop,
		Presets:      presets,
		Code:         code,
		Entry:        int(entryOffset - codeOffset),
	}
	if loop {
		file.LoopPoint = int(loopOffset - codeOffset)
	}

	if err := file.validate(); err != nil {
		return nil, err
	}
	return file, nil
}

// Disassemble converts a BYM1 image into readable, reassemblable .ymas source.
func Disassemble(data []byte) (string, error) {
	file, err := Decode(data)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "; bymdump: .bym -> .ymas\n")
	fmt.Fprintf(&b, "; file_size %d, code_offset %d, code_size %d\n",
		len(data), HeaderSize+PresetSize*len(file.Presets), len(file.Code))
	b.WriteString(".format 1\n")
	fmt.Fprintf(&b, ".bpm %d\n", file.BPM)
	fmt.Fprintf(&b, ".ticks_per_beat %d\n", file.TicksPerBeat)
	if file.Loop {
		b.WriteString(".loop on\n")
	} else {
		b.WriteString(".loop off\n")
	}

	entryLabel := "start"
	loopLabel := "loop"
	switch {
	case file.Loop && file.LoopPoint == file.Entry:
		fmt.Fprintf(&b, ".loop_point %s\n", entryLabel)
	case file.Loop:
		fmt.Fprintf(&b, ".loop_point %s\n", loopLabel)
	}
	fmt.Fprintf(&b, ".entry %s\n", entryLabel)
	fmt.Fprintf(&b, ".channels %d\n\n", file.Channels)

	for i, preset := range file.Presets {
		writePreset(&b, fmt.Sprintf("preset%d", i), preset)
	}

	labels := map[int][]string{file.Entry: {entryLabel}}
	if file.Loop && file.LoopPoint != file.Entry {
		labels[file.LoopPoint] = append(labels[file.LoopPoint], loopLabel)
	}

	code := file.Code
	for pc := 0; pc < len(code); {
		for _, label := range labels[pc] {
			fmt.Fprintf(&b, "%s:\n", label)
		}

		op := code[pc]
		var text string
		step := 1

		switch {
		case op == OpRest:
			text = "rest"
		case op >= OpChannel1 && op <= OpChannel6:
			text = fmt.Sprintf("ch %d", int(op-OpChannel1)+1)
		case op == OpPreset:
			text = fmt.Sprintf("ins preset%d", code[pc+1])
			step = 2
		case op == OpVolume:
			text = fmt.Sprintf("vol %d", code[pc+1])
			step = 2
		case op == OpRawWrite:
			reg := binary.LittleEndian.Uint16(code[pc+1 : pc+3])
			text = fmt.Sprintf("reg 0x%03X, 0x%02X", reg, code[pc+3])
			step = 4
		case op >= OpNoteFirst && op <= OpNoteLast:
			text = "note " + notes.Name(op)
		case op >= OpWaitFirst && op <= OpWaitLast:
			text = fmt.Sprintf("wait %d", int(op-OpWaitFirst)+1)
		case op == OpEnd:
			text = "end"
		default:
			return "", fmt.Errorf("reserved opcode 0x%02X at offset %d", op, pc)
		}

		fmt.Fprintf(&b, "  %-22s ; 0x%04X\n", text, pc)
		pc += step
	}

	return b.String(), nil
}

func writePreset(b *strings.Builder, name string, p Preset) {
	fmt.Fprintf(b, ".preset %s {\n", name)
	fmt.Fprintf(b, "  algo %d\n", p.Algo)
	fmt.Fprintf(b, "  fb %d\n", p.FB)
	fmt.Fprintf(b, "  pan %d\n", p.Pan)
	fmt.Fprintf(b, "  ams %d\n", p.AMS)
	fmt.Fprintf(b, "  pms %d\n", p.PMS)
	for i, op := range p.Ops {
		fmt.Fprintf(b, "  op%d { dt %d, mul %d, tl %d, ar %d, d1r %d, d2r %d, sl %d, rr %d, ssg %d }\n",
			i+1, op.DT, op.MUL, op.TL, op.AR, op.D1R, op.D2R, op.SL, op.RR, op.SSG)
	}
	b.WriteString("}\n\n")
}
