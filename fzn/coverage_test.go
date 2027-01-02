package fzn

import (
	"errors"
	"strings"
	"testing"

	"github.com/rhartert/gofzn/fzn/tok"
)

func TestEnumStringers(t *testing.T) {
	t.Parallel()

	t.Run("ParType", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			in   ParType
			want string
		}{
			{ParTypeUnknown, "ParTypeUnknown"},
			{ParTypeInt, "ParTypeInt"},
			{ParTypeBool, "ParTypeBool"},
			{ParTypeFloat, "ParTypeFloat"},
			{ParTypeSetOfInt, "ParTypeSetOfInt"},
			{ParType(-1), "ParType(-1)"},
			{ParType(99), "ParType(99)"},
		}
		for _, tc := range testCases {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("ParType(%d).String(): want %q, got %q", tc.in, tc.want, got)
			}
		}
	})

	t.Run("VarType", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			in   VarType
			want string
		}{
			{VarTypeUnknown, "VarTypeUnknown"},
			{VarTypeInt, "VarTypeInt"},
			{VarTypeBool, "VarTypeBool"},
			{VarTypeFloat, "VarTypeFloat"},
			{VarTypeSetOfInt, "VarTypeSetOfInt"},
			{VarType(-1), "VarType(-1)"},
			{VarType(99), "VarType(99)"},
		}
		for _, tc := range testCases {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("VarType(%d).String(): want %q, got %q", tc.in, tc.want, got)
			}
		}
	})

	t.Run("SolveMethod", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			in   SolveMethod
			want string
		}{
			{SolveMethodSatisfy, "SolveMethodSatisfy"},
			{SolveMethodMinimize, "SolveMethodMinimize"},
			{SolveMethodMaximize, "SolveMethodMaximize"},
			{SolveMethod(-1), "SolveMethod(-1)"},
			{SolveMethod(99), "SolveMethod(99)"},
		}
		for _, tc := range testCases {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("SolveMethod(%d).String(): want %q, got %q", tc.in, tc.want, got)
			}
		}
	})

	t.Run("LiteralKind", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			in   LiteralKind
			want string
		}{
			{LiteralUnknown, "LiteralUnknown"},
			{LiteralInt, "LiteralInt"},
			{LiteralBool, "LiteralBool"},
			{LiteralFloat, "LiteralFloat"},
			{LiteralSetInt, "LiteralSetInt"},
			{LiteralSetFloat, "LiteralSetFloat"},
			{LiteralKind(99), "LiteralKind(99)"},
		}
		for _, tc := range testCases {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("LiteralKind(%d).String(): want %q, got %q", tc.in, tc.want, got)
			}
		}
	})

	t.Run("AnnParamKind", func(t *testing.T) {
		t.Parallel()
		testCases := []struct {
			in   AnnParamKind
			want string
		}{
			{AnnParamUnknown, "AnnParamUnknown"},
			{AnnParamLiteral, "AnnParamLiteral"},
			{AnnParamVarID, "AnnParamVarID"},
			{AnnParamString, "AnnParamString"},
			{AnnParamAnnotation, "AnnParamAnnotation"},
			{AnnParamKind(99), "AnnParamKind(99)"},
		}
		for _, tc := range testCases {
			if got := tc.in.String(); got != tc.want {
				t.Errorf("AnnParamKind(%d).String(): want %q, got %q", tc.in, tc.want, got)
			}
		}
	})
}

func TestHandlerError(t *testing.T) {
	t.Parallel()

	sentinel := errors.New("handler boom")
	err := &handlerError{err: sentinel}

	if got, want := err.Error(), "handler boom"; got != want {
		t.Errorf("handlerError.Error(): want %q, got %q", want, got)
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(handlerError, sentinel): want true, got false")
	}
	if got := err.Unwrap(); !errors.Is(got, sentinel) {
		t.Errorf("handlerError.Unwrap(): want %v, got %v", sentinel, got)
	}
}

