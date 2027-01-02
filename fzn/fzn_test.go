package fzn

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/google/go-cmp/cmp"
)

// instruction implements the Handler interface and serves as a convenient way
// to compare parsed instructions.
type instruction struct {
	Predicate        *Predicate
	ParamDeclaration *ParamDeclaration
	VarDeclaration   *VarDeclaration
	Constraint       *Constraint
	SolveGoal        *SolveGoal
}

func (i *instruction) HandlePredicate(p Predicate) error {
	i.Predicate = &p
	return nil
}

func (i *instruction) HandleParamDeclaration(p ParamDeclaration) error {
	i.ParamDeclaration = &p
	return nil
}

func (i *instruction) HandleVarDeclaration(v VarDeclaration) error {
	i.VarDeclaration = &v
	return nil
}

func (i *instruction) HandleConstraint(c Constraint) error {
	i.Constraint = &c
	return nil
}

func (i *instruction) HandleSolveGoal(sg SolveGoal) error {
	i.SolveGoal = &sg
	return nil
}

type testCase struct {
	input   string
	want    instruction
	wantErr bool
}

func TestParse_invalidReader(t *testing.T) {
	got := instruction{}
	gotErr := Parse(iotest.ErrReader(errors.New("test error")), &got)

	if gotErr == nil {
		t.Errorf("Parse(): want error, got none")
	}
	if diff := cmp.Diff(instruction{}, got); diff != "" {
		t.Errorf("Parse(): mismatch (-want +got):\n%s", diff)
	}
}

func TestParse_invalidRunes(t *testing.T) {
	testParse(t, []testCase{
		{
			input:   "!@--->",
			wantErr: true,
		},
	})
}

func TestParse_comment(t *testing.T) {
	testParse(t, []testCase{
		{
			input: "%%",
			want:  instruction{}, // drop comment
		},
		{
			input: "%% a comment",
			want:  instruction{}, // drop comment
		},
		{
			input: "%% a comment %% with a comment",
			want:  instruction{}, // drop comment
		},
	})
}

func TestParse_predicate(t *testing.T) {
	testParse(t, []testCase{
		{
			input:   "predicate;",
			wantErr: true,
		},
		{
			input:   "predicate foo;",
			wantErr: true,
		},
		{
			input:   "predicate foo(int)",
			wantErr: true,
		},
		{
			input:   "predicate (int);",
			wantErr: true,
		},
		{
			input:   "predicate foo int : X;",
			wantErr: true,
		},
		{
			input:   "predicate (int : X);",
			wantErr: true,
		},
		{
			input:   "predicate foo(set : X);",
			wantErr: true,
		},
		{
			input:   "predicate foo(var var : X);",
			wantErr: true,
		},
		{
			input:   "predicate foo(array of int : X);",
			wantErr: true,
		},
		{
			input:   "predicate foo(int: A)",
			wantErr: true,
		},
		{
			input:   "predicate foo(int: int)",
			wantErr: true,
		},
		{
			input:   "predicate foo(bool: A int: B float: C);",
			wantErr: true,
		},
		{
			input: "predicate foo(int: A);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{
						{Identifier: "A", ParType: ParTypeInt},
					},
				},
			},
		},
		{
			input: "predicate foo(bool: A, int: B, float: C, var int: X);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{
						{Identifier: "A", ParType: ParTypeBool},
						{Identifier: "B", ParType: ParTypeInt},
						{Identifier: "C", ParType: ParTypeFloat},
						{Identifier: "X", VarType: VarTypeInt},
					},
				},
			},
		},
		{
			input: "predicate foo(array [1..10] of var float: X);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{{
						Identifier: "X",
						Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 10}},
						VarType:    VarTypeFloat,
					}},
				},
			},
		},
		{
			input: "predicate foo(array [int] of var int: S);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{{
						Identifier: "S",
						Array:      &Array{},
						VarType:    VarTypeInt,
					}},
				},
			},
		},
		{
			input: "predicate foo(var set of int: S);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{{
						Identifier: "S",
						VarType:    VarTypeSetOfInt,
					}},
				},
			},
		},
		{
			input: "predicate foo(array [int] of var set of int: S);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{{
						Identifier: "S",
						Array:      &Array{},
						VarType:    VarTypeSetOfInt,
					}},
				},
			},
		},
		{
			input: "predicate foo(1..10: A, {1, 2}: B, 0.0..1.0: C, set of 1..10: D, set of {1, 2}: E, set of int: F);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{
						{Identifier: "A", ParType: ParTypeInt},
						{Identifier: "B", ParType: ParTypeInt},
						{Identifier: "C", ParType: ParTypeFloat},
						{Identifier: "D", ParType: ParTypeSetOfInt},
						{Identifier: "E", ParType: ParTypeSetOfInt},
						{Identifier: "F", ParType: ParTypeSetOfInt},
					},
				},
			},
		},
		{
			input: "predicate foo(var bool: A, var int: B, var 1..10: C, var {1, 2}: D, var float: E, var 0.0..1.0: F, var set of int: G, var set of 1..10: H, var set of {1, 2}: I);",
			want: instruction{
				Predicate: &Predicate{
					Identifier: "foo",
					Parameters: []PredParam{
						{Identifier: "A", VarType: VarTypeBool},
						{Identifier: "B", VarType: VarTypeInt},
						{Identifier: "C", VarType: VarTypeInt},
						{Identifier: "D", VarType: VarTypeInt},
						{Identifier: "E", VarType: VarTypeFloat},
						{Identifier: "F", VarType: VarTypeFloat},
						{Identifier: "G", VarType: VarTypeSetOfInt},
						{Identifier: "H", VarType: VarTypeSetOfInt},
						{Identifier: "I", VarType: VarTypeSetOfInt},
					},
				},
			},
		},
	})
}

