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

// parseParam parses a scalar parameter declaration:
//
//	<basic-par-type> ":" <var-par-identifier> "=" <literal> ";"
func parseParam(p *parser) (Param, error) {
	pt, id, err := parseParamHeader(p)
	if err != nil {
		return Param{}, err
	}

	val, err := parseLiteral(p)
	if err != nil {
		return Param{}, fmt.Errorf("error parsing parameter expression: %w", err)
	}

	if !p.nextIf(tok.EOI) {
		return Param{}, fmt.Errorf("missing end of parameter declaration ';'")
	}

	return Param{
		Identifier: id,
		Type:       pt,
		Value:      val,
	}, nil
}

// parseParamArray parses an array parameter declaration:
//
//	"array" "[" <index-set> "]" "of" <basic-par-type> ":" <var-par-identifier> "=" <array-lit> ";"
func parseParamArray(p *parser) (ParamArray, error) {
	idx, err := parseArrayOf(p)
	if err != nil {
		return ParamArray{}, fmt.Errorf("error parsing parameter array: %w", err)
	}

	pt, id, err := parseParamHeader(p)
	if err != nil {
		return ParamArray{}, err
	}

	vals, err := parseParamArrayLit(p)
	if err != nil {
		return ParamArray{}, fmt.Errorf("error parsing parameter expressions: %w", err)
	}

	if !p.nextIf(tok.EOI) {
		return ParamArray{}, fmt.Errorf("missing end of parameter declaration ';'")
	}

	return ParamArray{
		Identifier: id,
		Type:       pt,
		IndexSet:   idx,
		Values:     vals,
	}, nil
}

// parseParamHeader parses the common "<basic-par-type> : <identifier> =" prefix
// shared by scalar and array parameter declarations.
func parseParamHeader(p *parser) (ParType, string, error) {
	pt, err := parseParType(p)
	if err != nil {
		return ParTypeUnknown, "", fmt.Errorf("error parsing parameter type: %w", err)
	}

	if !p.nextIf(tok.Colon) {
		return ParTypeUnknown, "", fmt.Errorf("missing colon")
	}

	id, err := parseIdentifier(p)
	if err != nil {
		return ParTypeUnknown, "", fmt.Errorf("error parsing parameter identifier: %w", err)
	}

	if !p.nextIf(tok.Assign) {
		return ParTypeUnknown, "", fmt.Errorf("missing assign")
	}

	return pt, id, nil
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
