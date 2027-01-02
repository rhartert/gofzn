package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

func isVarDeclaration(p *parser) bool {
	switch p.lookAhead(0).Type {
	case tok.Var:
		return true
	case tok.Array:
		return isArrayOfVar(p)
	default:
		return false
	}
}

func parseVarDeclaration(p *parser) (VarDeclaration, error) {
	var v VarDeclaration
	var err error

	if p.lookAhead(0).Type == tok.Array {
		v.Array, err = parseArrayOf(p, true)
		if err != nil {
			return VarDeclaration{}, fmt.Errorf("error parsing variable array: %w", err)
		}
	}

	v.Variable, err = parseVariable(p)
	if err != nil {
		return VarDeclaration{}, err
	}

	if !p.nextIf(tok.Colon) {
		return VarDeclaration{}, fmt.Errorf("missing colon")
	}

	v.Identifier, err = parseIdentifier(p)
	if err != nil {
		return VarDeclaration{}, fmt.Errorf("error parsing variable identifier: %w", err)
	}

	v.Annotations, err = parseAnnotations(p)
	if err != nil {
		return VarDeclaration{}, fmt.Errorf("error parsing variable annotations: %w", err)
	}

	if p.nextIf(tok.Assign) {
		if v.Array != nil {
			v.Exprs, err = parseArrayLit(p)
			if err != nil {
				return VarDeclaration{}, fmt.Errorf("error parsing variable expressions: %w", err)
			}
		} else {
			be, err := parseBasicExpr(p)
			if err != nil {
				return VarDeclaration{}, fmt.Errorf("error parsing variable expression: %w", err)
			}
			v.Exprs = []BasicExpr{be}
		}
	}

	if !p.nextIf(tok.EOI) {
		return VarDeclaration{}, fmt.Errorf("missing ';'")
	}

	return v, nil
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
		return Variable{Type: VarTypeIntRange}, nil
	case tok.FloatType:
		p.next()
		return Variable{Type: VarTypeFloatRange}, nil
	case tok.FloatLit:
		r, err := parseFloatRange(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeFloatRange, FloatDomain: []FloatRange{r}}, nil
	case tok.IntLit:
		r, err := parseIntRange(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeIntRange, IntDomain: []IntRange{r}}, nil
	case tok.SetStart:
		s, err := parseSetIntLit(p)
		if err != nil {
			return Variable{}, err
		}
		return Variable{Type: VarTypeIntSet, IntDomain: s.Ranges}, nil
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
