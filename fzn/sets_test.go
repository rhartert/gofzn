package fzn

import (
	"math"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rhartert/gofzn/fzn/tok"
	"github.com/rhartert/ptr"
)

func TestParserInstruction_isSetIntLit(t *testing.T) {
	testCases := []struct {
		desc   string
		tokens []tok.Token
		want   bool
	}{
		{
			desc:   "empty tokens",
			tokens: nil,
			want:   false,
		},
		{
			desc: "single int literal",
			tokens: []tok.Token{
				{Type: tok.IntLit, Value: "1"},
			},
			want: false,
		},
		{
			desc: "int range",
			tokens: []tok.Token{
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "3"},
			},
			want: true,
		},
		{
			desc: "non-empty int set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: true,
		},
		{
			desc: "empty set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: true,
		},
		{
			desc: "float set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			if got := isSetIntLit(p); got != tc.want {
				t.Errorf("isSetIntLit(): want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestParserInstruction_isSetFloatLit(t *testing.T) {
	testCases := []struct {
		desc   string
		tokens []tok.Token
		want   bool
	}{
		{
			desc:   "empty tokens",
			tokens: nil,
			want:   false,
		},
		{
			desc: "single float literal",
			tokens: []tok.Token{
				{Type: tok.FloatLit, Value: "1.0"},
			},
			want: false,
		},
		{
			desc: "float range",
			tokens: []tok.Token{
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.FloatLit, Value: "2.5"},
			},
			want: true,
		},
		{
			desc: "non-empty float set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: true,
		},
		{
			desc: "empty set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: true,
		},
		{
			desc: "int set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			if got := isSetFloatLit(p); got != tc.want {
				t.Errorf("isSetFloatLit(): want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestParserInstruction_parseSetIntLit(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    SetIntLit
		wantErr bool
	}{
		{
			desc:    "empty tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc: "not a set",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "x"},
			},
			wantErr: true,
		},
		{
			desc: "int range",
			tokens: []tok.Token{
				{Type: tok.IntLit, Value: "-2"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "5"},
			},
			want: SetIntLit{Values: [][]int{{-2, 5}}},
		},
		{
			desc: "invalid int range missing upper bound",
			tokens: []tok.Token{
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
			},
			wantErr: true,
		},
		{
			desc: "empty set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetIntLit{Values: [][]int{}},
		},
		{
			desc: "single element",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "42"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetIntLit{Values: [][]int{{42, 42}}},
		},
		{
			desc: "unsorted with duplicates collapsed into single range",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "3"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetIntLit{Values: [][]int{{1, 3}}},
		},
		{
			desc: "unsorted with duplicates and disjoint ranges",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "10"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "10"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "-1"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetIntLit{Values: [][]int{{-1, -1}, {1, 2}, {10, 10}}},
		},
		{
			desc: "missing comma",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.SetEnd, Value: "}"},
			},
			wantErr: true,
		},
		{
			desc: "unclosed set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "1"},
			},
			wantErr: true,
		},
		{
			desc: "non-int element",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.SetEnd, Value: "}"},
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			got, gotErr := parseSetIntLit(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseSetIntLit(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseSetIntLit(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseSetIntLit(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParserInstruction_parseSetFloatLit(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    SetFloatLit
		wantErr bool
	}{
		{
			desc:    "empty tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc: "not a set",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "x"},
			},
			wantErr: true,
		},
		{
			desc: "float range",
			tokens: []tok.Token{
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.FloatLit, Value: "2.5"},
			},
			want: SetFloatLit{Values: [][]float64{{1.0, 2.5}}},
		},
		{
			desc: "invalid float range missing upper bound",
			tokens: []tok.Token{
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.Range, Value: ".."},
			},
			wantErr: true,
		},
		{
			desc: "empty set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetFloatLit{Values: [][]float64{}},
		},
		{
			desc: "discrete float set does not collapse consecutive integers",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.FloatLit, Value: "2.0"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetFloatLit{Values: [][]float64{{1.0, 1.0}, {2.0, 2.0}}},
		},
		{
			desc: "unsorted discrete float set with duplicates",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "3.5"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.FloatLit, Value: "2.0"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetFloatLit{Values: [][]float64{{1.0, 1.0}, {2.0, 2.0}, {3.5, 3.5}}},
		},
		{
			desc: "missing comma",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "1.0"},
				{Type: tok.FloatLit, Value: "2.0"},
				{Type: tok.SetEnd, Value: "}"},
			},
			wantErr: true,
		},
		{
			desc: "unclosed set",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.FloatLit, Value: "1.0"},
			},
			wantErr: true,
		},
		{
			desc: "non-float element",
			tokens: []tok.Token{
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.SetEnd, Value: "}"},
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			got, gotErr := parseSetFloatLit(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseSetFloatLit(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseSetFloatLit(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseSetFloatLit(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParserInstruction_parseSetOfInt(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    SetIntLit
		wantErr bool
	}{
		{
			desc:    "missing set keyword",
			tokens:  []tok.Token{{Type: tok.Of, Value: "of"}},
			wantErr: true,
		},
		{
			desc: "missing of keyword",
			tokens: []tok.Token{
				{Type: tok.Set, Value: "set"},
				{Type: tok.IntLit, Value: "1"},
			},
			wantErr: true,
		},
		{
			desc: "invalid set body",
			tokens: []tok.Token{
				{Type: tok.Set, Value: "set"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.FloatType, Value: "float"},
			},
			wantErr: true,
		},
		{
			desc: "set of int range",
			tokens: []tok.Token{
				{Type: tok.Set, Value: "set"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "3"},
			},
			want: SetIntLit{Values: [][]int{{1, 3}}},
		},
		{
			desc: "set of discrete ints",
			tokens: []tok.Token{
				{Type: tok.Set, Value: "set"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.IntLit, Value: "3"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetIntLit{Values: [][]int{{1, 1}, {3, 3}}},
		},
		{
			desc: "set of empty set",
			tokens: []tok.Token{
				{Type: tok.Set, Value: "set"},
				{Type: tok.Of, Value: "of"},
				{Type: tok.SetStart, Value: "{"},
				{Type: tok.SetEnd, Value: "}"},
			},
			want: SetIntLit{Values: [][]int{}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}
			got, gotErr := parseSetOfInt(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseSetOfInt(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseSetOfInt(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseSetOfInt(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestToIntSetRanges_maxIntDuplicate(t *testing.T) {
	got := toIntSetRanges([]int{math.MaxInt, math.MaxInt, math.MaxInt - 1})
	want := [][]int{{math.MaxInt - 1, math.MaxInt}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("toIntSetRanges(): mismatch (-want +got):\n%s", diff)
	}
}

func TestParse_sets(t *testing.T) {
	testParse(t, []testCase{
		{
			input: "set of int: s = {};",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "s",
					Type:       ParTypeSetOfInt,
					Literals:   []Literal{{SetInt: &SetIntLit{Values: [][]int{}}}},
				},
			},
		},
		{
			input: "set of int: s = {3, 1, 2, 2};",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "s",
					Type:       ParTypeSetOfInt,
					Literals:   []Literal{{SetInt: &SetIntLit{Values: [][]int{{1, 3}}}}},
				},
			},
		},
		{
			input: "constraint p({});",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "p",
					Expressions: []Expr{
						{Expr: ptr.Of(BasicExpr{Literal: Literal{SetInt: &SetIntLit{Values: [][]int{}}}})},
					},
				},
			},
		},
		{
			input: "constraint p(1.0..2.5);",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "p",
					Expressions: []Expr{
						{Expr: ptr.Of(BasicExpr{Literal: Literal{SetFloat: &SetFloatLit{Values: [][]float64{{1.0, 2.5}}}}})},
					},
				},
			},
		},
		{
			input: "constraint p({1.0, 2.0});",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "p",
					Expressions: []Expr{
						{Expr: ptr.Of(BasicExpr{Literal: Literal{SetFloat: &SetFloatLit{Values: [][]float64{{1.0, 1.0}, {2.0, 2.0}}}}})},
					},
				},
			},
		},
	})
}