func TestParse_parameter(t *testing.T) {
	testParse(t, []testCase{
		{
			input:   ": foo = 42;",
			wantErr: true,
		},
		{
			input:   "int foo = 42;",
			wantErr: true,
		},
		{
			input:   "int: = 42;",
			wantErr: true,
		},
		{
			input:   "foo = 42;",
			wantErr: true,
		},
		{
			input:   "int: foo;",
			wantErr: true,
		},
		{
			input:   "42;",
			wantErr: true,
		},
		{
			input:   "int: foo = 42",
			wantErr: true,
		},
		{
			input: "int: foo = 42;",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "foo",
					Type:       ParTypeInt,
					Literals:   []Literal{{Kind: LiteralInt, Int: 42}},
				},
			},
		},
		{
			input: "int: zero = 0;",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "zero",
					Type:       ParTypeInt,
					Literals:   []Literal{{Kind: LiteralInt, Int: 0}},
				},
			},
		},
		{
			input: "bool: foo = true;",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "foo",
					Type:       ParTypeBool,
					Literals:   []Literal{{Kind: LiteralBool, Bool: true}},
				},
			},
		},
		{
			input: "bool: f = false;",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "f",
					Type:       ParTypeBool,
					Literals:   []Literal{{Kind: LiteralBool, Bool: false}},
				},
			},
		},
		{
			input: "float: foo = 42.0;",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "foo",
					Type:       ParTypeFloat,
					Literals:   []Literal{{Kind: LiteralFloat, Float: 42.0}},
				},
			},
		},
		{
			input: "float: zero = 0.0;",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "zero",
					Type:       ParTypeFloat,
					Literals:   []Literal{{Kind: LiteralFloat, Float: 0.0}},
				},
			},
		},
		{
			input: "set of int: foo = {42, 44, 45};",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "foo",
					Type:       ParTypeSetOfInt,
					Literals: []Literal{{Kind: LiteralSetInt, SetInt: &SetIntLit{
						Ranges: []IntRange{{Min: 42, Max: 42}, {Min: 44, Max: 45}},
					}}},
				},
			},
		},
		{
			input: "array [1..2] of int: foo = [42, 1337];",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "foo",
					Type:       ParTypeInt,
					Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
					Literals: []Literal{
						{Kind: LiteralInt, Int: 42},
						{Kind: LiteralInt, Int: 1337},
					},
				},
			},
		},
		{
			input: "array [1..0] of int: a = [];",
			want: instruction{
				ParamDeclaration: &ParamDeclaration{
					Identifier: "a",
					Type:       ParTypeInt,
					Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 0}},
					Literals:   []Literal{},
				},
			},
		},
		{
			input:   "int: x = [];",
			wantErr: true,
		},
		{
			input:   "int: x = [1, 2];",
			wantErr: true,
		},
		{
			input:   "bool: b = [true];",
			wantErr: true,
		},
		{
			input:   "float: f = [1.5];",
			wantErr: true,
		},
		{
			input:   "set of int: s = [{1, 2}];",
			wantErr: true,
		},
		{
			input:   "int: x = ;",
			wantErr: true,
		},
		{
			input:   "array [1..2] of int: a = 42;",
			wantErr: true,
		},
		{
			input:   "array [1..1] of bool: a = true;",
			wantErr: true,
		},
		{
			input:   "array [1..1] of float: a = 1.5;",
			wantErr: true,
		},
		{
			input:   "array [1..1] of set of int: a = {1, 2};",
			wantErr: true,
		},
		{
			input:   "array [1..2] of int: a = ;",
			wantErr: true,
		},
		{
			input:   "array [1..2] of int: a = [1, 2;",
			wantErr: true,
		},
		{
			input:   "array [1..2] of int: a = [1 2];",
			wantErr: true,
		},
	})
}

