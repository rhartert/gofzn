package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// Parsers for ranges
// ------------------
//
// Grammar:
//
//	RangeInt   ::= <int-lit> ".." <int-lit>
//
//	RangeFloat ::= <float-lit> ".." <float-lit>

// parseFloatRange parses an inclusive float range literal.
func parseFloatRange(p *parser) (r FloatRange, err error) {
	r.Min, err = parseFloatLit(p)
	if err != nil {
		return FloatRange{}, err
	}
	if !p.nextIf(tok.Range) {
		return FloatRange{}, fmt.Errorf("missing range \"..\" separator")
	}
	r.Max, err = parseFloatLit(p)
	if err != nil {
		return FloatRange{}, err
	}
	return r, nil
}

// parseIntRange parses an inclusive integer range literal.
func parseIntRange(p *parser) (r IntRange, err error) {
	r.Min, err = parseIntLit(p)
	if err != nil {
		return IntRange{}, err
	}
	if !p.nextIf(tok.Range) {
		return IntRange{}, fmt.Errorf("missing range \"..\" separator")
	}
	r.Max, err = parseIntLit(p)
	if err != nil {
		return IntRange{}, err
	}
	return r, nil
}
