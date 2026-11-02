package ymas

// LexTokenize converts source text into tokens. Comments start at ';' or at a
// '#' that begins a token; a '#' inside a word (as in C#4) is part of the word.
func Lex(src []byte) ([]Token, error) {
	tokens := make([]Token, 0, len(src)/4)
	line, col := 1, 1
	i := 0

	emit := func(kind Kind, text string, pos Position) {
		tokens = append(tokens, Token{Kind: kind, Text: text, Pos: pos})
	}
	advance := func() {
		if src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
		i++
	}

	for i < len(src) {
		c := src[i]
		pos := Position{Line: line, Col: col}

		switch c {
		case ' ', '\t':
			advance()
		case '\n':
			emit(TokNewline, "", pos)
			advance()
		case '\r':
			if i+1 < len(src) && src[i+1] == '\n' {
				advance()
				continue
			}
			emit(TokNewline, "", pos)
			advance()
		case ';', '#':
			for i < len(src) && src[i] != '\n' && src[i] != '\r' {
				advance()
			}
		case '{':
			emit(TokLBrace, "{", pos)
			advance()
		case '}':
			emit(TokRBrace, "}", pos)
			advance()
		case ',':
			emit(TokComma, ",", pos)
			advance()
		case ':':
			emit(TokColon, ":", pos)
			advance()
		default:
			if !isWordStart(c) {
				return nil, errAt(pos, "E_LEX", "invalid character %q", c)
			}
			start := i
			for i < len(src) && isWordChar(src[i]) {
				advance()
			}
			emit(TokWord, string(src[start:i]), pos)
		}
	}

	emit(TokEOF, "", Position{Line: line, Col: col})
	return tokens, nil
}

func isWordStart(c byte) bool {
	return c >= 'A' && c <= 'Z' ||
		c >= 'a' && c <= 'z' ||
		c >= '0' && c <= '9' ||
		c == '_' || c == '.'
}

func isWordChar(c byte) bool {
	return isWordStart(c) || c == '#'
}
