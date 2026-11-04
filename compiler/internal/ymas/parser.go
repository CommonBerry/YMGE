package ymas

import (
	"strconv"
	"strings"

	"ymge/internal/bym"
	"ymge/internal/notes"
)

// Program is the parsed form of a .ymas source file.
type Program struct {
	Format       int
	BPM          uint16
	TicksPerBeat uint8
	Loop         bool
	LoopPoint    string
	LoopPointPos Position
	Entry        string
	EntryPos     Position
	Channels     uint8
	Presets      []PresetDecl
	Items        []Item
}

// PresetDecl is one .preset declaration in source order.
type PresetDecl struct {
	Name   string
	Pos    Position
	Preset bym.Preset
}

// Item is a label or an instruction in the code section.
type Item struct {
	Pos   Position
	Label string
	Inst  *Instruction
}

// Instruction is a parsed mnemonic with typed operands.
type Instruction struct {
	Pos   Position
	Op    string
	Arg   uint32
	Arg2  uint32
	Name  string
	Note  byte
	HasID bool
}

type parser struct {
	tokens  []Token
	i       int
	prog    Program
	seenAny bool
}

// Parse parses and validates the structure of a .ymas source file.
// Labels and entries are resolved later by Assemble.
func Parse(src []byte) (*Program, error) {
	tokens, err := Lex(src)
	if err != nil {
		return nil, err
	}

	p := &parser{tokens: tokens}
	seenFormat := false
	seenBPM := false
	seenTPB := false
	seenLoop := false
	seenLoopPoint := false
	seenEntry := false
	seenChannels := false
	header := true

	for p.peek().Kind != TokEOF {
		if p.peek().Kind == TokNewline {
			p.next()
			continue
		}

		first := !p.seenAny
		p.seenAny = true
		tok := p.peek()

		if tok.Kind == TokWord && p.peekAt(1).Kind == TokColon {
			if !seenFormat {
				return nil, errAt(tok.Pos, "E_DIRECTIVE_ORDER", ".format must be the first directive")
			}
			if !isIdent(tok.Text) {
				return nil, errAt(tok.Pos, "E_SYNTAX", "invalid label %q", tok.Text)
			}
			p.next()
			p.next()
			if p.peek().Kind != TokNewline && p.peek().Kind != TokEOF {
				return nil, errAt(p.peek().Pos, "E_SYNTAX", "a label must be alone on its line")
			}
			header = false
			p.prog.Items = append(p.prog.Items, Item{Pos: tok.Pos, Label: tok.Text})
			continue
		}

		if tok.Kind != TokWord {
			return nil, errAt(tok.Pos, "E_SYNTAX", "expected directive, label or mnemonic, got %s", tok.Kind)
		}
		if strings.HasPrefix(tok.Text, ".") {
			if !header {
				return nil, errAt(tok.Pos, "E_DIRECTIVE_ORDER", "directives and presets must precede the code section")
			}
			p.next()
			if strings.EqualFold(tok.Text, ".format") {
				if seenFormat {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".format is declared more than once")
				}
				if !first {
					return nil, errAt(tok.Pos, "E_DIRECTIVE_ORDER", ".format must be the first directive")
				}
				args := p.lineArgs()
				if len(args) != 1 {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".format expects exactly one argument")
				}
				version, err := p.number(args[0], 255)
				if err != nil {
					return nil, err
				}
				if version != 1 {
					return nil, errAt(args[0].Pos, "E_RANGE", "unsupported .ymas format version %d", version)
				}
				p.prog.Format = int(version)
				seenFormat = true
				continue
			}
			if !seenFormat {
				return nil, errAt(tok.Pos, "E_DIRECTIVE_ORDER", ".format must be the first directive")
			}

			switch strings.ToLower(tok.Text) {
			case ".bpm":
				if seenBPM {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".bpm is declared more than once")
				}
				args := p.lineArgs()
				if len(args) != 1 {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".bpm expects exactly one argument")
				}
				value, err := p.number(args[0], 65535)
				if err != nil {
					return nil, err
				}
				if value == 0 {
					return nil, errAt(args[0].Pos, "E_RANGE", "bpm must be 1..65535")
				}
				p.prog.BPM = uint16(value)
				seenBPM = true

			case ".ticks_per_beat":
				if seenTPB {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".ticks_per_beat is declared more than once")
				}
				args := p.lineArgs()
				if len(args) != 1 {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".ticks_per_beat expects exactly one argument")
				}
				value, err := p.number(args[0], 255)
				if err != nil {
					return nil, err
				}
				if value == 0 {
					return nil, errAt(args[0].Pos, "E_RANGE", "ticks_per_beat must be 1..255")
				}
				p.prog.TicksPerBeat = uint8(value)
				seenTPB = true

			case ".loop":
				if seenLoop {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".loop is declared more than once")
				}
				args := p.lineArgs()
				if len(args) != 1 {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".loop expects on or off")
				}
				switch strings.ToLower(args[0].Text) {
				case "on":
					p.prog.Loop = true
				case "off":
					p.prog.Loop = false
				default:
					return nil, errAt(args[0].Pos, "E_SYNTAX", ".loop expects on or off")
				}
				seenLoop = true

			case ".loop_point":
				if seenLoopPoint {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".loop_point is declared more than once")
				}
				args := p.lineArgs()
				if len(args) != 1 || !isIdent(args[0].Text) {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".loop_point expects a label name")
				}
				p.prog.LoopPoint = args[0].Text
				p.prog.LoopPointPos = args[0].Pos
				seenLoopPoint = true

			case ".entry":
				if seenEntry {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".entry is declared more than once")
				}
				args := p.lineArgs()
				if len(args) != 1 || !isIdent(args[0].Text) {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".entry expects a label name")
				}
				p.prog.Entry = args[0].Text
				p.prog.EntryPos = args[0].Pos
				seenEntry = true

			case ".channels":
				if seenChannels {
					return nil, errAt(tok.Pos, "E_DUPLICATE_DIRECTIVE", ".channels is declared more than once")
				}
				args := p.lineArgs()
				if len(args) != 1 {
					return nil, errAt(tok.Pos, "E_SYNTAX", ".channels expects exactly one argument")
				}
				value, err := p.number(args[0], 255)
				if err != nil {
					return nil, err
				}
				if value == 0 || value > 6 {
					return nil, errAt(args[0].Pos, "E_CHANNEL", "channel count must be 1..6")
				}
				p.prog.Channels = uint8(value)
				seenChannels = true

			case ".preset":
				preset, err := p.parsePreset(tok)
				if err != nil {
					return nil, err
				}
				p.prog.Presets = append(p.prog.Presets, preset)

			default:
				return nil, errAt(tok.Pos, "E_SYNTAX", "unknown directive %q", tok.Text)
			}
			continue
		}

		if !seenFormat {
			return nil, errAt(tok.Pos, "E_DIRECTIVE_ORDER", ".format must be the first directive")
		}
		header = false
		inst, err := p.parseInstruction()
		if err != nil {
			return nil, err
		}
		p.prog.Items = append(p.prog.Items, Item{Pos: inst.Pos, Inst: inst})
	}

	eof := p.peek().Pos
	if !seenFormat {
		return nil, errAt(eof, "E_MISSING_DIRECTIVE", ".format is required")
	}
	if !seenBPM {
		return nil, errAt(eof, "E_MISSING_DIRECTIVE", ".bpm is required")
	}
	if !seenTPB {
		return nil, errAt(eof, "E_MISSING_DIRECTIVE", ".ticks_per_beat is required")
	}
	return &p.prog, nil
}

