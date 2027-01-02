package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// isArrayOfVar reports whether the parser is positioned at an
// "array [...] of var ..." declaration by scanning past the matching ']'
// and 'of' keyword.
func isArrayOfVar(p *parser) bool {
	if p.lookAhead(0).Type != tok.Array || p.lookAhead(1).Type != tok.ArrayStart {
		return false
	}
	depth := 1
	for i := 2; ; i++ {
		switch p.lookAhead(i).Type {
		case tok.EOF:
			return false
		case tok.ArrayStart:
			depth++
		case tok.ArrayEnd:
			depth--
			if depth == 0 {
				return p.lookAhead(i+1).Type == tok.Of && p.lookAhead(i+2).Type == tok.Var
			}
		}
	}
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