func TestParseModel_syntaxErrors(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc  string
		input string
	}{
		// Annotations error branches (anns.go).
		{desc: "ann array invalid element", input: "var int: x :: foo([;]);"},
		{desc: "ann invalid literal overflow", input: "var int: x :: foo(99999999999999999999999999999);"},
		{desc: "ann invalid int set literal", input: "var int: x :: foo({1, bad});"},
		{desc: "ann invalid float set literal", input: "var int: x :: foo({1.0, bad});"},

		// Arrays error branches (arrays.go).
		{desc: "param array missing index set", input: "array [int] of int: a = [1];"},
		{desc: "param array invalid range start", input: "array [bad..2] of int: a = [1];"},
		{desc: "param array missing range dots", input: "array [1 2] of int: a = [1];"},
		{desc: "param array missing closing bracket", input: "array [1..2 of int: a = [1];"},
		{desc: "param array missing of keyword", input: "array [1..2] int: a = [1];"},
		{desc: "var array invalid index set", input: "array [1..bad] of var int: x = [1];"},

		// Constraints error branches (constraints.go).
		{desc: "constraint missing comma", input: "constraint foo(x y);"},
		{desc: "constraint invalid annotation", input: "constraint foo(x) :: ;"},
		{desc: "constraint missing semicolon", input: "constraint foo(x)"},
		{desc: "constraint invalid array arg", input: "constraint foo([;]);"},

		// Statement reader newline inside string literal (fzn.go).
		{desc: "newline inside string literal", input: "var int: x :: mzn_path(\"line1\nline2\");"},

		// Literals error branches (lits.go).
		{desc: "int literal overflow", input: "int: big = 999999999999999999999999999999;"},
		{desc: "float literal overflow", input: "float: big = 1e99999;"},
		{desc: "int range bad upper bound", input: "set of int: s = 1..bad;"},
		{desc: "float range bad upper bound", input: "var int: x :: foo(1.0..bad);"},

		// Parameters error branches (parameters.go).
		{desc: "param set of non-int", input: "set of float: s = {};"},
		{desc: "param array unknown par type", input: "array [1..2] of foo: a = [1, 2];"},
		{desc: "param scalar invalid literal", input: "int: a = not_a_lit;"},
		{desc: "param array invalid literal", input: "array [1..1] of int: a = [not_a_lit];"},
		{desc: "param array missing comma", input: "array [1..2] of int: a = [1 2];"},
		{desc: "param array missing semicolon", input: "array [1..2] of int: a = [1, 2]"},

		// Predicates error branches (predicates.go).
		{desc: "predicate invalid array index set", input: "predicate p(array [bad..2] of int: x);"},
		{desc: "predicate array missing closing bracket", input: "predicate p(array [int of int: x);"},
		{desc: "predicate invalid int set param type", input: "predicate p(1..bad: x);"},
		{desc: "predicate invalid float set param type", input: "predicate p(1.0..bad: x);"},
		{desc: "predicate invalid set of param type", input: "predicate p(set of 1..bad: x);"},
		{desc: "predicate invalid set of bool param type", input: "predicate p(set of bool: x);"},

		// Solve goal error branches (solve.go).
		{desc: "solve invalid annotation", input: "solve :: ;"},

		// Variables error branches (variables.go).
		{desc: "var invalid annotation", input: "var int: x :: ;"},
		{desc: "var array missing colon", input: "array [1..2] of var int x;"},
		{desc: "var array missing semicolon", input: "array [1..2] of var int: x"},
		{desc: "var float range bad upper bound", input: "var 0.1..bad: x;"},
		{desc: "var float range missing dots", input: "var 0.1 0.5: x;"},
		{desc: "var int range bad upper bound", input: "var 1..bad: x;"},
		{desc: "var int range missing dots", input: "var 1 5: x;"},
		{desc: "var int set invalid element", input: "var {1, bad}: x;"},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			got, err := ParseModel(strings.NewReader(tc.input))
			if err == nil {
				t.Errorf("ParseModel(%q): want error, got nil (model=%+v)", tc.input, got)
			}
		})
	}
}

func TestInternalParsers_defensiveGuards(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc   string
		tokens []tok.Token
		parse  func(*parser) error
	}{
		{
			desc:   "parseArrayOf without Array token",
			tokens: []tok.Token{{Type: tok.IntType, Value: "int"}},
			parse:  func(p *parser) error { _, err := parseArrayOf(p); return err },
		},
		{
			desc:   "parseConstraint without Constraint token",
			tokens: []tok.Token{{Type: tok.Identifier, Value: "foo"}},
			parse:  func(p *parser) error { _, err := parseConstraint(p); return err },
		},
		{
			desc:   "parsePredicate without Predicate token",
			tokens: []tok.Token{{Type: tok.Identifier, Value: "foo"}},
			parse:  func(p *parser) error { _, err := parsePredicate(p); return err },
		},
		{
			desc:   "parseSolveGoal without Solve token",
			tokens: []tok.Token{{Type: tok.Satisfy, Value: "satisfy"}},
			parse:  func(p *parser) error { _, err := parseSolveGoal(p); return err },
		},
		{
			desc:   "parseVariable without Var token",
			tokens: []tok.Token{{Type: tok.IntType, Value: "int"}},
			parse:  func(p *parser) error { _, err := parseVariable(p); return err },
		},
		{
			desc:   "parseFloatRange without FloatLit token",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "1"}},
			parse:  func(p *parser) error { _, err := parseFloatRange(p); return err },
		},
		{
			desc:   "parseLiteral with malformed BoolLit",
			tokens: []tok.Token{{Type: tok.BoolLit, Value: "maybe"}},
			parse:  func(p *parser) error { _, err := parseLiteral(p); return err },
		},
		{
			desc:   "parseAnnParam with empty Identifier token",
			tokens: []tok.Token{{Type: tok.Identifier, Value: ""}},
			parse:  func(p *parser) error { _, err := parseAnnParam(p); return err },
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			p := &parser{tokens: tc.tokens}
			if err := tc.parse(p); err == nil {
				t.Errorf("%s: want error, got nil", tc.desc)
			}
		})
	}
}