func (p *parser) peek() Token {
	return p.tokens[p.i]
}

func (p *parser) peekAt(n int) Token {
	if p.i+n >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1]
	}
	return p.tokens[p.i+n]
}

func (p *parser) next() Token {
	tok := p.tokens[p.i]
	if p.i < len(p.tokens)-1 {
		p.i++
	}
	return tok
}

// lineArgs consumes the rest of the current line, dropping optional commas.
func (p *parser) lineArgs() []Token {
	var args []Token
	for {
		switch p.peek().Kind {
		case TokNewline, TokEOF:
			return args
		case TokComma:
			p.next()
		default:
			args = append(args, p.next())
		}
	}
}

func (p *parser) number(tok Token, max uint32) (uint32, error) {
	if tok.Kind != TokWord || !isNumber(tok.Text) {
		return 0, errAt(tok.Pos, "E_SYNTAX", "expected a number, got %q", tok.Text)
	}
	base := 10
	text := tok.Text
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		base = 16
		text = text[2:]
	}
	value, err := strconv.ParseUint(text, base, 32)
	if err != nil {
		return 0, errAt(tok.Pos, "E_RANGE", "number %q is out of range", tok.Text)
	}
	if value > uint64(max) {
		return 0, errAt(tok.Pos, "E_RANGE", "value %d is out of range 0..%d", value, max)
	}
	return uint32(value), nil
}

