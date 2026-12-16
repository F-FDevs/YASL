package yasl

import "fmt"

type YASLParseError struct {
	Line int
	Col  int
	Msg  string
}

func (e *YASLParseError) Error() string {
	return fmt.Sprintf("line %d, col %d: %s", e.Line, e.Col, e.Msg)
}

func newError(line, col int, msg string) *YASLParseError {
	return &YASLParseError{Line: line, Col: col, Msg: msg}
}

