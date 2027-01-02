package fzn

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rhartert/gofzn/fzn/tok"
)

func TestParserInstruction_parseAnnotations(t *testing.T) {
	testCases := []struct {
		tokens  []tok.Token
		want    []Annotation
		wantErr bool
	}{
		{
			tokens: []tok.Token{
				{Type: tok.AnnStart, Value: "::"},
			},
			wantErr: true,
		},
		{
			tokens: []tok.Token{
				{Type: tok.AnnStart, Value: "::"},
				{Type: tok.AnnStart, Value: "::"},
			},
			wantErr: true,
		},
		{
			tokens: []tok.Token{
				{Type: tok.AnnStart, Value: "::"},
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.AnnStart, Value: "::"},
			},
			wantErr: true,
		},
		{
			tokens: []tok.Token{},
			want:   nil,
		},
		{
			tokens: []tok.Token{
				{Type: tok.AnnStart, Value: "::"},
				{Type: tok.Identifier, Value: "foo"},
			},
			want: []Annotation{
				{Identifier: "foo"},
			},
		},
		{
			tokens: []tok.Token{
				{Type: tok.AnnStart, Value: "::"},
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.AnnStart, Value: "::"},
				{Type: tok.Identifier, Value: "bar"},
			},
			want: []Annotation{
				{Identifier: "foo"},
				{Identifier: "bar"},
			},
		},
	}

	for i, tc := range testCases {
		t.Run(fmt.Sprintf("test case %d", i), func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseAnnotations(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseAnnotations(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseAnnotations(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseAnnotations(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParserInstruction_parseAnnotation(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    Annotation
		wantErr bool
	}{
		{
			desc:    "no token",
			tokens:  []tok.Token{},
			wantErr: true,
		},
		{
			desc: "not starting with identifier (\"::\")",
			tokens: []tok.Token{
				{Type: tok.AnnStart, Value: "::"},
			},
			wantErr: true,
		},
		{
			desc: "not starting with identifier (\"(\")",
			tokens: []tok.Token{
				{Type: tok.TupleStart, Value: "("},
			},
			wantErr: true,
		},
		{
			desc: "missing \")\"",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
			},
			wantErr: true,
		},
		{
			desc: "missing \")\" after expression",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.Identifier, Value: "bar"},
				{Type: tok.Comma, Value: ","},
			},
			wantErr: true,
		},
		{
			desc: "valid identifier",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
			},
			want: Annotation{
				Identifier: "foo",
			},
		},
		{
			desc: "valid empty call",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args:       []AnnExpr{},
			},
		},
		{
			desc: "valid call with one IntLit",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.IntLit, Value: "42"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralInt, Int: 42}}},
				},
			},
		},
		{
			desc: "valid call with multiple literal expressions",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.IntLit, Value: "42"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.Identifier, Value: "bar"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralInt, Int: 42}}},
					{Param: AnnParam{Kind: AnnParamVarID, String: "bar"}},
				},
			},
		},
		{
			desc: "valid nested annotation",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.IntLit, Value: "42"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.Identifier, Value: "bar"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.IntLit, Value: "1337"},
				{Type: tok.TupleEnd, Value: ")"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralInt, Int: 42}}},
					{Param: AnnParam{Kind: AnnParamAnnotation, Annotation: &Annotation{
						Identifier: "bar",
						Args: []AnnExpr{
							{Param: AnnParam{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralInt, Int: 1337}}},
						},
					}}},
				},
			},
		},
		{
			desc: "valid string-literal annotation mzn_path",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "mzn_path"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.StringLit, Value: `"foo/bar"`},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "mzn_path",
				Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamString, String: "foo/bar"}},
				},
			},
		},
		{
			desc: "valid string-literal annotation with escapes",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "mzn_path"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.StringLit, Value: `"a/b\"c\\d\ne"`},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "mzn_path",
				Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamString, String: "a/b\"c\\d\ne"}},
				},
			},
		},
		{
			desc: "valid array annotation parameter output_array",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "output_array"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "3"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.Range, Value: ".."},
				{Type: tok.IntLit, Value: "4"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "output_array",
				Args: []AnnExpr{
					{IsArray: true, Array: []AnnParam{
						{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 3}}}}},
						{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 4}}}}},
					}},
				},
			},
		},
		{
			desc: "valid nested seq_search with array annotation parameters",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "seq_search"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.Identifier, Value: "int_search"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.Identifier, Value: "x"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.Identifier, Value: "y"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.Identifier, Value: "first_fail"},
				{Type: tok.Comma, Value: ","},
				{Type: tok.Identifier, Value: "indomain_min"},
				{Type: tok.TupleEnd, Value: ")"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "seq_search",
				Args: []AnnExpr{
					{IsArray: true, Array: []AnnParam{
						{Kind: AnnParamAnnotation, Annotation: &Annotation{
							Identifier: "int_search",
							Args: []AnnExpr{
								{IsArray: true, Array: []AnnParam{
									{Kind: AnnParamVarID, String: "x"},
									{Kind: AnnParamVarID, String: "y"},
								}},
								{Param: AnnParam{Kind: AnnParamVarID, String: "first_fail"}},
								{Param: AnnParam{Kind: AnnParamVarID, String: "indomain_min"}},
							},
						}},
					}},
				},
			},
		},
		{
			desc: "valid empty array annotation parameter",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args: []AnnExpr{
					{IsArray: true, Array: []AnnParam{}},
				},
			},
		},
		{
			desc: "valid scalar argument foo(x)",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.Identifier, Value: "x"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args: []AnnExpr{
					{Param: AnnParam{Kind: AnnParamVarID, String: "x"}},
				},
			},
		},
		{
			desc: "valid single-element array argument foo([x])",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.Identifier, Value: "x"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			want: Annotation{
				Identifier: "foo",
				Args: []AnnExpr{
					{IsArray: true, Array: []AnnParam{{Kind: AnnParamVarID, String: "x"}}},
				},
			},
		},
		{
			desc: "invalid string literal in annotation",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "mzn_path"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.StringLit, Value: "unquoted"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			wantErr: true,
		},
		{
			desc: "missing comma between annotation parameters",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			wantErr: true,
		},
		{
			desc: "missing comma inside array annotation parameter",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.IntLit, Value: "2"},
				{Type: tok.ArrayEnd, Value: "]"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			wantErr: true,
		},
		{
			desc: "unclosed array annotation parameter",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.ArrayStart, Value: "["},
				{Type: tok.IntLit, Value: "1"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			wantErr: true,
		},
		{
			desc: "invalid nested annotation parameter",
			tokens: []tok.Token{
				{Type: tok.Identifier, Value: "foo"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.Identifier, Value: "bar"},
				{Type: tok.TupleStart, Value: "("},
				{Type: tok.Comma, Value: ","},
				{Type: tok.TupleEnd, Value: ")"},
				{Type: tok.TupleEnd, Value: ")"},
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseAnnotation(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseAnnotation(): want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseAnnotation(): want no error, got %s", gotErr)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("parseAnnotation(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParse_annotations(t *testing.T) {
	testParse(t, []testCase{
		{
			input: `var int: x :: mzn_path("foo/bar");`,
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable:   Variable{Type: VarTypeInt},
					Annotations: []Annotation{
						{
							Identifier: "mzn_path",
							Args: []AnnExpr{
								{Param: AnnParam{Kind: AnnParamString, String: "foo/bar"}},
							},
						},
					},
				},
			},
		},
		{
			input: `array [1..12] of var int: x :: output_array([1..3, 1..4]);`,
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable:   Variable{Type: VarTypeInt},
					Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 12}},
					Annotations: []Annotation{
						{
							Identifier: "output_array",
							Args: []AnnExpr{
								{IsArray: true, Array: []AnnParam{
									{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 3}}}}},
									{Kind: AnnParamLiteral, Literal: Literal{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 4}}}}},
								}},
							},
						},
					},
				},
			},
		},
		{
			input: `solve :: seq_search([int_search([x, y], first_fail, indomain_min)]) satisfy;`,
			want: instruction{
				SolveGoal: &SolveGoal{
					SolveMethod: SolveMethodSatisfy,
					Annotations: []Annotation{
						{
							Identifier: "seq_search",
							Args: []AnnExpr{
								{IsArray: true, Array: []AnnParam{
									{Kind: AnnParamAnnotation, Annotation: &Annotation{
										Identifier: "int_search",
										Args: []AnnExpr{
											{IsArray: true, Array: []AnnParam{
												{Kind: AnnParamVarID, String: "x"},
												{Kind: AnnParamVarID, String: "y"},
											}},
											{Param: AnnParam{Kind: AnnParamVarID, String: "first_fail"}},
											{Param: AnnParam{Kind: AnnParamVarID, String: "indomain_min"}},
										},
									}},
								}},
							},
						},
					},
				},
			},
		},
		{
			input: `var int: x :: foo([]);`,
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable:   Variable{Type: VarTypeInt},
					Annotations: []Annotation{
						{
							Identifier: "foo",
							Args:       []AnnExpr{{IsArray: true, Array: []AnnParam{}}},
						},
					},
				},
			},
		},
		{
			input: `var int: x :: foo(x);`,
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable:   Variable{Type: VarTypeInt},
					Annotations: []Annotation{
						{
							Identifier: "foo",
							Args:       []AnnExpr{{Param: AnnParam{Kind: AnnParamVarID, String: "x"}}},
						},
					},
				},
			},
		},
		{
			input: `var int: x :: foo([x]);`,
			want: instruction{
				VarDeclaration: &VarDeclaration{
					Identifier: "x",
					Variable:   Variable{Type: VarTypeInt},
					Annotations: []Annotation{
						{
							Identifier: "foo",
							Args:       []AnnExpr{{IsArray: true, Array: []AnnParam{{Kind: AnnParamVarID, String: "x"}}}},
						},
					},
				},
			},
		},
	})
}