func (p *parser) parseInstruction() (*Instruction, error) {
	tok := p.next()
	inst := &Instruction{Pos: tok.Pos, Op: strings.ToLower(tok.Text)}
	args := p.lineArgs()

	switch inst.Op {
	case "ch":
		if len(args) != 1 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "ch expects exactly one argument")
		}
		value, err := p.number(args[0], 255)
		if err != nil {
			return nil, err
		}
		if value == 0 || value > 6 {
			return nil, errAt(args[0].Pos, "E_CHANNEL", "channel must be 1..6")
		}
		inst.Arg = value

	case "ins":
		if len(args) != 1 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "ins expects a preset name or ID")
		}
		if isNumber(args[0].Text) {
			value, err := p.number(args[0], bym.MaxPresets-1)
			if err != nil {
				return nil, err
			}
			inst.Arg = value
			inst.HasID = true
		} else {
			if !isIdent(args[0].Text) {
				return nil, errAt(args[0].Pos, "E_SYNTAX", "invalid preset name %q", args[0].Text)
			}
			inst.Name = args[0].Text
		}

	case "vol":
		if len(args) != 1 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "vol expects exactly one argument")
		}
		value, err := p.number(args[0], 127)
		if err != nil {
			return nil, err
		}
		inst.Arg = value

	case "note":
		if len(args) != 1 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "note expects exactly one note name")
		}
		op, err := notes.Parse(args[0].Text)
		if err != nil {
			return nil, errAt(args[0].Pos, "E_NOTE_RANGE", "%s", err)
		}
		inst.Note = op

	case "rest", "end":
		if len(args) != 0 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "%s takes no arguments", inst.Op)
		}

	case "wait":
		if len(args) != 1 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "wait expects exactly one argument")
		}
		value, err := p.number(args[0], 126)
		if err != nil {
			return nil, err
		}
		if value == 0 {
			return nil, errAt(args[0].Pos, "E_RANGE", "wait must be 1..126")
		}
		inst.Arg = value

	case "reg":
		if len(args) != 2 {
			return nil, errAt(tok.Pos, "E_SYNTAX", "reg expects a register and a value")
		}
		reg, err := p.number(args[0], 0x1FF)
		if err != nil {
			return nil, err
		}
		value, err := p.number(args[1], 0xFF)
		if err != nil {
			return nil, err
		}
		inst.Arg = reg
		inst.Arg2 = value

	default:
		return nil, errAt(tok.Pos, "E_SYNTAX", "unknown mnemonic %q", tok.Text)
	}
	return inst, nil
}

