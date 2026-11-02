package ymgl

// Kind is the lexical class of a .ymgl token.
type Kind uint8

const (
	// TokWord is an identifier, number or keyword.
	TokWord Kind = iota
	// TokString is a decoded double-quoted string.
	TokString
	TokLBrace
	TokRBrace
	TokColon
	TokComma
	TokEOF
)

// Token is one lexical unit with its source position.
type Token struct {
	Kind Kind
	Text string
	Pos  Position
}

func (k Kind) String() string {
	switch k {
	case TokWord:
		return "word"
	case TokString:
		return "string"
	case TokLBrace:
		return "'{'"
	case TokRBrace:
		return "'}'"
	case TokColon:
		return "':'"
	case TokComma:
		return "','"
	case TokEOF:
		return "end of file"
	default:
		return "token"
	}
}
