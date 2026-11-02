package ymas

import (
	"ymge/internal/bym"
)

type channelState struct {
	hasPreset bool
	presetID  uint8
}

// Assemble resolves labels, validates instruction state and builds the BYM
// file. It performs two passes: sizes/labels followed by emission.
func Assemble(prog *Program) (*bym.File, error) {
	if prog.Format != 1 {
		return nil, errAt(Position{}, "E_RANGE", "unsupported .ymas format version %d", prog.Format)
	}

	presetIDs := make(map[string]int, len(prog.Presets))
	for i, decl := range prog.Presets {
		presetIDs[decl.Name] = i
	}

	labels := make(map[string]int)
	labelPos := make(map[string]Position)
	offset := 0
	seenEnd := false

	for _, item := range prog.Items {
		if item.Label != "" {
			if _, ok := labels[item.Label]; ok {
				return nil, errAt(item.Pos, "E_DUPLICATE_LABEL", "label %q is declared more than once", item.Label)
			}
			labels[item.Label] = offset
			labelPos[item.Label] = item.Pos
			continue
		}
		if seenEnd {
			return nil, errAt(item.Pos, "E_END", "end must be the last instruction")
		}
		size, err := instSize(item.Inst)
		if err != nil {
			return nil, err
		}
		if item.Inst.Op == "end" {
			seenEnd = true
		}
		offset += size
	}
	if !seenEnd {
		pos := Position{}
		if len(prog.Items) > 0 {
			pos = prog.Items[len(prog.Items)-1].Pos
		}
		return nil, errAt(pos, "E_END", "missing end instruction")
	}
	for name, labelOffset := range labels {
		if labelOffset >= offset {
			return nil, errAt(labelPos[name], "E_LABEL_TARGET", "label %q has no instruction", name)
		}
	}

	code := make([]byte, 0, offset)
	var channels [6]channelState
	active := 0
	maxChannel := 0

	for _, item := range prog.Items {
		if item.Inst == nil {
			continue
		}
		inst := item.Inst
		switch inst.Op {
		case "ch":
			channel := int(inst.Arg)
			if prog.Channels != 0 && channel > int(prog.Channels) {
				return nil, errAt(inst.Pos, "E_CHANNEL", "channel %d exceeds .channels %d", channel, prog.Channels)
			}
			active = channel
			if channel > maxChannel {
				maxChannel = channel
			}
			code = append(code, byte(bym.OpChannel1+channel-1))

		case "ins":
			if active == 0 {
				return nil, errAt(inst.Pos, "E_NO_CHANNEL", "ins requires a selected channel")
			}
			id, err := resolvePreset(inst, presetIDs, len(prog.Presets))
			if err != nil {
				return nil, err
			}
			code = append(code, bym.OpPreset, byte(id))
			channels[active-1].hasPreset = true
			channels[active-1].presetID = uint8(id)

		case "vol":
			if active == 0 {
				return nil, errAt(inst.Pos, "E_NO_CHANNEL", "vol requires a selected channel")
			}
			if !channels[active-1].hasPreset {
				return nil, errAt(inst.Pos, "E_NO_PRESET", "vol requires a preset on the active channel")
			}
			code = append(code, bym.OpVolume, byte(inst.Arg))

		case "note":
			if active == 0 {
				return nil, errAt(inst.Pos, "E_NO_CHANNEL", "note requires a selected channel")
			}
			if !channels[active-1].hasPreset {
				return nil, errAt(inst.Pos, "E_NO_PRESET", "note requires a preset on the active channel")
			}
			code = append(code, inst.Note)

		case "rest":
			if active == 0 {
				return nil, errAt(inst.Pos, "E_NO_CHANNEL", "rest requires a selected channel")
			}
			code = append(code, bym.OpRest)

		case "wait":
			code = append(code, byte(bym.OpWaitFirst-1)+byte(inst.Arg))

		case "reg":
			reg := uint16(inst.Arg)
			code = append(code, bym.OpRawWrite, byte(reg), byte(reg>>8), byte(inst.Arg2))

		case "end":
			code = append(code, bym.OpEnd)

		default:
			return nil, errAt(inst.Pos, "E_SYNTAX", "unknown mnemonic %q", inst.Op)
		}
	}

	if len(code) > bym.MaxCodeSize {
		return nil, errAt(Position{}, "E_RANGE", "code stream too large: %d bytes (max %d)", len(code), bym.MaxCodeSize)
	}

	entry := 0
	if prog.Entry != "" {
		value, ok := labels[prog.Entry]
		if !ok {
			return nil, errAt(prog.EntryPos, "E_UNKNOWN_LABEL", "entry label %q is not defined", prog.Entry)
		}
		if value >= len(code) {
			return nil, errAt(labelPos[prog.Entry], "E_ENTRY", "entry label %q has no instruction", prog.Entry)
		}
		entry = value
	}

	loopPoint := 0
	if prog.LoopPoint != "" {
		value, ok := labels[prog.LoopPoint]
		if !ok {
			return nil, errAt(prog.LoopPointPos, "E_UNKNOWN_LABEL", "loop label %q is not defined", prog.LoopPoint)
		}
		if value >= len(code) {
			return nil, errAt(labelPos[prog.LoopPoint], "E_LOOP_POINT", "loop label %q has no instruction", prog.LoopPoint)
		}
		loopPoint = value
	}
	if prog.Loop && prog.LoopPoint == "" {
		loopPoint = entry
	}

	channelCount := int(prog.Channels)
	if channelCount == 0 {
		channelCount = maxChannel
	}
	if channelCount == 0 {
		channelCount = 1
	}

	presets := make([]bym.Preset, len(prog.Presets))
	for i, decl := range prog.Presets {
		presets[i] = decl.Preset
	}

	return &bym.File{
		BPM:          prog.BPM,
		TicksPerBeat: prog.TicksPerBeat,
		Channels:     uint8(channelCount),
		Loop:         prog.Loop,
		Presets:      presets,
		Code:         code,
		Entry:        entry,
		LoopPoint:    loopPoint,
	}, nil
}

func resolvePreset(inst *Instruction, ids map[string]int, count int) (int, error) {
	if inst.HasID {
		id := int(inst.Arg)
		if id >= count {
			return 0, errAt(inst.Pos, "E_UNKNOWN_PRESET", "preset ID %d is not declared", id)
		}
		return id, nil
	}
	id, ok := ids[inst.Name]
	if !ok {
		return 0, errAt(inst.Pos, "E_UNKNOWN_PRESET", "preset %q is not declared", inst.Name)
	}
	return id, nil
}

func instSize(inst *Instruction) (int, error) {
	switch inst.Op {
	case "ch", "note", "rest", "wait", "end":
		return 1, nil
	case "ins", "vol":
		return 2, nil
	case "reg":
		return 4, nil
	default:
		return 0, errAt(inst.Pos, "E_SYNTAX", "unknown mnemonic %q", inst.Op)
	}
}
