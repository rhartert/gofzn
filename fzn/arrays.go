package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// isArrayOfVar reports whether the parser is positioned at an
// "array [...] of var ..." declaration by scanning linearly past the matching
// ']' and 'of' keyword. It skips comments and does not advance p.pos.
func isArrayOfVar(p *parser) bool {
	tt, pos := nextTokenType(p.tokens, p.pos)
	if tt != tok.Array {
		return false
	}
	tt, pos = nextTokenType(p.tokens, pos)
	if tt != tok.ArrayStart {
		return false
	}

	depth := 1
	for depth > 0 {
		tt, pos = nextTokenType(p.tokens, pos)
		switch tt {
		case tok.EOF:
			return false
		case tok.ArrayStart:
			depth++
		case tok.ArrayEnd:
			depth--
		}
	}

	tt, pos = nextTokenType(p.tokens, pos)
	if tt != tok.Of {
		return false
	}
	tt, _ = nextTokenType(p.tokens, pos)
	return tt == tok.Var
}

// nextTokenType returns the type of the first non-comment token in tokens at
// or after pos and the index immediately following it. If no non-comment token
// remains, it returns tok.EOF and len(tokens).
func nextTokenType(tokens []tok.Token, pos int) (tok.Type, int) {
	for pos < len(tokens) && tokens[pos].Type == tok.Comment {
		pos++
	}
	if pos >= len(tokens) {
		return tok.EOF, len(tokens)
	}
	return tokens[pos].Type, pos + 1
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
