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
		{
			desc: "comments interleaved in array of var",
			tokens: []tok.Token{
				{Type: tok.Comment, Value: "% leading"},
				{Type: tok.Array, Value: "array"},
				{Type: tok.Comment, Value: "% before bracket"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.Comment, Value: "% in index"},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "10"},
				{Type: tok.Comment, Value: "% before close"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Comment, Value: "% before of"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Comment, Value: "% before var"},
				{Type: tok.Var, Value: "var"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   true,
			wantIsParam: false,
		},
		{
			desc: "comments interleaved in array of par",
			tokens: []tok.Token{
				{Type: tok.Comment, Value: "% leading"},
				{Type: tok.Array, Value: "array"},
				{Type: tok.Comment, Value: "% before bracket"},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "10"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Comment, Value: "% before of"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.Comment, Value: "% before type"},
				{Type: tok.IntType, Value: "int"},
			},
			wantIsVar:   false,
			wantIsParam: true,
		},
		{
			desc: "non-array token",
			tokens: []tok.Token{
				{Type: tok.Solve, Value: "solve"},
			},
			wantIsVar:   false,
			wantIsParam: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			if got := isArrayOfVar(p); got != tc.wantIsVar {
				t.Errorf("isArrayOfVar(): want %v, got %v", tc.wantIsVar, got)
			}
			if got := isVarDeclaration(p); got != tc.wantIsVar {
				t.Errorf("isVarDeclaration(): want %v, got %v", tc.wantIsVar, got)
			}
			if got := isParamDeclaration(p); got != tc.wantIsParam {
				t.Errorf("isParamDeclaration(): want %v, got %v", tc.wantIsParam, got)
			}
		})
	}
}

func TestIsArrayOfVar_edgeCases(t *testing.T) {
	t.Run("preserves non-zero parser position", func(t *testing.T) {
		tokens := []tok.Token{
			{Type: tok.Solve, Value: "solve"},
			{Type: tok.EOI, Value: ";"},
			{Type: tok.Array, Value: "array"},
			{Type: tok.ArrayStart, Value: "["},
			{Type: tok.IntLit, Value: "1"},
			{Type: tok.Range, Value: ".."},
			{Type: tok.IntLit, Value: "2"},
			{Type: tok.ArrayEnd, Value: "]"},
			{Type: tok.Of, Value: "of"},
			{Type: tok.Var, Value: "var"},
			{Type: tok.IntType, Value: "int"},
		}
		const startPos = 2
		p := &parser{tokens: tokens, pos: startPos}
		if !isArrayOfVar(p) {
			t.Errorf("isArrayOfVar(): want true, got false")
		}
		if p.pos != startPos {
			t.Errorf("p.pos: want %d, got %d", startPos, p.pos)
		}
	})

	t.Run("unterminated long array prefix", func(t *testing.T) {
		const n = 10_000
		tokens := make([]tok.Token, n)
		tokens[0] = tok.Token{Type: tok.Array, Value: "array"}
		tokens[1] = tok.Token{Type: tok.ArrayStart, Value: "["}
		for i := 2; i < n; i++ {
			tokens[i] = tok.Token{Type: tok.IntLit, Value: "1"}
		}
		p := &parser{tokens: tokens}
		if isArrayOfVar(p) {
			t.Errorf("isArrayOfVar(): want false, got true")
		}
		if p.pos != 0 {
			t.Errorf("p.pos: want 0, got %d", p.pos)
		}
	})
}

func TestIndexSet_Len(t *testing.T) {
	testCases := []struct {
		desc string
		set  *IndexSet
		want int
	}{
		{desc: "nil", set: nil, want: 0},
		{desc: "empty 1..0", set: &IndexSet{Start: 1, End: 0}, want: 0},
		{desc: "inverted 5..3", set: &IndexSet{Start: 5, End: 3}, want: 0},
		{desc: "singleton 1..1", set: &IndexSet{Start: 1, End: 1}, want: 1},
		{desc: "zero 0..0", set: &IndexSet{Start: 0, End: 0}, want: 1},
		{desc: "standard 1..10", set: &IndexSet{Start: 1, End: 10}, want: 10},
		{desc: "negative to positive -2..2", set: &IndexSet{Start: -2, End: 2}, want: 5},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			if got := tc.set.Len(); got != tc.want {
				t.Errorf("Len(): got %d, want %d", got, tc.want)
			}
		})
	}
}
