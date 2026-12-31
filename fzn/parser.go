package fzn

import (
	"fmt"
	"strings"

	"github.com/rhartert/gofzn/fzn/tok"
)

// parseInstruction parses a sequence of tokens representing a FlatZinc
// instruction and uses the provided Handler to manage the parsed elements.
// When detachStrings is true, parsed identifiers are cloned so they do not
// pin a large underlying statement buffer in memory.
// It returns an error if the parsing fails or if the Handler reports an error.
func parseInstruction(tokens []tok.Token, handler Handler, detachStrings bool) error {
	p := parser{
		handler:       handler,
		tokens:        tokens,
		pos:           0,
		detachStrings: detachStrings,
	}
	return p.parse()
}

type parser struct {
	handler       Handler
	tokens        []tok.Token
	pos           int
	detachStrings bool
}

// cloneString returns an independent copy of s when p.detachStrings is enabled,
// preventing retained substrings from pinning large raw statement buffers.
func (p *parser) cloneString(s string) string {
	if p.detachStrings {
		return strings.Clone(s)
	}
	return s
}

type handlerError struct {
	err error
}

func (e *handlerError) Error() string {
	return e.err.Error()
}

func (e *handlerError) Unwrap() error {
	return e.err
}

// skipComments advances p.pos past any Comment tokens.
func (p *parser) skipComments() {
	for p.pos < len(p.tokens) && p.tokens[p.pos].Type == tok.Comment {
		p.pos++
	}
}

// next returns the next non-comment token or an EOF token if there's no token left.
func (p *parser) next() tok.Token {
	p.skipComments()
	if p.pos >= len(p.tokens) {
		return tok.Token{Type: tok.EOF}
	}
	p.pos++
	return p.tokens[p.pos-1]
}

// nextIf returns true and consumes the next non-comment token iff it is of type tt.
func (p *parser) nextIf(tt tok.Type) bool {
	p.skipComments()
	if p.pos >= len(p.tokens) {
		return tt == tok.EOF
	}
	if p.tokens[p.pos].Type == tt {
		p.pos++
		return true
	}
	return false
}

// lookAhead returns the n-th non-comment token from the current position without
// impacting the result of p.next. In particular, lookAhead(0) peeks at the
// next non-comment token without consuming it.
func (p *parser) lookAhead(n int) tok.Token {
	if n < 0 {
		return tok.Token{Type: tok.EOF}
	}
	for i := p.pos; i < len(p.tokens); i++ {
		if p.tokens[i].Type == tok.Comment {
			continue
		}
		if n == 0 {
			return p.tokens[i]
		}
		n--
	}
	return tok.Token{Type: tok.EOF}
}

// parse analyzes the tokens and delegates handling of parsed elements to the
// appropriate Handler method. It returns an error if parsing fails or if the
// Handler reports an error.
func (p *parser) parse() error {
	for p.lookAhead(0).Type != tok.EOF {
		switch {
		case isPredicate(p):
			pred, err := parsePredicate(p)
			if err != nil {
				return err
			}
			if err := p.handler.HandlePredicate(pred); err != nil {
				return &handlerError{err: err}
			}
		case isParamDeclaration(p):
			param, err := parseParamDeclaration(p)
			if err != nil {
				return err
			}
			if err := p.handler.HandleParamDeclaration(param); err != nil {
				return &handlerError{err: err}
			}
		case isVarDeclaration(p):
			v, err := parseVarDeclaration(p)
			if err != nil {
				return err
			}
			if err := p.handler.HandleVarDeclaration(v); err != nil {
				return &handlerError{err: err}
			}
		case isConstraint(p):
			c, err := parseConstraint(p)
			if err != nil {
				return err
			}
			if err := p.handler.HandleConstraint(c); err != nil {
				return &handlerError{err: err}
			}
		case isSolveGoal(p):
			s, err := parseSolveGoal(p)
			if err != nil {
				return err
			}
			if err := p.handler.HandleSolveGoal(s); err != nil {
				return &handlerError{err: err}
			}
		default:
			return fmt.Errorf("unrecognized instruction")
		}
	}

	return nil
}
