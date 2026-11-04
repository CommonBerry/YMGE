package ymgl

import (
	"fmt"
	"strconv"
	"strings"

	"ymge/internal/bym"
)

// Parse parses a .ymgl file into an AST and performs structural validation.
func Parse(src []byte) (*File, error) {
	tokens, err := Lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{tokens: tokens}
	file := &File{}
	seen := map[string]bool{}

	for p.peek().Kind != TokEOF {
		p.skipCommas()
		if p.peek().Kind == TokEOF {
			break
		}
		tok := p.peek()
		if tok.Kind != TokWord {
			return nil, errAt(tok.Pos, "E_SYNTAX", "expected a block, got %s", tok.Kind)
		}
		name := strings.ToLower(tok.Text)
		if seen[name] {
			return nil, errAt(tok.Pos, "E_SYNTAX", "duplicate block %q", tok.Text)
		}
		p.next()

		switch name {
		case "metadata":
			md, err := p.parseMetadata(tok.Pos)
			if err != nil {
				return nil, err
			}
			file.Metadata = md
			seen[name] = true
		case "instruments":
			list, err := p.parseInstruments(tok.Pos)
			if err != nil {
				return nil, err
			}
			file.Instruments = list
			seen[name] = true
		case "track":
			track, err := p.parseTrack(tok.Pos)
			if err != nil {
				return nil, err
			}
			file.Tracks = append(file.Tracks, track)
		case "play":
			play, err := p.parsePlay(tok.Pos)
			if err != nil {
				return nil, err
			}
			file.Play = play
			seen[name] = true
		default:
			return nil, errAt(tok.Pos, "E_SYNTAX", "unknown block %q", tok.Text)
		}
	}

	if err := validate(file); err != nil {
		return nil, err
	}
	return file, nil
}

type parser struct {
	tokens []Token
	i      int
}

func (p *parser) peek() Token {
	if p.i >= len(p.tokens) {
		return p.tokens[len(p.tokens)-1]
	}
	return p.tokens[p.i]
}

func (p *parser) next() Token {
	tok := p.peek()
	if p.i < len(p.tokens)-1 {
		p.i++
	}
	return tok
}

func (p *parser) skipCommas() {
	for p.peek().Kind == TokComma {
		p.next()
	}
}

func (p *parser) expect(kind Kind) (Token, error) {
	tok := p.next()
	if tok.Kind != kind {
		return Token{}, errAt(tok.Pos, "E_SYNTAX", "expected %s, got %s %q", kind, tok.Kind, tok.Text)
	}
	return tok, nil
}

// blockBody consumes "{ ... }" (including nested braces) and returns the
// tokens inside, without the outer braces.
func (p *parser) blockBody(pos Position) ([]Token, error) {
	if _, err := p.expect(TokLBrace); err != nil {
		return nil, err
	}
	return p.collectBody(pos)
}

func (p *parser) collectBody(pos Position) ([]Token, error) {
	var body []Token
	depth := 1
	for depth > 0 {
		tok := p.next()
		switch tok.Kind {
		case TokEOF:
			return nil, errAt(pos, "E_SYNTAX", "unterminated block")
		case TokLBrace:
			depth++
			body = append(body, tok)
		case TokRBrace:
			depth--
			if depth > 0 {
				body = append(body, tok)
			}
		default:
			body = append(body, tok)
		}
	}
	return body, nil
}

type innerParser struct {
	tokens []Token
	i      int
	pos    Position
}

func (ip *innerParser) peek() Token {
	if ip.i >= len(ip.tokens) {
		return Token{Kind: TokEOF, Pos: ip.pos}
	}
	return ip.tokens[ip.i]
}

func (ip *innerParser) next() Token {
	tok := ip.peek()
	if ip.i < len(ip.tokens) {
		ip.i++
	}
	return tok
}

func (ip *innerParser) skipCommas() {
	for ip.peek().Kind == TokComma {
		ip.next()
	}
}

func newInner(body []Token, pos Position) *innerParser {
	return &innerParser{tokens: body, pos: pos}
}

func (ip *innerParser) expect(kind Kind) (Token, error) {
	tok := ip.next()
	if tok.Kind != kind {
		return Token{}, errAt(tok.Pos, "E_SYNTAX", "expected %s, got %s %q", kind, tok.Kind, tok.Text)
	}
	return tok, nil
}

