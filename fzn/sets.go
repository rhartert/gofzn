package fzn

import (
	"fmt"
	"slices"

	"github.com/rhartert/gofzn/fzn/tok"
)

// Parsers for sets
// ----------------
//
//	SetIntLit   ::= "{" [ <int-literal> "," ... ] "}"
//		          | <int-literal> ".." <int-literal>
//
//	SetFloatLit ::= "{" [ <float-literal> "," ... ] "}"
//		          | <float-literal> ".." <float-literal>

func parseSetOfInt(p *parser) (SetIntLit, error) {
	if !p.nextIf(tok.Set) {
		return SetIntLit{}, fmt.Errorf("not a set")
	}
	if !p.nextIf(tok.Of) {
		return SetIntLit{}, fmt.Errorf("not a set")
	}
	return parseSetIntLit(p)
}

func isSetIntLit(p *parser) bool {
	switch p.lookAhead(0).Type {
	case tok.IntLit:
		return p.lookAhead(1).Type == tok.Range
	case tok.SetStart:
		next := p.lookAhead(1).Type
		return next == tok.IntLit || next == tok.SetEnd
	default:
		return false
	}
}

// parseSetIntLit parses a set of int either represented as a range or
// a list of values.
func parseSetIntLit(p *parser) (SetIntLit, error) {
	if p.lookAhead(0).Type == tok.IntLit {
		r, err := parseIntRange(p)
		if err != nil {
			return SetIntLit{}, err
		}
		return SetIntLit{Ranges: []IntRange{r}}, nil
	}

	if p.next().Type != tok.SetStart {
		return SetIntLit{}, fmt.Errorf("not a set")
	}

	var values []int
	for !p.nextIf(tok.SetEnd) {
		i, err := parseIntLit(p)
		if err != nil {
			return SetIntLit{}, err
		}
		values = append(values, i)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.SetEnd {
			return SetIntLit{}, fmt.Errorf("missing comma")
		}
	}

	return SetIntLit{Ranges: toIntSetRanges(values)}, nil
}

func isSetFloatLit(p *parser) bool {
	switch p.lookAhead(0).Type {
	case tok.FloatLit:
		return p.lookAhead(1).Type == tok.Range
	case tok.SetStart:
		next := p.lookAhead(1).Type
		return next == tok.FloatLit || next == tok.SetEnd
	default:
		return false
	}
}

// parseSetFloatLit parses a set of float64 either represented as a range or
// a list of values.
func parseSetFloatLit(p *parser) (SetFloatLit, error) {
	if p.lookAhead(0).Type == tok.FloatLit {
		r, err := parseFloatRange(p)
		if err != nil {
			return SetFloatLit{}, err
		}
		return SetFloatLit{Ranges: []FloatRange{r}}, nil
	}

	if p.next().Type != tok.SetStart {
		return SetFloatLit{}, fmt.Errorf("not a set")
	}

	var values []float64
	for !p.nextIf(tok.SetEnd) {
		f, err := parseFloatLit(p)
		if err != nil {
			return SetFloatLit{}, err
		}
		values = append(values, f)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.SetEnd {
			return SetFloatLit{}, fmt.Errorf("missing comma")
		}
	}

	return SetFloatLit{Ranges: toFloatSetRanges(values)}, nil
}

func toIntSetRanges(values []int) []IntRange {
	if len(values) == 0 {
		return []IntRange{}
	}

	slices.Sort(values)

	ranges := make([]IntRange, 0, len(values))
	start := values[0]
	last := start

	for _, v := range values[1:] {
		if v == last {
			continue
		}
		if v != last+1 {
			ranges = append(ranges, IntRange{Min: start, Max: last})
			start = v
		}
		last = v
	}
	ranges = append(ranges, IntRange{Min: start, Max: last})
	return ranges
}

func toFloatSetRanges(values []float64) []FloatRange {
	if len(values) == 0 {
		return []FloatRange{}
	}

	slices.Sort(values)

	ranges := make([]FloatRange, 0, len(values))
	for i, v := range values {
		if i > 0 && v == values[i-1] {
			continue
		}
		ranges = append(ranges, FloatRange{Min: v, Max: v})
	}
	return ranges
}
