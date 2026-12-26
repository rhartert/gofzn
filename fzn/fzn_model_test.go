package fzn

import (
	_ "embed"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

//go:embed testdata/cakes.fzn
var testCakesFZN string

//go:embed testdata/cakes_inline.fzn
var testCakesFZNInline string

var testCakesModel = Model{
	ParamDeclarations: []ParamDeclaration{
		{
			Identifier: "X_INTRODUCED_2_",
			Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
			Type:       ParTypeInt,
			Literals: []Literal{
				{Int: new(250)},
				{Int: new(200)},
			},
		},
		{
			Identifier: "X_INTRODUCED_6_",
			Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
			Type:       ParTypeInt,
			Literals: []Literal{
				{Int: new(75)},
				{Int: new(150)},
			},
		},
		{
			Identifier: "X_INTRODUCED_8_",
			Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
			Type:       ParTypeInt,
			Literals: []Literal{
				{Int: new(100)},
				{Int: new(150)},
			},
		},
	},
	VarDeclarations: []VarDeclaration{
		{
			Identifier: "b",
			Variable: Variable{
				Type:      VarTypeIntRange,
				IntDomain: &SetIntLit{Values: [][]int{{0, 3}}},
			},
			Annotations: []Annotation{{Identifier: "output_var"}},
		},
		{
			Identifier: "c",
			Variable: Variable{
				Type:      VarTypeIntRange,
				IntDomain: &SetIntLit{Values: [][]int{{0, 6}}},
			},
			Annotations: []Annotation{{Identifier: "output_var"}},
		},
		{
			Identifier: "X_INTRODUCED_0_",
			Variable: Variable{
				Type:      VarTypeIntRange,
				IntDomain: &SetIntLit{Values: [][]int{{0, 85000}}},
			},
			Annotations: []Annotation{{Identifier: "is_defined_var"}},
		},
	},
	Constraints: []Constraint{
		{
			Identifier: "int_lin_le",
			Expressions: []Expr{

				{Expr: new(BasicExpr{Identifier: "X_INTRODUCED_2_"})},
				{Exprs: []BasicExpr{{Identifier: "b"}, {Identifier: "c"}}},
				{Expr: new(BasicExpr{Literal: Literal{Int: new(4000)}})},
			},
		},
		{
			Identifier: "int_lin_le",
			Expressions: []Expr{
				{Expr: new(BasicExpr{Identifier: "X_INTRODUCED_6_"})},
				{Exprs: []BasicExpr{{Identifier: "b"}, {Identifier: "c"}}},
				{Expr: new(BasicExpr{Literal: Literal{Int: new(2000)}})},
			},
		},
		{
			Identifier: "int_lin_le",
			Expressions: []Expr{
				{Expr: new(BasicExpr{Identifier: "X_INTRODUCED_8_"})},
				{Exprs: []BasicExpr{{Identifier: "b"}, {Identifier: "c"}}},
				{Expr: new(BasicExpr{Literal: Literal{Int: new(500)}})},
			},
		},
		{
			Identifier: "int_lin_eq",
			Expressions: []Expr{
				{Exprs: []BasicExpr{
					{Literal: Literal{Int: new(400)}},
					{Literal: Literal{Int: new(450)}},
					{Literal: Literal{Int: new(-1)}},
				}},
				{Exprs: []BasicExpr{
					{Identifier: "b"},
					{Identifier: "c"},
					{Identifier: "X_INTRODUCED_0_"},
				}},
				{Expr: new(BasicExpr{Literal: Literal{Int: new(0)}})},
			},
			Annotations: []Annotation{
				{Identifier: "ctx_pos"},
				{Identifier: "defines_var", Parameters: [][]AnnParam{
					{{VarID: new("X_INTRODUCED_0_")}},
				}},
			},
		},
	},
	SolveGoals: []SolveGoal{{
		SolveMethod: SolveMethodMaximize,
		Objective:   BasicExpr{Identifier: "X_INTRODUCED_0_"},
	}},
}

func TestParseModel(t *testing.T) {
	testCases := []struct {
		desc    string
		input   string
		want    *Model
		wantErr bool
	}{
		{
			desc:  "cakes.fzn",
			input: testCakesFZN,
			want:  &testCakesModel,
		},
		{
			desc:  "cakes_inline.fzn",
			input: testCakesFZNInline,
			want:  &testCakesModel,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, gotErr := ParseModel(strings.NewReader(tc.input))

			if tc.wantErr && gotErr == nil {
				t.Errorf("ParseModel(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("ParseModel(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ParseModel(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
