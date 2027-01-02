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
				{Kind: LiteralInt, Int: 250},
				{Kind: LiteralInt, Int: 200},
			},
		},
		{
			Identifier: "X_INTRODUCED_6_",
			Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
			Type:       ParTypeInt,
			Literals: []Literal{
				{Kind: LiteralInt, Int: 75},
				{Kind: LiteralInt, Int: 150},
			},
		},
		{
			Identifier: "X_INTRODUCED_8_",
			Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
			Type:       ParTypeInt,
			Literals: []Literal{
				{Kind: LiteralInt, Int: 100},
				{Kind: LiteralInt, Int: 150},
			},
		},
	},
	VarDeclarations: []VarDeclaration{
		{
			Identifier: "b",
			Variable: Variable{
				Type:      VarTypeInt,
				IntDomain: []IntRange{{Min: 0, Max: 3}},
			},
			Annotations: []Annotation{{Identifier: "output_var"}},
		},
		{
			Identifier: "c",
			Variable: Variable{
				Type:      VarTypeInt,
				IntDomain: []IntRange{{Min: 0, Max: 6}},
			},
			Annotations: []Annotation{{Identifier: "output_var"}},
		},
		{
			Identifier: "X_INTRODUCED_0_",
			Variable: Variable{
				Type:      VarTypeInt,
				IntDomain: []IntRange{{Min: 0, Max: 85000}},
			},
			Annotations: []Annotation{{Identifier: "is_defined_var"}},
		},
	},
	Constraints: []Constraint{
		{
			Identifier: "int_lin_le",
			Expressions: []Expr{
				{Basic: BasicExpr{Identifier: "X_INTRODUCED_2_"}},
				{IsArray: true, Array: []BasicExpr{{Identifier: "b"}, {Identifier: "c"}}},
				{Basic: BasicExpr{Literal: Literal{Kind: LiteralInt, Int: 4000}}},
			},
		},
		{
			Identifier: "int_lin_le",
			Expressions: []Expr{
				{Basic: BasicExpr{Identifier: "X_INTRODUCED_6_"}},
				{IsArray: true, Array: []BasicExpr{{Identifier: "b"}, {Identifier: "c"}}},
				{Basic: BasicExpr{Literal: Literal{Kind: LiteralInt, Int: 2000}}},
			},
		},
		{
			Identifier: "int_lin_le",
			Expressions: []Expr{
				{Basic: BasicExpr{Identifier: "X_INTRODUCED_8_"}},
				{IsArray: true, Array: []BasicExpr{{Identifier: "b"}, {Identifier: "c"}}},
				{Basic: BasicExpr{Literal: Literal{Kind: LiteralInt, Int: 500}}},
			},
		},
		{
			Identifier: "int_lin_eq",
			Expressions: []Expr{
				{IsArray: true, Array: []BasicExpr{
					{Literal: Literal{Kind: LiteralInt, Int: 400}},
					{Literal: Literal{Kind: LiteralInt, Int: 450}},
					{Literal: Literal{Kind: LiteralInt, Int: -1}},
				}},
				{IsArray: true, Array: []BasicExpr{
					{Identifier: "b"},
					{Identifier: "c"},
					{Identifier: "X_INTRODUCED_0_"},
				}},
				{Basic: BasicExpr{Literal: Literal{Kind: LiteralInt, Int: 0}}},
			},
			Annotations: []Annotation{
				{Identifier: "ctx_pos"},
				{Identifier: "defines_var", Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamVarID, String: "X_INTRODUCED_0_"}},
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