func (p *parser) parseMetadata(pos Position) (*Metadata, error) {
	body, err := p.blockBody(pos)
	if err != nil {
		return nil, err
	}
	ip := newInner(body, pos)
	md := &Metadata{Pos: pos}
	seen := map[string]bool{}

	for ip.peek().Kind != TokEOF {
		ip.skipCommas()
		if ip.peek().Kind == TokEOF {
			break
		}
		key := ip.next()
		if key.Kind != TokWord {
			return nil, errAt(key.Pos, "E_SYNTAX", "expected metadata key, got %s", key.Kind)
		}
		k := strings.ToLower(key.Text)
		if seen[k] {
			return nil, errAt(key.Pos, "E_SYNTAX", "duplicate metadata field %q", key.Text)
		}
		if _, err := ip.expect(TokColon); err != nil {
			return nil, err
		}
		switch k {
		case "title":
			val, err := ip.expect(TokString)
			if err != nil {
				return nil, err
			}
			md.Title = val.Text
			md.HasTitle = true
		case "bpm":
			val, err := ip.expect(TokWord)
			if err != nil {
				return nil, err
			}
			num, err := parseNumber(val)
			if err != nil {
				return nil, errAt(val.Pos, "E_RANGE", "%s", err)
			}
			if num == 0 || num > 65535 {
				return nil, errAt(val.Pos, "E_RANGE", "bpm must be 1..65535")
			}
			md.BPM = uint16(num)
		case "ticks_per_beat":
			val, err := ip.expect(TokWord)
			if err != nil {
				return nil, err
			}
			num, err := parseNumber(val)
			if err != nil {
				return nil, errAt(val.Pos, "E_RANGE", "%s", err)
			}
			if num == 0 || num > 255 {
				return nil, errAt(val.Pos, "E_RANGE", "ticks_per_beat must be 1..255")
			}
			md.TicksPerBeat = uint8(num)
		case "loop":
			val, err := ip.expect(TokWord)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(val.Text) {
			case "true":
				md.Loop = true
			case "false":
				md.Loop = false
			default:
				return nil, errAt(val.Pos, "E_SYNTAX", "loop expects true or false")
			}
		default:
			return nil, errAt(key.Pos, "E_SYNTAX", "unknown metadata field %q", key.Text)
		}
		seen[k] = true
	}
	if !seen["bpm"] {
		return nil, errAt(pos, "E_SYNTAX", "metadata missing field %q", "bpm")
	}
	if !seen["ticks_per_beat"] {
		return nil, errAt(pos, "E_SYNTAX", "metadata missing field %q", "ticks_per_beat")
	}
	return md, nil
}

func (p *parser) parseInstruments(pos Position) ([]Instrument, error) {
	body, err := p.blockBody(pos)
	if err != nil {
		return nil, err
	}
	ip := newInner(body, pos)
	var list []Instrument
	seen := map[string]bool{}

	for ip.peek().Kind != TokEOF {
		ip.skipCommas()
		if ip.peek().Kind == TokEOF {
			break
		}
		name := ip.next()
		if name.Kind != TokWord || !isIdent(name.Text) {
			return nil, errAt(name.Pos, "E_SYNTAX", "invalid instrument name %q", name.Text)
		}
		if seen[name.Text] {
			return nil, errAt(name.Pos, "E_SYNTAX", "duplicate instrument %q", name.Text)
		}
		if _, err := ip.expect(TokColon); err != nil {
			return nil, err
		}
		inner, err := p.blockAt(ip)
		if err != nil {
			return nil, err
		}
		iip := newInner(inner, name.Pos)
		instrument, err := p.parseInstrument(name, iip)
		if err != nil {
			return nil, err
		}
		list = append(list, instrument)
		seen[name.Text] = true
	}
	return list, nil
}

