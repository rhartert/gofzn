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
	Predicates        []Predicate
	ParamDeclarations []ParamDeclaration
	VarDeclarations   []VarDeclaration
	Constraints       []Constraint
	SolveGoals        []SolveGoal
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

// Handler is an interface that works with the parser (see [Parse]) to handle
// parsed FlatZinc model components such as predicates, parameters, variables,
// constraints, and solve goals. Implementations of this interface define how
// these parsed components should be processed.
type Handler interface {
	HandlePredicate(p *Predicate) error
	HandleParamDeclaration(p *ParamDeclaration) error
	HandleVarDeclaration(v *VarDeclaration) error
	HandleConstraint(c *Constraint) error
	HandleSolveGoal(s *SolveGoal) error
}

// detachStringThreshold is the raw statement length above which parsed
// identifiers are cloned so they do not pin large statement buffers in memory.
const detachStringThreshold = 4096

// Parse parses a FlatZinc model from the reader, actioning the given [Handler]
// interface to handle the parsed model items. It stops and returns an error if
// the model is syntactically incorrect or if the handler returns an error.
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

	for {
		stmt, line, err := sr.next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return fmt.Errorf("error reading FlatZinc model: %w", err)
		}

		tokens, err := tokenizer.Tokenize(stmt)
		if err != nil {
			return fmt.Errorf("tokenizer error at line %d: %w", line, err)
		}
		if err := parseInstruction(tokens, handler, len(stmt) > detachStringThreshold); err != nil {
			if hErr, ok := errors.AsType[*handlerError](err); ok {
				return fmt.Errorf("handler error at line %d: %w", line, hErr.err)
			}
			return fmt.Errorf("parser error at line %d: %w", line, err)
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

func (mb *modelBuilder) HandlePredicate(p *Predicate) error {
	mb.Model.Predicates = append(mb.Model.Predicates, *p)
	return nil
}

func (mb *modelBuilder) HandleParamDeclaration(p *ParamDeclaration) error {
	mb.Model.ParamDeclarations = append(mb.Model.ParamDeclarations, *p)
	return nil
}

func (mb *modelBuilder) HandleVarDeclaration(v *VarDeclaration) error {
	mb.Model.VarDeclarations = append(mb.Model.VarDeclarations, *v)
	return nil
}

func (mb *modelBuilder) HandleConstraint(c *Constraint) error {
	mb.Model.Constraints = append(mb.Model.Constraints, *c)
	return nil
}

func (mb *modelBuilder) HandleSolveGoal(s *SolveGoal) error {
	mb.Model.SolveGoals = append(mb.Model.SolveGoals, *s)
	return nil
}