func TestFindAndHasAnnotation(t *testing.T) {
	first := Annotation{
		Identifier: "defines_var",
		Args:       []AnnExpr{{Param: AnnParam{Kind: AnnParamVarID, String: "x"}}},
	}
	second := Annotation{
		Identifier: "defines_var",
		Args:       []AnnExpr{{Param: AnnParam{Kind: AnnParamVarID, String: "y"}}},
	}
	outputVar := Annotation{Identifier: "output_var"}

	testCases := []struct {
		desc   string
		anns   []Annotation
		id     string
		want   Annotation
		wantOK bool
	}{
		{
			desc: "nil slice",
			anns: nil,
			id:   "output_var",
		},
		{
			desc: "empty slice",
			anns: []Annotation{},
			id:   "output_var",
		},
		{
			desc: "not found",
			anns: []Annotation{outputVar},
			id:   "defines_var",
		},
		{
			desc:   "single match",
			anns:   []Annotation{outputVar},
			id:     "output_var",
			want:   outputVar,
			wantOK: true,
		},
		{
			desc:   "returns first match with arguments",
			anns:   []Annotation{outputVar, first, second},
			id:     "defines_var",
			want:   first,
			wantOK: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, gotOK := FindAnnotation(tc.anns, tc.id)
			if gotOK != tc.wantOK {
				t.Errorf("FindAnnotation(): ok = %v, want %v", gotOK, tc.wantOK)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("FindAnnotation(): mismatch (-want +got):\n%s", diff)
			}
			if has := HasAnnotation(tc.anns, tc.id); has != tc.wantOK {
				t.Errorf("HasAnnotation(): got %v, want %v", has, tc.wantOK)
			}
		})
	}
}