func TestParse_variables(t *testing.T) {
	testParse(t, []testCase{
		{
			input:   "int: X;",
			wantErr: true,
		},
		{
			input:   "var: X;",
			wantErr: true,
		},
		{
			input:   "var int X;",
			wantErr: true,
		},
		{
			input:   "var int: ;",
			wantErr: true,
		},
		{
			input:   "var int: X",
			wantErr: true,
		},
		{
			input: "var int: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeInt,
					},
				},
			},
		},
		{
			input: "var int : X ::foo;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeInt,
					},
					Annotations: []Annotation{{Identifier: "foo"}},
				},
			},
		},
		{
			input: "var 1..5: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:      VarTypeInt,
						IntDomain: []IntRange{{Min: 1, Max: 5}},
					},
				},
			},
		},
		{
			input: "var 0.1..0.5: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:        VarTypeFloat,
						FloatDomain: []FloatRange{{Min: 0.1, Max: 0.5}},
					},
				},
			},
		},
		{
			input: "var bool: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeBool,
					},
				},
			},
		},
		{
			input: "var float: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeFloat,
					},
				},
			},
		},
		{
			input: "var {1, 3}: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:      VarTypeInt,
						IntDomain: []IntRange{{Min: 1, Max: 1}, {Min: 3, Max: 3}},
					},
				},
			},
		},
		{
			input: "var {}: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:      VarTypeInt,
						IntDomain: []IntRange{},
					},
				},
			},
		},
		{
			input: "var set of int: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeSetOfInt,
					},
				},
			},
		},
		{
			input: "var set of 1..3: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:      VarTypeSetOfInt,
						IntDomain: []IntRange{{Min: 1, Max: 3}},
					},
				},
			},
		},
		{
			input: "var set of {1, 3} : X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:      VarTypeSetOfInt,
						IntDomain: []IntRange{{Min: 1, Max: 1}, {Min: 3, Max: 3}},
					},
				},
			},
		},
		{
			input: "var set of {}: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type:      VarTypeSetOfInt,
						IntDomain: []IntRange{},
					},
				},
			},
		},
		{
			input:   "var set int: X;",
			wantErr: true,
		},
		{
			input:   "var set of float: X;",
			wantErr: true,
		},
		{
			input: "array [1..2] of var int: X;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeInt,
					},
					Array: &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				},
			},
		},
		{
			input: "array [1..2] of var int: X = [foo, bar];",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeInt,
					},
					Array: &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
					Exprs: []BasicExpr{
						{Identifier: "foo"},
						{Identifier: "bar"},
					},
				},
			},
		},
		{
			input: "array [1..2] of var int: X = [];",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "X",
					Variable: Variable{
						Type: VarTypeInt,
					},
					Array: &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
					Exprs: []BasicExpr{},
				},
			},
		},
		{
			input: "var int: x = y;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable: Variable{
						Type: VarTypeInt,
					},
					Exprs: []BasicExpr{{Identifier: "y"}},
				},
			},
		},
		{
			input: "var 0..5: x :: output_var = 3;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable: Variable{
						Type:      VarTypeInt,
						IntDomain: []IntRange{{Min: 0, Max: 5}},
					},
					Annotations: []Annotation{{Identifier: "output_var"}},
					Exprs:       []BasicExpr{{Literal: Literal{Kind: LiteralInt, Int: 3}}},
				},
			},
		},
		{
			input: "var bool: b = true;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "b",
					Variable: Variable{
						Type: VarTypeBool,
					},
					Exprs: []BasicExpr{{Literal: Literal{Kind: LiteralBool, Bool: true}}},
				},
			},
		},
		{
			input: "var float: f = 1.5;",
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "f",
					Variable: Variable{
						Type: VarTypeFloat,
					},
					Exprs: []BasicExpr{{Literal: Literal{Kind: LiteralFloat, Float: 1.5}}},
				},
			},
		},
		{
			input:   "var int: x = [1, 2];",
			wantErr: true,
		},
		{
			input:   "var int: x = ;",
			wantErr: true,
		},
		{
			input:   "array [1..2] of var int: X = 1;",
			wantErr: true,
		},
		{
			input:   "array [1..2] of var int: X = [foo bar];",
			wantErr: true,
		},
	})
}

