package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

func isPredicate(p *parser) bool {
	return p.lookAhead(0).Type == tok.Predicate
}

// parsePredicate parses a FlatZinc predicate declaration.
func parsePredicate(p *parser) (Predicate, error) {
	if p.next().Type != tok.Predicate {
		return Predicate{}, fmt.Errorf("not a predicate")
	}

	id, err := parseIdentifier(p)
	if err != nil {
		return Predicate{}, fmt.Errorf("error parsing predicate identifier: %w", err)
	}

	if !p.nextIf(tok.TupleStart) {
		return Predicate{}, fmt.Errorf("missing ( after predicate identifier")
	}

	pred := Predicate{Identifier: id}
	for !p.nextIf(tok.TupleEnd) {
		pp, err := parsePredicateParam(p)
		if err != nil {
			return Predicate{}, fmt.Errorf("error parsing predicate parameter: %w", err)
		}
		pred.Parameters = append(pred.Parameters, pp)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.TupleEnd {
			return Predicate{}, fmt.Errorf("missing comma")
		}
	}

	if !p.nextIf(tok.EOI) {
		return Predicate{}, fmt.Errorf("missing end of predicate instruction")
	}

	return pred, nil
}

func parsePredicateParam(p *parser) (PredParam, error) {
	pp := PredParam{}

	if p.lookAhead(0).Type == tok.Array {
		a, err := parseArrayOf(p, false)
		if err != nil {
			return PredParam{}, err
		}
		pp.Array = a
	}

	switch p.lookAhead(0).Type {
	case tok.Var:
		v, err := parseVariable(p)
		if err != nil {
			return PredParam{}, err
		}
		pp.VarType = v.Type
	default: // parameter
		pt, err := parsePredParType(p)
		if err != nil {
			return PredParam{}, err
		}
		pp.ParType = pt
	}

	if !p.nextIf(tok.Colon) {
		return PredParam{}, fmt.Errorf("missing ':'")
	}

	id, err := parseIdentifier(p)
	if err != nil {
		return PredParam{}, err
	}
	pp.Identifier = id

	return pp, nil
}

func parsePredParType(p *parser) (ParType, error) {
	switch {
	case isSetIntLit(p):
		if _, err := parseSetIntLit(p); err != nil {
			return ParTypeUnknown, err
		}
		return ParTypeInt, nil
	case isSetFloatLit(p):
		if _, err := parseSetFloatLit(p); err != nil {
			return ParTypeUnknown, err
		}
		return ParTypeFloat, nil
	case p.lookAhead(0).Type == tok.Set && p.lookAhead(1).Type == tok.Of && p.lookAhead(2).Type != tok.IntType:
		if _, err := parseSetOfInt(p); err != nil {
			return ParTypeUnknown, err
		}
		return ParTypeSetOfInt, nil
	default:
		return parseParType(p)
	}
}