func TestParse_annotationScalarVsSingleElementArray(t *testing.T) {
	t.Parallel()

	scalarModel, err := ParseModel(strings.NewReader("var int: x :: foo(x);"))
	if err != nil {
		t.Fatalf("ParseModel(scalar): unexpected error: %v", err)
	}
	arrayModel, err := ParseModel(strings.NewReader("var int: x :: foo([x]);"))
	if err != nil {
		t.Fatalf("ParseModel(array): unexpected error: %v", err)
	}

	gotScalar := scalarModel.VarDeclarations[0].Annotations[0]
	gotArray := arrayModel.VarDeclarations[0].Annotations[0]

	wantScalar := Annotation{
		Identifier: "foo",
		Args:       []AnnExpr{{Param: AnnParam{Kind: AnnParamVarID, String: "x"}}},
	}
	wantArray := Annotation{
		Identifier: "foo",
		Args:       []AnnExpr{{IsArray: true, Array: []AnnParam{{Kind: AnnParamVarID, String: "x"}}}},
	}

	if diff := cmp.Diff(wantScalar, gotScalar); diff != "" {
		t.Errorf("foo(x) mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantArray, gotArray); diff != "" {
		t.Errorf("foo([x]) mismatch (-want +got):\n%s", diff)
	}
	if cmp.Equal(gotScalar, gotArray) {
		t.Errorf("foo(x) and foo([x]) produced identical ASTs: %+v", gotScalar)
	}
}

func TestParse_annotationVarIDVsStringLiteral(t *testing.T) {
	t.Parallel()

	varIDModel, err := ParseModel(strings.NewReader(`var int: x :: foo(x);`))
	if err != nil {
		t.Fatalf("ParseModel(varID): unexpected error: %v", err)
	}
	stringModel, err := ParseModel(strings.NewReader(`var int: x :: foo("x");`))
	if err != nil {
		t.Fatalf("ParseModel(string): unexpected error: %v", err)
	}

	gotVarID := varIDModel.VarDeclarations[0].Annotations[0]
	gotString := stringModel.VarDeclarations[0].Annotations[0]

	wantVarID := Annotation{
		Identifier: "foo",
		Args:       []AnnExpr{{Param: AnnParam{Kind: AnnParamVarID, String: "x"}}},
	}
	wantString := Annotation{
		Identifier: "foo",
		Args:       []AnnExpr{{Param: AnnParam{Kind: AnnParamString, String: "x"}}},
	}

	if diff := cmp.Diff(wantVarID, gotVarID); diff != "" {
		t.Errorf("foo(x) mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantString, gotString); diff != "" {
		t.Errorf(`foo("x") mismatch (-want +got):`+"\n%s", diff)
	}
	if cmp.Equal(gotVarID, gotString) {
		t.Errorf(`foo(x) and foo("x") produced identical ASTs: %+v`, gotVarID)
	}
}
