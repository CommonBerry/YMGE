package ymas

import "fmt"

// Position is a 1-based source location.
type Position struct {
	Line int
	Col  int
}

// Error is a diagnostic emitted by the lexer, parser or assembler.
type Error struct {
	Code    string
	Message string
	Pos     Position
}

func (e *Error) Error() string {
	if e.Pos.Line == 0 {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%d:%d: %s: %s", e.Pos.Line, e.Pos.Col, e.Code, e.Message)
}

func errAt(pos Position, code, format string, args ...any) error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...), Pos: pos}
}