func (p *parser) parsePreset(start Token) (PresetDecl, error) {
	nameTok := p.next()
	if nameTok.Kind != TokWord || !isIdent(nameTok.Text) {
		return PresetDecl{}, errAt(nameTok.Pos, "E_SYNTAX", "invalid preset name %q", nameTok.Text)
	}
	for _, existing := range p.prog.Presets {
		if existing.Name == nameTok.Text {
			return PresetDecl{}, errAt(nameTok.Pos, "E_DUPLICATE_PRESET", "preset %q is declared more than once", nameTok.Text)
		}
	}
	if len(p.prog.Presets) >= bym.MaxPresets {
		return PresetDecl{}, errAt(nameTok.Pos, "E_PRESET_LIMIT", "at most %d presets are allowed", bym.MaxPresets)
	}
	if p.peek().Kind != TokLBrace {
		return PresetDecl{}, errAt(p.peek().Pos, "E_SYNTAX", "expected '{' after preset name")
	}
	p.next()

	decl := PresetDecl{Name: nameTok.Text, Pos: start.Pos, Preset: bym.Preset{Pan: 3}}
	seen := map[string]bool{}
	seenOp := [4]map[string]bool{}

	for {
		p.skipSeparators()
		if p.peek().Kind == TokRBrace {
			p.next()
			break
		}
		field := p.peek()
		if field.Kind != TokWord {
			return PresetDecl{}, errAt(field.Pos, "E_SYNTAX", "expected a preset field, got %s", field.Kind)
		}
		key := strings.ToLower(field.Text)
		p.next()

		switch key {
		case "algo", "fb", "pan", "ams", "pms":
			if seen[key] {
				return PresetDecl{}, errAt(field.Pos, "E_SYNTAX", "duplicate preset field %q", key)
			}
			value, err := p.number(p.next(), 127)
			if err != nil {
				return PresetDecl{}, err
			}
			max := uint32(7)
			if key == "pan" {
				max = 3
			} else if key == "ams" {
				max = 3
			}
			if value > max {
				return PresetDecl{}, errAt(field.Pos, "E_RANGE", "%s must be 0..%d", key, max)
			}
			seen[key] = true
			switch key {
			case "algo":
				decl.Preset.Algo = uint8(value)
			case "fb":
				decl.Preset.FB = uint8(value)
			case "pan":
				decl.Preset.Pan = uint8(value)
			case "ams":
				decl.Preset.AMS = uint8(value)
			case "pms":
				decl.Preset.PMS = uint8(value)
			}

		case "op1", "op2", "op3", "op4":
			index := int(key[2] - '1')
			if seenOp[index] != nil {
				return PresetDecl{}, errAt(field.Pos, "E_SYNTAX", "duplicate preset field %q", key)
			}
			seenOp[index] = map[string]bool{}
			if p.peek().Kind != TokLBrace {
				return PresetDecl{}, errAt(p.peek().Pos, "E_SYNTAX", "expected '{' after %s", key)
			}
			p.next()
			op := &decl.Preset.Ops[index]
			for {
				p.skipSeparators()
				if p.peek().Kind == TokRBrace {
					p.next()
					break
				}
				opField := p.peek()
				if opField.Kind != TokWord {
					return PresetDecl{}, errAt(opField.Pos, "E_SYNTAX", "expected an operator field, got %s", opField.Kind)
				}
				opKey := strings.ToLower(opField.Text)
				p.next()
				if seenOp[index][opKey] {
					return PresetDecl{}, errAt(opField.Pos, "E_SYNTAX", "duplicate operator field %q", opKey)
				}
				value, err := p.number(p.next(), 127)
				if err != nil {
					return PresetDecl{}, err
				}
				if err := setOperatorField(op, opKey, value); err != nil {
					if diag, ok := err.(*Error); ok {
						diag.Pos = opField.Pos
						return PresetDecl{}, diag
					}
					return PresetDecl{}, errAt(opField.Pos, "E_SYNTAX", "%s", err)
				}
				seenOp[index][opKey] = true
			}
			for _, required := range []string{"dt", "mul", "tl", "ar", "d1r", "d2r", "sl", "rr", "ssg"} {
				if !seenOp[index][required] {
					return PresetDecl{}, errAt(field.Pos, "E_SYNTAX", "%s is missing field %q", key, required)
				}
			}

		default:
			return PresetDecl{}, errAt(field.Pos, "E_SYNTAX", "unknown preset field %q", field.Text)
		}
	}

	for _, required := range []string{"algo", "fb", "op1", "op2", "op3", "op4"} {
		if !seen[required] && !strings.HasPrefix(required, "op") {
			return PresetDecl{}, errAt(start.Pos, "E_SYNTAX", "preset %q is missing field %q", decl.Name, required)
		}
		if strings.HasPrefix(required, "op") && seenOp[required[2]-'1'] == nil {
			return PresetDecl{}, errAt(start.Pos, "E_SYNTAX", "preset %q is missing field %q", decl.Name, required)
		}
	}
	if p.peek().Kind != TokNewline && p.peek().Kind != TokEOF {
		return PresetDecl{}, errAt(p.peek().Pos, "E_SYNTAX", "unexpected token after preset block")
	}
	if err := decl.Preset.Validate(); err != nil {
		code := "E_PRESET"
		if presetErr, ok := err.(*bym.PresetError); ok && presetErr.Code != "" {
			code = presetErr.Code
		}
		return PresetDecl{}, errAt(start.Pos, code, "preset %q: %v", decl.Name, err)
	}
	return decl, nil
}

func (p *parser) skipSeparators() {
	for p.peek().Kind == TokNewline || p.peek().Kind == TokComma {
		p.next()
	}
}

func setOperatorField(op *bym.Operator, key string, value uint32) error {
	var max uint32
	var target *uint8
	switch key {
	case "dt":
		max, target = 7, &op.DT
	case "mul":
		max, target = 15, &op.MUL
	case "tl":
		max, target = 127, &op.TL
	case "ar":
		max, target = 31, &op.AR
	case "d1r":
		max, target = 31, &op.D1R
	case "d2r":
		max, target = 31, &op.D2R
	case "sl":
		max, target = 15, &op.SL
	case "rr":
		max, target = 15, &op.RR
	case "ssg":
		max, target = 15, &op.SSG
	default:
		return &Error{Code: "E_SYNTAX", Message: "unknown operator field " + key}
	}
	if value > max {
		return &Error{Code: "E_RANGE", Message: key + " is out of range"}
	}
	*target = uint8(value)
	return nil
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i == 0 {
			if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c == '_') {
				return false
			}
			continue
		}
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' ||
			c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

func isNumber(s string) bool {
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		if len(s) == 2 {
			return false
		}
		for i := 2; i < len(s); i++ {
			c := s[i]
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