func TestParse_constraint(t *testing.T) {
	testParse(t, []testCase{
		{
			input:   "foobar(X_VAR);",
			wantErr: true,
		},
		{
			input:   "constraint (X_VAR);",
			wantErr: true,
		},
		{
			input:   "constraint foobar;",
			wantErr: true,
		},
		{
			input:   "constraint foobar(;",
			wantErr: true,
		},
		{
			input:   "constraint foo bar;",
			wantErr: true,
		},
		{
			input: "constraint foobar ();",
			want: instruction{
				Constraint: &Constraint{
					Identifier:  "foobar",
					Expressions: []Expr{},
				},
			},
		},
		{
			input: "constraint foobar(X_VAR);",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "foobar",
					Expressions: []Expr{
						{Basic: BasicExpr{Identifier: "X_VAR"}},
					},
				},
			},
		},
		{
			input: "constraint foobar(X_VAR, Y_VAR) ::bar;",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "foobar",
					Expressions: []Expr{
						{Basic: BasicExpr{Identifier: "X_VAR"}},
						{Basic: BasicExpr{Identifier: "Y_VAR"}},
					},
					Annotations: []Annotation{{Identifier: "bar"}},
				},
			},
		},
		{
			input: "constraint foobar([]);",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "foobar",
					Expressions: []Expr{
						{IsArray: true, Array: []BasicExpr{}},
					},
				},
			},
		},
		{
			input: "constraint foobar([X_VAR]);",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "foobar",
					Expressions: []Expr{
						{IsArray: true, Array: []BasicExpr{{Identifier: "X_VAR"}}},
					},
				},
			},
		},
		{
			input: "constraint foobar ([X_VAR, Y_VAR]) :: bar;",
			want: instruction{
				Constraint: &Constraint{
					Identifier: "foobar",
					Expressions: []Expr{{
						IsArray: true,
						Array: []BasicExpr{
							{Identifier: "X_VAR"},
							{Identifier: "Y_VAR"},
						},
					}},
					Annotations: []Annotation{{Identifier: "bar"}},
				},
			},
		},
	})
}

func TestParse_solveGoal(t *testing.T) {
	testParse(t, []testCase{
		{
			input:   "solve;",
			wantErr: true,
		},
		{
			input:   "satisfy;",
			wantErr: true,
		},
		{
			input:   "solve satisfy",
			wantErr: true,
		},
		{
			input:   "solve minimize;",
			wantErr: true,
		},
		{
			input:   "solve maximize;",
			wantErr: true,
		},
		{
			input:   "solve maximize minimize;",
			wantErr: true,
		},
		{
			input:   "solve minimize OBJ_VAR",
			wantErr: true,
		},
		{
			input: "solve satisfy;",
			want: instruction{
				SolveGoal: &SolveGoal{
					SolveMethod: SolveMethodSatisfy,
				},
			},
		},
		{
			input: "solve ::foobar satisfy;",
			want: instruction{
				SolveGoal: &SolveGoal{
					SolveMethod: SolveMethodSatisfy,
					Annotations: []Annotation{{Identifier: "foobar"}},
				},
			},
		},
		{
			input: "solve minimize OBJ_VAR;",
			want: instruction{
				SolveGoal: &SolveGoal{
					SolveMethod: SolveMethodMinimize,
					Objective:   BasicExpr{Identifier: "OBJ_VAR"},
				},
			},
		},
		{
			input: "solve ::foobar maximize OBJ_VAR;",
			want: instruction{
				SolveGoal: &SolveGoal{
					SolveMethod: SolveMethodMaximize,
					Annotations: []Annotation{{Identifier: "foobar"}},
					Objective:   BasicExpr{Identifier: "OBJ_VAR"},
				},
			},
		},
	})
}

func TestVarType_String(t *testing.T) {
	testCases := []struct {
		vt   VarType
		want string
	}{
		{VarTypeUnknown, "VarTypeUnknown"},
		{VarTypeInt, "VarTypeInt"},
		{VarTypeBool, "VarTypeBool"},
		{VarTypeFloat, "VarTypeFloat"},
		{VarTypeSetOfInt, "VarTypeSetOfInt"},
		{VarType(99), "VarType(99)"},
	}

	for _, tc := range testCases {
		t.Run(tc.want, func(t *testing.T) {
			if got := tc.vt.String(); got != tc.want {
				t.Errorf("VarType(%d).String(): want %q, got %q", tc.vt, tc.want, got)
			}
		})
	}
}

func testParse(t *testing.T, testCases []testCase) {
	t.Helper()
	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			got := instruction{}
			gotErr := Parse(strings.NewReader(tc.input), &got)

			if tc.wantErr && gotErr == nil {
				t.Errorf("Parse(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("Parse(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Parse(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
