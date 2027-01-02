package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// parseVar parses a scalar variable declaration:
//
//	<basic-var-type> ":" <identifier> <annotations> [ "=" <basic-expr> ] ";"
func parseVar(p *parser) (Var, error) {
	v, id, anns, err := parseVarHeader(p)
	if err != nil {
		return Var{}, err
	}

	var val *BasicExpr
	if p.nextIf(tok.Assign) {
		be, err := parseBasicExpr(p)
		if err != nil {
			return Var{}, fmt.Errorf("error parsing variable expression: %w", err)
		}
		val = &be
	}

	if !p.nextIf(tok.EOI) {
		return Var{}, fmt.Errorf("missing ';'")
	}

	return Var{
		Identifier:  id,
		Variable:    v,
		Annotations: anns,
		Value:       val,
	}, nil
}

// parseVarArray parses an array variable declaration:
//
//	"array" "[" <index-set> "]" "of" <basic-var-type> ":" <identifier> <annotations> [ "=" <array-lit> ] ";"
func parseVarArray(p *parser) (VarArray, error) {
	idx, err := parseArrayOf(p)
	if err != nil {
		return VarArray{}, fmt.Errorf("error parsing variable array: %w", err)
	}

	v, id, anns, err := parseVarHeader(p)
	if err != nil {
		return VarArray{}, err
	}

	var elems []BasicExpr
	if p.nextIf(tok.Assign) {
		elems, err = parseArrayLit(p)
		if err != nil {
			return VarArray{}, fmt.Errorf("error parsing variable expressions: %w", err)
		}
	}

	if !p.nextIf(tok.EOI) {
		return VarArray{}, fmt.Errorf("missing ';'")
	}

	return VarArray{
		Identifier:  id,
		Variable:    v,
		IndexSet:    idx,
		Annotations: anns,
		Elements:    elems,
	}, nil
}

// parseVarHeader parses the common "<basic-var-type> : <identifier> <annotations>"
// prefix shared by scalar and array variable declarations.
func parseVarHeader(p *parser) (Variable, string, []Annotation, error) {
	v, err := parseVariable(p)
	if err != nil {
		return Variable{}, "", nil, err
	}

	if !p.nextIf(tok.Colon) {
		return Variable{}, "", nil, fmt.Errorf("missing colon")
	}

	id, err := parseIdentifier(p)
	if err != nil {
		return Variable{}, "", nil, fmt.Errorf("error parsing variable identifier: %w", err)
	}

	anns, err := parseAnnotations(p)
	if err != nil {
		return Variable{}, "", nil, fmt.Errorf("error parsing variable annotations: %w", err)
	}

	return v, id, anns, nil
}

// Grammar:
//
//	<basic-var-type> ::= "var" <basic-par-type>
//	                   | "var" <float-literal> ".." <float-literal>
//	                   | "var" <int-literal> ".." <int-literal>
//	                   | "var" "{" <int-literal> "," ... "}"
//	                   | "var" "set" "of" <int-literal> ".." <int-literal>
//	                   | "var" "set" "of" "{" [ <int-literal> "," ... ] "}"
func parseVariable(p *parser) (Variable, error) {
	if !p.nextIf(tok.Var) {
		return Variable{}, fmt.Errorf("should start with var")
	}

	switch t := p.lookAhead(0); t.Type {
	case tok.BoolType:
		p.next()
		return Variable{Type: VarTypeBool}, nil
	case tok.IntType:
		p.next()
		return Variable{Type: VarTypeInt}, nil
	case tok.FloatType:
		p.next()
		return Variable{Type: VarTypeFloat}, nil
	case tok.FloatLit:
		r, err := parseFloatRange(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeFloat, FloatDomain: []FloatRange{r}}, nil
	case tok.IntLit:
		r, err := parseIntRange(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeInt, IntDomain: []IntRange{r}}, nil
	case tok.SetStart:
		s, err := parseSetIntLit(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeInt, IntDomain: s.Ranges}, nil
	case tok.Set:
		if p.lookAhead(1).Type == tok.Of && p.lookAhead(2).Type == tok.IntType {
			p.next() // set
			p.next() // of
			p.next() // int
			return Variable{Type: VarTypeSetOfInt}, nil
		}
		s, err := parseSetOfInt(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeSetOfInt, IntDomain: s.Ranges}, nil
	default:
		return Variable{}, fmt.Errorf("invalid variable")
	}
}
