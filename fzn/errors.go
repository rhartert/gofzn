package fzn

import "fmt"

// ParseError reports a tokenizer, parser, or handler failure returned by
// [Parse] or [ParseModel], together with the 1-based line number of the
// statement where it occurred.
type ParseError struct {
	Line int   // 1-based line number of the failing statement.
	Err  error // Underlying tokenizer, parser, or handler error.
	kind string
}

// Error formats the failure stage, 1-based line number, and underlying error.
func (e *ParseError) Error() string {
	return fmt.Sprintf("%s error at line %d: %v", e.kind, e.Line, e.Err)
}

// Unwrap returns the underlying error so [errors.Is] and [errors.As]
// inspect the cause.
func (e *ParseError) Unwrap() error {
	return e.Err
}
