// Package bym implements the single source of truth for the BYM1 bytecode
// format: preset packing, header layout and validation.
package bym

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	// Magic is the four-byte magic of the format.
	Magic = "BYM1"
	// Version is the only bytecode version known by this implementation.
	Version = 1
	// HeaderSize is the fixed size of the file header.
	HeaderSize = 36
	// PresetSize is the size of one packed FM preset.
	PresetSize = 32
	// MaxPresets is the highest number of presets a file may declare.
	MaxPresets = 64
	// MaxFileSize is the hard limit for a .bym file.
	MaxFileSize = 16 << 20
	// MaxCodeSize is the hard limit for the code stream.
	MaxCodeSize = 4 << 20
	// FlagLoop marks a looping file.
	FlagLoop = 0x01
)

// Opcodes of the BYM1 instruction set.
const (
	OpRest      = 0x00
	OpChannel1  = 0x01
	OpChannel6  = 0x06
	OpPreset    = 0x07
	OpVolume    = 0x08
	OpRawWrite  = 0x0A
	OpNoteFirst = 0x10
	OpNoteLast  = 0x7F
	OpWaitFirst = 0x81
	OpWaitLast  = 0xFE
	OpEnd       = 0xFF
)

// Operator holds the nine registers of one FM operator.
type Operator struct {
	DT  uint8
	MUL uint8
	TL  uint8
	AR  uint8
	D1R uint8
	D2R uint8
	SL  uint8
	RR  uint8
	SSG uint8
}

// Preset is one 32-byte FM patch, stored as raw register images.
type Preset struct {
	Algo uint8
	FB   uint8
	Pan  uint8
	AMS  uint8
	PMS  uint8
	Ops  [4]Operator
}

// Pack serialises the preset as a structure-of-arrays blob. The field order
// is frozen by docs/FORMAT.md section 5.
func (p Preset) Pack() [PresetSize]byte {
	var out [PresetSize]byte
	for i, op := range p.Ops {
		out[i] = op.DT<<4 | op.MUL
		out[4+i] = op.TL
		out[8+i] = op.AR
		out[12+i] = op.D1R
		out[16+i] = op.D2R
		out[20+i] = op.SL<<4 | op.RR
		out[24+i] = op.SSG & 0x0F
	}
	out[28] = p.FB<<3 | p.Algo
	out[29] = p.Pan<<6 | p.AMS<<4 | p.PMS
	return out
}

// File is a complete, validated-in-memory BYM image.
//
// Entry and LoopPoint are offsets relative to the start of Code. The encoder
// turn them into absolute file offsets.
type File struct {
	BPM          uint16
	TicksPerBeat uint8
	Channels     uint8
	Loop         bool
	Presets      []Preset
	Code         []byte
	Entry        int
	LoopPoint    int
}

// Encode validates the file and returns its BYM1 representation.
func (f File) Encode() ([]byte, error) {
	if err := f.validate(); err != nil {
		return nil, err
	}

	codeOffset := HeaderSize + PresetSize*len(f.Presets)
	fileSize := codeOffset + len(f.Code)
	out := make([]byte, fileSize)

	copy(out[0:4], Magic)
	out[4] = Version
	if f.Loop {
		out[5] = FlagLoop
	}
	out[6] = f.Channels
	out[7] = f.TicksPerBeat
	binary.LittleEndian.PutUint16(out[8:10], f.BPM)
	out[10] = uint8(len(f.Presets))
	out[11] = 0
	if f.Loop {
		binary.LittleEndian.PutUint32(out[12:16], uint32(codeOffset+f.LoopPoint))
	}
	binary.LittleEndian.PutUint32(out[16:20], uint32(codeOffset+f.Entry))
	binary.LittleEndian.PutUint32(out[20:24], uint32(codeOffset))
	binary.LittleEndian.PutUint32(out[24:28], uint32(len(f.Code)))
	binary.LittleEndian.PutUint32(out[28:32], HeaderSize)
	binary.LittleEndian.PutUint32(out[32:36], uint32(fileSize))

	for i, preset := range f.Presets {
		blob := preset.Pack()
		copy(out[HeaderSize+i*PresetSize:], blob[:])
	}
	copy(out[codeOffset:], f.Code)
	return out, nil
}

