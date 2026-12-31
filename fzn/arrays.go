package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// isArrayOfVar reports whether the parser is positioned at an
// "array [...] of var ..." declaration by scanning past the matching ']'
// and 'of' keyword.
func isArrayOfVar(p *parser) bool {
	i := p.pos
	nextType := func() tok.Type {
		for i < len(p.tokens) {
			tt := p.tokens[i].Type
			i++
			if tt != tok.Comment {
				return tt
			}
		}
		return tok.EOF
	}

	if nextType() != tok.Array {
		return false
	}
	if nextType() != tok.ArrayStart {
		return false
	}
	depth := 1
	for depth > 0 {
		switch nextType() {
		case tok.EOF:
			return false
		case tok.ArrayStart:
			depth++
		case tok.ArrayEnd:
			depth--
		}
	}
	if nextType() != tok.Of {
		return false
	}
	return nextType() == tok.Var
}

func parseArrayOf(p *parser, requireIndexSet bool) (*Array, error) {
	if p.next().Type != tok.Array {
		return nil, fmt.Errorf("should start with array")
	}
	if p.next().Type != tok.ArrayStart {
		return nil, fmt.Errorf("should be '['")
	}

	a := Array{}
	if requireIndexSet || !p.nextIf(tok.IntType) {
		r, err := parseIntRange(p)
		if err != nil {
			return nil, err
		}
		a.IndexSet = &IndexSet{
			Start: r.Min,
			End:   r.Max,
		}
	}

	if p.next().Type != tok.ArrayEnd {
		return nil, fmt.Errorf("should be ]")
	}
	if p.next().Type != tok.Of {
		return nil, fmt.Errorf("should be of")
	}

	return &a, nil
}

func parseArrayLit(p *parser) ([]BasicExpr, error) {
	if tt := p.next().Type; tt != tok.ArrayStart {
		return nil, fmt.Errorf("array literal should start with ArrayStart, got %s", tt)
	}

	if p.nextIf(tok.ArrayEnd) {
		return []BasicExpr{}, nil
	}

	bes := make([]BasicExpr, 0, 4)
	for !p.nextIf(tok.ArrayEnd) {
		be, err := parseBasicExpr(p)
		if err != nil {
			return nil, err
		}
		bes = append(bes, be)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.ArrayEnd {
			return nil, fmt.Errorf("missing comma")
		}
	}

	return bes, nil
}
