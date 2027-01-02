package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// Parsers for Constraints
// -----------------------
//
// Grammar:
//
//  "constraint" <identifier> "(" [ <expr> "," ... ] ")" <annotations> ";"

func isConstraint(p *parser) bool {
	return p.lookAhead(0).Type == tok.Constraint
}

func parseConstraint(p *parser) (Constraint, error) {
	if !p.nextIf(tok.Constraint) {
		return Constraint{}, fmt.Errorf("constraints should start with Constraint")
	}

	id, err := parseIdentifier(p)
	if err != nil {
		return Constraint{}, fmt.Errorf("error parsing constraint identifier: %w", err)
	}

	exprs, err := parseConstraintExprs(p)
	if err != nil {
		return Constraint{}, err
	}

	anns, err := parseAnnotations(p)
	if err != nil {
		return Constraint{}, fmt.Errorf("error parsing constraint annotations: %w", err)
	}

	if !p.nextIf(tok.EOI) {
		return Constraint{}, fmt.Errorf("missing end of constraint declaration ';'")
	}

	return Constraint{
		Identifier:  id,
		Expressions: exprs,
		Annotations: anns,
	}, nil
}

func parseConstraintExprs(p *parser) ([]Expr, error) {
	if !p.nextIf(tok.TupleStart) {
		return nil, fmt.Errorf("missing '('")
	}
	if p.nextIf(tok.TupleEnd) {
		return []Expr{}, nil
	}

	exprs := make([]Expr, 0, 4)
	for !p.nextIf(tok.TupleEnd) {
		expr, err := parseExpr(p)
		if err != nil {
			return nil, fmt.Errorf("error parsing constraint expression: %w", err)
		}
		exprs = append(exprs, expr)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.TupleEnd {
			return nil, fmt.Errorf("missing comma")
		}
	}

	return exprs, nil
}

func parseExpr(p *parser) (Expr, error) {
	if p.lookAhead(0).Type == tok.ArrayStart {
		es, err := parseArrayLit(p)
		if err != nil {
			return Expr{}, err
		}
		return Expr{
			IsArray: true,
			Array:   es,
		}, nil
	}

	e, err := parseBasicExpr(p)
	if err != nil {
		return Expr{}, err
	}
	return Expr{
		Basic: e,
	}, nil
}
