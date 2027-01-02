// Package fzn contains functionalities for parsing FlatZinc models.
package fzn

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"

	"github.com/rhartert/gofzn/fzn/tok"
)

// Model represents a FlatZinc model.
type Model struct {
	Predicates  []Predicate
	Params      []Param
	ParamArrays []ParamArray
	Vars        []Var
	VarArrays   []VarArray
	Constraints []Constraint
	SolveGoals  []SolveGoal
}

// ParseModel reads a FlatZinc model from the provided reader and returns a
// fully constructed Model.
//
// This function only checks for syntactic correctness and does not verify
// that the Model is semantically correct (see [Parse] for details).
func ParseModel(reader io.Reader) (*Model, error) {
	mb := &modelBuilder{}
	if err := Parse(reader, mb); err != nil {
		return nil, err
	}
	return &mb.Model, nil
}

// ErrStop is a sentinel error that a [Handler] method may return (directly or
// wrapped) to stop [Parse] cleanly without an error. When returned, [Parse]
// stops reading further statements immediately and returns nil.
var ErrStop = errors.New("stop parsing")

// Handler receives parsed FlatZinc items from [Parse] as each statement is
// decoded. Returning a non-nil error from any method stops parsing immediately;
// returning [ErrStop] (directly or wrapped) causes [Parse] to return nil, while
// any other error is propagated from [Parse].
//
// Ownership and lifetime: each item is passed by value, and the caller owns
// all nested slices and pointers (such as Expressions, Annotations, Values,
// Elements, and Parameters); the parser never reuses or mutates them after the
// callback returns. Parsed string fields may share backing memory with the
// statement buffer; callers that retain short strings from very large
// statements can detach them with [strings.Clone].
type Handler interface {
	HandlePredicate(p Predicate) error
	HandleParam(p Param) error
	HandleParamArray(p ParamArray) error
	HandleVar(v Var) error
	HandleVarArray(v VarArray) error
	HandleConstraint(c Constraint) error
	HandleSolveGoal(s SolveGoal) error
}

// Parse parses a FlatZinc model from the reader, actioning the given [Handler]
// interface to handle the parsed model items. It stops and returns an error if
// the model is syntactically incorrect or if the handler returns a non-nil
// error. If a handler method returns [ErrStop] (directly or wrapped), Parse
// stops reading further statements immediately and returns nil. Other
// tokenizer, parser, and handler failures are returned as [*ParseError] with
// the 1-based line number of the failing statement and the underlying cause.
//
// This function only checks for syntactic correctness and does not verify
// that the model is semantically correct. For instance, the following
// variable declaration will be parsed successfully despite having an invalid
// domain:
//
//	var 10..0: X; % semantically invalid domain
//
// It is the responsibility of the given Handler's implementation to validate
// the model's semantics to meet its needs.
func Parse(reader io.Reader, handler Handler) error {
	if reader == nil {
		return fmt.Errorf("reader must not be nil")
	}
	if handler == nil {
		return fmt.Errorf("handler must not be nil")
	}

	tokenizer := tok.Tokenizer{}
	sr := newStatementReader(reader)
	var tokens []tok.Token

	for {
		stmt, line, err := sr.next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("error reading FlatZinc model: %w", err)
		}

		tokens, err = tokenizer.AppendTokens(tokens[:0], stmt)
		if err != nil {
			return &ParseError{Line: line, Err: err, kind: "tokenizer"}
		}
		if err := parseInstruction(tokens, handler); err != nil {
			if hErr, ok := errors.AsType[*handlerError](err); ok {
				if errors.Is(hErr.err, ErrStop) {
					return nil
				}
				return &ParseError{Line: line, Err: hErr.err, kind: "handler"}
			}
			return &ParseError{Line: line, Err: err, kind: "parser"}
		}
	}
}

type statementReader struct {
	r    *bufio.Reader
	line int
	buf  bytes.Buffer
}

func newStatementReader(r io.Reader) *statementReader {
	br, ok := r.(*bufio.Reader)
	if !ok {
		br = bufio.NewReader(r)
	}
	return &statementReader{
		r:    br,
		line: 1,
	}
}

// next reads the next semicolon-terminated FlatZinc statement (or any trailing
// non-empty content before EOF), skipping leading whitespace and comments.
// It ignores semicolons inside double-quoted string literals (respecting
// backslash escapes) and inside '%' line comments.
func (sr *statementReader) next() (string, int, error) {
	sr.buf.Reset()
	inString := false
	escaped := false
	inComment := false
	startLine := 0

	for {
		b, err := sr.r.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				if sr.buf.Len() > 0 {
					return sr.buf.String(), startLine, nil
				}
				return "", 0, io.EOF
			}
			return "", 0, err
		}

		// Skip leading whitespace and full-line comments before a statement starts.
		if sr.buf.Len() == 0 {
			if inComment {
				if b == '\n' {
					sr.line++
					inComment = false
				}
				continue
			}
			switch b {
			case ' ', '\t', '\r', '\v', '\f':
				continue
			case '\n':
				sr.line++
				continue
			case '%':
				inComment = true
				continue
			}
			startLine = sr.line
		}

		sr.buf.WriteByte(b)

		if inComment {
			if b == '\n' {
				sr.line++
				inComment = false
			}
			continue
		}

		if inString {
			if b == '\n' {
				sr.line++
			}
			switch {
			case escaped:
				escaped = false
			case b == '\\':
				escaped = true
			case b == '"':
				inString = false
			}
			continue
		}

		switch b {
		case '\n':
			sr.line++
		case '%':
			inComment = true
		case '"':
			inString = true
		case ';':
			return sr.buf.String(), startLine, nil
		}
	}
}

// modelBuilder wraps Model to implement the Handler interface.
type modelBuilder struct {
	Model Model
}

func (mb *modelBuilder) HandlePredicate(p Predicate) error {
	mb.Model.Predicates = append(mb.Model.Predicates, p)
	return nil
}

func (mb *modelBuilder) HandleParam(p Param) error {
	mb.Model.Params = append(mb.Model.Params, p)
	return nil
}

func (mb *modelBuilder) HandleParamArray(p ParamArray) error {
	mb.Model.ParamArrays = append(mb.Model.ParamArrays, p)
	return nil
}

func (mb *modelBuilder) HandleVar(v Var) error {
	mb.Model.Vars = append(mb.Model.Vars, v)
	return nil
}

func (mb *modelBuilder) HandleVarArray(v VarArray) error {
	mb.Model.VarArrays = append(mb.Model.VarArrays, v)
	return nil
}

func (mb *modelBuilder) HandleConstraint(c Constraint) error {
	mb.Model.Constraints = append(mb.Model.Constraints, c)
	return nil
}

func (mb *modelBuilder) HandleSolveGoal(s SolveGoal) error {
	mb.Model.SolveGoals = append(mb.Model.SolveGoals, s)
	return nil
}
