package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// Parsers for Parameters
// ----------------------
//
// Grammar:
//
//  <par-decl-item>  ::= <par-type> ":" <var-par-identifier> "=" <par-expr> ";"
//
//  <basic-par-type> ::= "bool" | "int" | "float" | "set of int"
//
//  <par-type>       ::= <basic-par-type>
//                     | "array" "[" <index-set> "]" "of" <basic-par-type>
//

func isParamDeclaration(p *parser) bool {
	switch p.lookAhead(0).Type {
	case tok.IntType:
		return true
	case tok.BoolType:
		return true
	case tok.FloatType:
		return true
	case tok.Set:
		return true
	case tok.Array:
		return !isArrayOfVar(p)
	default:
		return false
	}
}

func parseParamDeclaration(p *parser) (ParamDeclaration, error) {
	var param ParamDeclaration
	var err error

	if p.lookAhead(0).Type == tok.Array {
		param.Array, err = parseArrayOf(p, true)
		if err != nil {
			return ParamDeclaration{}, fmt.Errorf("error parsing parameter array: %w", err)
		}
	}

	param.Type, err = parseParType(p)
	if err != nil {
		return ParamDeclaration{}, fmt.Errorf("error parsing parameter type: %w", err)
	}

	if !p.nextIf(tok.Colon) {
		return ParamDeclaration{}, fmt.Errorf("missing colon")
	}

	param.Identifier, err = parseIdentifier(p)
	if err != nil {
		return ParamDeclaration{}, fmt.Errorf("error parsing parameter identifier: %w", err)
	}

	if !p.nextIf(tok.Assign) {
		return ParamDeclaration{}, fmt.Errorf("missing assign")
	}

	if param.Array != nil {
		param.Literals, err = parseParamArrayLit(p)
		if err != nil {
			return ParamDeclaration{}, fmt.Errorf("error parsing parameter expressions: %w", err)
		}
	} else {
		lit, err := parseLiteral(p)
		if err != nil {
			return ParamDeclaration{}, fmt.Errorf("error parsing parameter expression: %w", err)
		}
		param.Literals = []Literal{lit}
	}

	if !p.nextIf(tok.EOI) {
		return ParamDeclaration{}, fmt.Errorf("missing end of parameter declaration ';'")
	}

	return param, nil
}

func parseParType(p *parser) (ParType, error) {
	t := p.next()
	switch t.Type {
	case tok.IntType:
		return ParTypeInt, nil
	case tok.BoolType:
		return ParTypeBool, nil
	case tok.FloatType:
		return ParTypeFloat, nil
	case tok.Set:
		if !p.nextIf(tok.Of) {
			return ParTypeUnknown, fmt.Errorf("invalid set of int type")
		}
		if !p.nextIf(tok.IntType) {
			return ParTypeUnknown, fmt.Errorf("invalid set of int type")
		}
		return ParTypeSetOfInt, nil
	default:
		return ParTypeUnknown, fmt.Errorf("unknown par type: %s", t)
	}
}

func parseParamArrayLit(p *parser) ([]Literal, error) {
	if tt := p.next().Type; tt != tok.ArrayStart {
		return nil, fmt.Errorf("parameter array literal should start with ArrayStart, got %s", tt)
	}
	if p.nextIf(tok.ArrayEnd) {
		return []Literal{}, nil
	}

	exprs := make([]Literal, 0, 8)
	for !p.nextIf(tok.ArrayEnd) {
		expr, err := parseLiteral(p)
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, expr)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.ArrayEnd {
			return nil, fmt.Errorf("missing comma")
		}
	}

	return exprs, nil
}