func (f File) validate() error {
	if f.BPM == 0 {
		return errors.New("bpm must be 1..65535")
	}
	if f.TicksPerBeat == 0 {
		return errors.New("ticks_per_beat must be 1..255")
	}
	if f.Channels < 1 || f.Channels > 6 {
		return errors.New("channel count must be 1..6")
	}
	if len(f.Presets) > MaxPresets {
		return fmt.Errorf("too many presets: %d (max %d)", len(f.Presets), MaxPresets)
	}
	if len(f.Code) == 0 {
		return errors.New("code stream is empty")
	}
	if len(f.Code) > MaxCodeSize {
		return fmt.Errorf("code stream too large: %d (max %d)", len(f.Code), MaxCodeSize)
	}

	boundaries, err := scanCode(f.Code, len(f.Presets))
	if err != nil {
		return err
	}
	if f.Entry < 0 || f.Entry >= len(f.Code) || !boundaries[f.Entry] {
		return fmt.Errorf("entry offset %d is not an instruction boundary", f.Entry)
	}
	if f.Loop {
		if f.LoopPoint < 0 || f.LoopPoint >= len(f.Code) || !boundaries[f.LoopPoint] {
			return fmt.Errorf("loop offset %d is not an instruction boundary", f.LoopPoint)
		}
	}

	fileSize := HeaderSize + PresetSize*len(f.Presets) + len(f.Code)
	if fileSize > MaxFileSize {
		return fmt.Errorf("file too large: %d (max %d)", fileSize, MaxFileSize)
	}
	return nil
}

// scanCode walks the instruction stream and returns the set of valid
// instruction boundaries. It also enforces operand completeness and the final
// 0xFF terminator.
func scanCode(code []byte, presetCount int) ([]bool, error) {
	boundaries := make([]bool, len(code)+1)
	for pc := 0; pc < len(code); {
		boundaries[pc] = true
		op := code[pc]
		step := 1
		switch {
		case op == OpRest,
			op >= OpChannel1 && op <= OpChannel6,
			op >= OpNoteFirst && op <= OpNoteLast:
			step = 1
		case op == OpPreset, op == OpVolume:
			step = 2
			if pc+step > len(code) {
				return nil, fmt.Errorf("truncated operand for opcode 0x%02X at offset %d", op, pc)
			}
			arg := code[pc+1]
			if op == OpPreset && int(arg) >= presetCount {
				return nil, fmt.Errorf("preset id %d at offset %d is out of range", arg, pc)
			}
			if op == OpVolume && arg > 127 {
				return nil, fmt.Errorf("volume %d at offset %d is out of range", arg, pc)
			}
		case op == OpRawWrite:
			step = 4
			if pc+step > len(code) {
				return nil, fmt.Errorf("truncated operand for opcode 0x%02X at offset %d", op, pc)
			}
			reg := int(binary.LittleEndian.Uint16(code[pc+1 : pc+3]))
			if reg > 0x1FF {
				return nil, fmt.Errorf("register 0x%03X at offset %d is out of range", reg, pc)
			}
		case op >= OpWaitFirst && op <= OpWaitLast:
			step = 1
		case op == OpEnd:
			if pc+1 != len(code) {
				return nil, fmt.Errorf("end opcode at offset %d is not final", pc)
			}
			boundaries[len(code)] = true
			return boundaries, nil
		default:
			return nil, fmt.Errorf("unknown or reserved opcode 0x%02X at offset %d", op, pc)
		}
		pc += step
	}
	return nil, errors.New("code stream does not end with 0xFF")
}