// parseInstrument accepts either a catalogue style or a complete explicit FM
// patch. Keeping the patch inline makes a .ymgl song self-contained when a
// project needs a sound outside the built-in catalogue.
func (p *parser) parseInstrument(name Token, ip *innerParser) (Instrument, error) {
	inst := Instrument{Name: name.Text, Pos: name.Pos}
	patch := bym.Preset{Pan: 3}
	seen := map[string]bool{}
	seenOp := [4]map[string]bool{}

	for ip.peek().Kind != TokEOF {
		ip.skipCommas()
		if ip.peek().Kind == TokEOF {
			break
		}
		key := ip.next()
		if key.Kind != TokWord {
			return Instrument{}, errAt(key.Pos, "E_SYNTAX", "expected instrument field, got %s", key.Kind)
		}
		field := strings.ToLower(key.Text)
		isOperator := field == "op1" || field == "op2" || field == "op3" || field == "op4"
		if seen[field] || (isOperator && seenOp[field[2]-'1'] != nil) {
			return Instrument{}, errAt(key.Pos, "E_SYNTAX", "duplicate instrument field %q", key.Text)
		}
		if _, err := ip.expect(TokColon); err != nil {
			return Instrument{}, err
		}

		switch field {
		case "style":
			value, err := ip.expect(TokString)
			if err != nil {
				return Instrument{}, err
			}
			inst.Style = value.Text
			seen[field] = true
		case "algo", "fb", "pan", "ams", "pms":
			value, err := parseNumber(ip.next())
			if err != nil {
				return Instrument{}, errAt(key.Pos, "E_RANGE", "%s", err)
			}
			max := 7
			if field == "pan" || field == "ams" {
				max = 3
			}
			if value > max {
				return Instrument{}, errAt(key.Pos, "E_RANGE", "%s must be 0..%d", field, max)
			}
			switch field {
			case "algo":
				patch.Algo = uint8(value)
			case "fb":
				patch.FB = uint8(value)
			case "pan":
				patch.Pan = uint8(value)
			case "ams":
				patch.AMS = uint8(value)
			case "pms":
				patch.PMS = uint8(value)
			}
			seen[field] = true
		case "op1", "op2", "op3", "op4":
			index := int(field[2] - '1')
			body, err := p.blockAt(ip)
			if err != nil {
				return Instrument{}, err
			}
			seenOp[index] = map[string]bool{}
			if err := parseInstrumentOperator(newInner(body, key.Pos), &patch.Ops[index], &seenOp[index]); err != nil {
				return Instrument{}, err
			}
		default:
			return Instrument{}, errAt(key.Pos, "E_SYNTAX", "unknown instrument field %q", key.Text)
		}
	}

	if seen["style"] {
		if len(seen) != 1 {
			return Instrument{}, errAt(name.Pos, "E_SYNTAX", "style cannot be combined with explicit preset fields")
		}
		return inst, nil
	}
	for _, required := range []string{"algo", "fb"} {
		if !seen[required] {
			return Instrument{}, errAt(name.Pos, "E_SYNTAX", "instrument %q is missing field %q", name.Text, required)
		}
	}
	for index, opSeen := range seenOp {
		if opSeen == nil {
			return Instrument{}, errAt(name.Pos, "E_SYNTAX", "instrument %q is missing field %q", name.Text, "op"+strconv.Itoa(index+1))
		}
	}
	if err := patch.Validate(); err != nil {
		return Instrument{}, errAt(name.Pos, "E_PRESET", "instrument %q: %v", name.Text, err)
	}
	inst.Preset = &patch
	return inst, nil
}

func parseInstrumentOperator(ip *innerParser, op *bym.Operator, seen *map[string]bool) error {
	for ip.peek().Kind != TokEOF {
		ip.skipCommas()
		if ip.peek().Kind == TokEOF {
			break
		}
		key := ip.next()
		if key.Kind != TokWord {
			return errAt(key.Pos, "E_SYNTAX", "expected operator field, got %s", key.Kind)
		}
		field := strings.ToLower(key.Text)
		if (*seen)[field] {
			return errAt(key.Pos, "E_SYNTAX", "duplicate operator field %q", key.Text)
		}
		if _, err := ip.expect(TokColon); err != nil {
			return err
		}
		value, err := parseNumber(ip.next())
		if err != nil {
			return errAt(key.Pos, "E_RANGE", "%s", err)
		}
		if err := setInstrumentOperatorField(op, field, value); err != nil {
			return errAt(key.Pos, err.(*Error).Code, "%s", err)
		}
		(*seen)[field] = true
	}
	for _, required := range []string{"dt", "mul", "tl", "ar", "d1r", "d2r", "sl", "rr", "ssg"} {
		if !(*seen)[required] {
			return errAt(ip.pos, "E_SYNTAX", "operator is missing field %q", required)
		}
	}
	return nil
}

