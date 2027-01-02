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

// parseArrayOf parses a declaration array prefix ("array [lo..hi] of") and
// returns its inclusive index set by value.
func parseArrayOf(p *parser) (IndexSet, error) {
	if err := parseArrayPrefix(p); err != nil {
		return IndexSet{}, err
	}

	r, err := parseIntRange(p)
	if err != nil {
		return IndexSet{}, err
	}

	if err := parseArraySuffix(p); err != nil {
		return IndexSet{}, err
	}

	return IndexSet{Start: r.Min, End: r.Max}, nil
}

// parsePredArrayOf parses a predicate parameter array prefix ("array [int] of"
// or "array [lo..hi] of"). It returns nil when the index set is open ("int").
func parsePredArrayOf(p *parser) (*IndexSet, error) {
	if err := parseArrayPrefix(p); err != nil {
		return nil, err
	}

	var idx *IndexSet
	if !p.nextIf(tok.IntType) {
		r, err := parseIntRange(p)
		if err != nil {
			return nil, err
		}
		idx = &IndexSet{Start: r.Min, End: r.Max}
	}

	if err := parseArraySuffix(p); err != nil {
		return nil, err
	}

	return idx, nil
}

func parseArrayPrefix(p *parser) error {
	if p.next().Type != tok.Array {
		return fmt.Errorf("should start with array")
	}
	if p.next().Type != tok.ArrayStart {
		return fmt.Errorf("should be '['")
	}
	return nil
}

func parseArraySuffix(p *parser) error {
	if p.next().Type != tok.ArrayEnd {
		return fmt.Errorf("should be ]")
	}
	if p.next().Type != tok.Of {
		return fmt.Errorf("should be of")
	}
	return nil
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
