package fzn

import (
	"fmt"

	"github.com/rhartert/gofzn/fzn/tok"
)

// HasAnnotation reports whether anns contains an annotation with the given
// identifier.
func HasAnnotation(anns []Annotation, id string) bool {
	_, ok := FindAnnotation(anns, id)
	return ok
}

// FindAnnotation returns the first annotation in anns with the given
// identifier and true, or the zero Annotation and false if none matches.
func FindAnnotation(anns []Annotation, id string) (Annotation, bool) {
	for _, a := range anns {
		if a.Identifier == id {
			return a, true
		}
	}
	return Annotation{}, false
}

// parseAnnotations parses a sequence of annotations. It returns nil if the
// sequence is empty.
func parseAnnotations(p *parser) ([]Annotation, error) {
	var annotations []Annotation
	for p.nextIf(tok.AnnStart) {
		a, err := parseAnnotation(p)
		if err != nil {
			return nil, err
		}
		annotations = append(annotations, a)
	}
	return annotations, nil
}

func parseAnnotation(p *parser) (Annotation, error) {
	id, err := parseIdentifier(p)
	if err != nil {
		return Annotation{}, err
	}

	a := Annotation{Identifier: id}

	if !p.nextIf(tok.TupleStart) {
		return a, nil
	}
	if p.nextIf(tok.TupleEnd) {
		a.Args = []AnnExpr{}
		return a, nil
	}

	a.Args = make([]AnnExpr, 0, 1)
	for !p.nextIf(tok.TupleEnd) {
		arg, err := parseAnnExpr(p)
		if err != nil {
			return Annotation{}, err
		}
		a.Args = append(a.Args, arg)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.TupleEnd {
			return Annotation{}, fmt.Errorf("missing comma")
		}
	}

	return a, nil
}

// parseAnnExpr parses a single annotation argument, which is either a scalar
// parameter or a bracketed array of parameters.
func parseAnnExpr(p *parser) (AnnExpr, error) {
	if !p.nextIf(tok.ArrayStart) {
		param, err := parseAnnParam(p)
		if err != nil {
			return AnnExpr{}, err
		}
		return AnnExpr{Param: param}, nil
	}

	params, err := parseAnnParamArray(p)
	if err != nil {
		return AnnExpr{}, err
	}
	return AnnExpr{IsArray: true, Array: params}, nil
}

// parseAnnParamArray parses the body of a bracketed annotation parameter array
// after the opening '[' has been consumed.
func parseAnnParamArray(p *parser) ([]AnnParam, error) {
	if p.nextIf(tok.ArrayEnd) {
		return []AnnParam{}, nil
	}

	params := make([]AnnParam, 0, 4)
	for !p.nextIf(tok.ArrayEnd) {
		param, err := parseAnnParam(p)
		if err != nil {
			return nil, err
		}
		params = append(params, param)

		if !p.nextIf(tok.Comma) && p.lookAhead(0).Type != tok.ArrayEnd {
			return nil, fmt.Errorf("missing comma")
		}
	}

	return params, nil
}

func parseAnnParam(p *parser) (AnnParam, error) {
	switch {
	case isLiteral(p):
		lit, err := parseLiteral(p)
		if err != nil {
			return AnnParam{}, err
		}
		return AnnParam{Kind: AnnParamLiteral, Literal: lit}, nil
	case isIdentifier(p):
		if p.lookAhead(1).Type == tok.TupleStart {
			a, err := parseAnnotation(p)
			if err != nil {
				return AnnParam{}, err
			}
			return AnnParam{Kind: AnnParamAnnotation, Annotation: &a}, nil
		}
		id, err := parseIdentifier(p)
		if err != nil {
			return AnnParam{}, err
		}
		return AnnParam{Kind: AnnParamVarID, String: id}, nil
	case isStringLit(p):
		sl, err := parseStringLit(p)
		if err != nil {
			return AnnParam{}, err
		}
		return AnnParam{Kind: AnnParamString, String: sl}, nil
	default:
		return AnnParam{}, fmt.Errorf("unknown basicAnnExpr: %s", p.lookAhead(0))
	}
}