func setInstrumentOperatorField(op *bym.Operator, field string, value int) error {
	var target *uint8
	max := 0
	switch field {
	case "dt":
		target, max = &op.DT, 7
	case "mul":
		target, max = &op.MUL, 15
	case "tl":
		target, max = &op.TL, 127
	case "ar", "d1r", "d2r":
		max = 31
		if field == "ar" {
			target = &op.AR
		} else if field == "d1r" {
			target = &op.D1R
		} else {
			target = &op.D2R
		}
	case "sl":
		target, max = &op.SL, 15
	case "rr":
		target, max = &op.RR, 15
	case "ssg":
		target, max = &op.SSG, 15
	default:
		return &Error{Code: "E_SYNTAX", Message: "unknown operator field " + field}
	}
	if value > max {
		return &Error{Code: "E_RANGE", Message: field + " is out of range"}
	}
	*target = uint8(value)
	return nil
}

func (p *parser) parseTrack(pos Position) (Track, error) {
	name := p.next()
	if name.Kind != TokWord || !isIdent(name.Text) {
		return Track{}, errAt(name.Pos, "E_SYNTAX", "invalid track name %q", name.Text)
	}
	body, err := p.blockBody(pos)
	if err != nil {
		return Track{}, err
	}
	ip := newInner(body, pos)
	track := Track{Name: name.Text, Pos: name.Pos}
	seen := map[int]bool{}

	for ip.peek().Kind != TokEOF {
		ip.skipCommas()
		if ip.peek().Kind == TokEOF {
			break
		}
		num, numPos, err := parseChannel(ip)
		if err != nil {
			return Track{}, err
		}
		if seen[num] {
			return Track{}, errAt(numPos, "E_SYNTAX", "duplicate channel ch%d", num)
		}
		inner, err := p.blockAt(ip)
		if err != nil {
			return Track{}, err
		}
		iip := newInner(inner, numPos)
		ch := Channel{Number: num, Pos: numPos}
		haveInstrument := false
		haveNotes := false
		for iip.peek().Kind != TokEOF {
			iip.skipCommas()
			if iip.peek().Kind == TokEOF {
				break
			}
			fkey := iip.next()
			if fkey.Kind != TokWord {
				return Track{}, errAt(fkey.Pos, "E_SYNTAX", "expected channel field, got %s", fkey.Kind)
			}
			if _, err := iip.expect(TokColon); err != nil {
				return Track{}, err
			}
			switch strings.ToLower(fkey.Text) {
			case "instrument":
				if haveInstrument {
					return Track{}, errAt(fkey.Pos, "E_SYNTAX", "duplicate instrument field")
				}
				val, err := iip.expect(TokWord)
				if err != nil {
					return Track{}, err
				}
				if !isIdent(val.Text) {
					return Track{}, errAt(val.Pos, "E_SYNTAX", "invalid instrument name %q", val.Text)
				}
				ch.Instrument = val.Text
				haveInstrument = true
			case "notes":
				if haveNotes {
					return Track{}, errAt(fkey.Pos, "E_SYNTAX", "duplicate notes field")
				}
				val, err := iip.expect(TokString)
				if err != nil {
					return Track{}, err
				}
				ch.Notes = val.Text
				haveNotes = true
			default:
				return Track{}, errAt(fkey.Pos, "E_SYNTAX", "unknown channel field %q", fkey.Text)
			}
		}
		if !haveInstrument {
			return Track{}, errAt(numPos, "E_SYNTAX", "channel ch%d missing instrument", num)
		}
		if !haveNotes {
			return Track{}, errAt(numPos, "E_SYNTAX", "channel ch%d missing notes", num)
		}
		track.Channels = append(track.Channels, ch)
		seen[num] = true
	}
	return track, nil
}

