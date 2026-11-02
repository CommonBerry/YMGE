package ymas

// Kind is the lexical class of a token.
type Kind uint8

const (
	// TokWord is an identifier, directive, number or note name.
	TokWord Kind = iota
	TokLBrace
	TokRBrace
	TokComma
	TokColon
	TokNewline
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
	case TokLBrace:
		return "'{'"
	case TokRBrace:
		return "'}'"
	case TokComma:
		return "','"
	case TokColon:
		return "':'"
	case TokNewline:
		return "newline"
	case TokEOF:
		return "end of file"
	default:
		return "token"
	}
}
