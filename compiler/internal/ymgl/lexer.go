package ymgl

// Lex converts .ymgl source text into tokens. Newlines are insignificant;
// comments start with // and run to the end of the line.
func Lex(src []byte) ([]Token, error) {
	tokens := make([]Token, 0, len(src)/4)
	line, col := 1, 1
	i := 0

	advance := func() {
		if src[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
		i++
	}
	emit := func(kind Kind, text string, pos Position) {
		tokens = append(tokens, Token{Kind: kind, Text: text, Pos: pos})
	}

	for i < len(src) {
		c := src[i]
		pos := Position{Line: line, Col: col}

		switch c {
		case ' ', '\t', '\r', '\n':
			advance()
		case '/':
			if i+1 >= len(src) || src[i+1] != '/' {
				return nil, errAt(pos, "E_LEX", "invalid character '/'")
			}
			for i < len(src) && src[i] != '\n' {
				advance()
			}
		case '{':
			emit(TokLBrace, "{", pos)
			advance()
		case '}':
			emit(TokRBrace, "}", pos)
			advance()
		case ':':
			emit(TokColon, ":", pos)
			advance()
		case ',':
			emit(TokComma, ",", pos)
			advance()
		case '"':
			start := pos
			advance()
			var text []byte
			closed := false
			for i < len(src) {
				ch := src[i]
				if ch == '"' {
					advance()
					closed = true
					break
				}
				if ch == '\n' {
					return nil, errAt(start, "E_LEX", "unterminated string")
				}
				if ch == '\\' {
					advance()
					if i >= len(src) {
						break
					}
					esc := src[i]
					switch esc {
					case '"', '\\':
						text = append(text, esc)
					case 'n':
						text = append(text, '\n')
					case 't':
						text = append(text, '\t')
					case 'r':
						text = append(text, '\r')
					default:
						return nil, errAt(Position{Line: line, Col: col - 1}, "E_LEX", "invalid escape \\%c", esc)
					}
					advance()
					continue
				}
				text = append(text, ch)
				advance()
			}
			if !closed {
				return nil, errAt(start, "E_LEX", "unterminated string")
			}
			emit(TokString, string(text), start)
		default:
			if !isWordChar(c) {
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

func isWordChar(c byte) bool {
	return c >= 'A' && c <= 'Z' ||
		c >= 'a' && c <= 'z' ||
		c >= '0' && c <= '9' ||
		c == '_'
}