func (p *parser) parsePlay(pos Position) (*Play, error) {
	body, err := p.blockBody(pos)
	if err != nil {
		return nil, err
	}
	ip := newInner(body, pos)
	play := &Play{Pos: pos}
	loopSeen := false

	for ip.peek().Kind != TokEOF {
		ip.skipCommas()
		if ip.peek().Kind == TokEOF {
			break
		}
		key := ip.next()
		if key.Kind != TokWord {
			return nil, errAt(key.Pos, "E_SYNTAX", "expected run or loop, got %s", key.Kind)
		}
		kind := strings.ToLower(key.Text)
		if kind != "run" && kind != "loop" {
			return nil, errAt(key.Pos, "E_SYNTAX", "expected run or loop, got %q", key.Text)
		}
		if kind == "loop" {
			if loopSeen {
				return nil, errAt(key.Pos, "E_SYNTAX", "loop may appear at most once")
			}
			loopSeen = true
		}
		if _, err := ip.expect(TokColon); err != nil {
			return nil, err
		}
		val, err := ip.expect(TokWord)
		if err != nil {
			return nil, err
		}
		if !isIdent(val.Text) {
			return nil, errAt(val.Pos, "E_SYNTAX", "invalid track name %q", val.Text)
		}
		play.Statements = append(play.Statements, PlayStmt{Kind: kind, Track: val.Text, Pos: key.Pos})
	}
	if loopSeen && play.Statements[len(play.Statements)-1].Kind != "loop" {
		return nil, errAt(play.Statements[len(play.Statements)-1].Pos, "E_SYNTAX", "loop must be the last statement")
	}
	return play, nil
}

// blockAt consumes a nested "{ ... }" from an inner parser.
func (p *parser) blockAt(ip *innerParser) ([]Token, error) {
	open, err := ip.expect(TokLBrace)
	if err != nil {
		return nil, err
	}
	return p.collectBodyFrom(ip, open.Pos)
}

func (p *parser) collectBodyFrom(ip *innerParser, pos Position) ([]Token, error) {
	var body []Token
	depth := 1
	for depth > 0 {
		tok := ip.next()
		switch tok.Kind {
		case TokEOF:
			return nil, errAt(pos, "E_SYNTAX", "unterminated block")
		case TokLBrace:
			depth++
			body = append(body, tok)
		case TokRBrace:
			depth--
			if depth > 0 {
				body = append(body, tok)
			}
		default:
			body = append(body, tok)
		}
	}
	return body, nil
}

func parseChannel(ip *innerParser) (int, Position, error) {
	tok := ip.next()
	if tok.Kind != TokWord {
		return 0, tok.Pos, errAt(tok.Pos, "E_SYNTAX", "expected chN, got %s", tok.Kind)
	}
	word := strings.ToLower(tok.Text)
	var digits string
	if word == "ch" {
		next := ip.next()
		if next.Kind != TokWord {
			return 0, tok.Pos, errAt(next.Pos, "E_SYNTAX", "expected channel number")
		}
		digits = next.Text
		tok = next
	} else if strings.HasPrefix(word, "ch") {
		digits = word[2:]
	} else {
		return 0, tok.Pos, errAt(tok.Pos, "E_SYNTAX", "expected chN, got %q", tok.Text)
	}
	if !isDigits(digits) {
		return 0, tok.Pos, errAt(tok.Pos, "E_SYNTAX", "expected channel number, got %q", digits)
	}
	num, err := strconv.Atoi(digits)
	if err != nil || num < 1 || num > 6 {
		return 0, tok.Pos, errAt(tok.Pos, "E_CHANNEL", "channel must be 1..6")
	}
	return num, tok.Pos, nil
}

func parseNumber(tok Token) (int, error) {
	if tok.Kind != TokWord {
		return 0, fmt.Errorf("expected a number")
	}
	base := 10
	text := tok.Text
	if strings.HasPrefix(text, "0x") || strings.HasPrefix(text, "0X") {
		base = 16
		text = text[2:]
	}
	value, err := strconv.ParseInt(text, base, 32)
	if err != nil {
		return 0, fmt.Errorf("number %q is out of range", tok.Text)
	}
	if value < 0 {
		return 0, fmt.Errorf("number %q is out of range", tok.Text)
	}
	return int(value), nil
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

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
