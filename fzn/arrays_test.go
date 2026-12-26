package fzn

import (
	"testing"

	"github.com/rhartert/gofzn/fzn/tok"
)

func TestArrayDispatch(t *testing.T) {
	testCases := []struct {
		desc        string
		tokens      []tok.Token
		wantIsVar   bool
		wantIsParam bool
	}{
		{
			desc: "standard array of var int",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "10"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   true,
			wantIsParam: false,
		},
		{
			desc: "standard array of par int",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "10"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   false,
			wantIsParam: true,
		},
		{
			desc: "shorter index set [int] of var int",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntType, Value: "int"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   true,
			wantIsParam: false,
		},
		{
			desc: "empty index set [] of var int",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   true,
			wantIsParam: false,
		},
		{
			desc: "longer malformed index set [1..2, 3..4] of var int",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "3"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "4"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   true,
			wantIsParam: false,
		},
		{
			desc: "nested brackets [[1..2]] of var int",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   true,
			wantIsParam: false,
		},
		{
			desc: "unterminated index set",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
			},
			wantIsVar:   false,
			wantIsParam: true,
		},
		{
			desc: "missing opening bracket",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   false,
			wantIsParam: true,
		},
		{
			desc: "missing of keyword before var",
			tokens: []tok.Token{
				{Type: tok.Array, Value: "array"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   false,
			wantIsParam: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			if got := isVarDeclaration(p); got != tc.wantIsVar {
				t.Errorf("isVarDeclaration(): want %v, got %v", tc.wantIsVar, got)
			}
			if got := isParamDeclaration(p); got != tc.wantIsParam {
				t.Errorf("isParamDeclaration(): want %v, got %v", tc.wantIsParam, got)
			}
		})
	}
}
