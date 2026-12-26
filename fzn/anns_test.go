package fzn

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rhartert/gofzn/fzn/tok"
	"github.com/rhartert/ptr"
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
				Parameters: [][]AnnParam{},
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
				Parameters: [][]AnnParam{{{
					Literal: &Literal{
						Int: ptr.Of(42),
					},
				}}},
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
				Parameters: [][]AnnParam{
					{{Literal: &Literal{Int: ptr.Of(42)}}},
					{{VarID: ptr.Of("bar")}},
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
				Parameters: [][]AnnParam{
					{{Literal: &Literal{Int: ptr.Of(42)}}},
					{{Annotation: &Annotation{
						Identifier: "bar",
						Parameters: [][]AnnParam{{
							{Literal: &Literal{Int: ptr.Of(1337)}},
						}},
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
				Parameters: [][]AnnParam{
					{{StringLit: ptr.Of("foo/bar")}},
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
				Parameters: [][]AnnParam{
					{{StringLit: ptr.Of("a/b\"c\\d\ne")}},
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
				Parameters: [][]AnnParam{
					{
						{Literal: &Literal{SetInt: &SetIntLit{Values: [][]int{{1, 3}}}}},
						{Literal: &Literal{SetInt: &SetIntLit{Values: [][]int{{1, 4}}}}},
					},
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
				Parameters: [][]AnnParam{
					{{Annotation: &Annotation{
						Identifier: "int_search",
						Parameters: [][]AnnParam{
							{{VarID: ptr.Of("x")}, {VarID: ptr.Of("y")}},
							{{VarID: ptr.Of("first_fail")}},
							{{VarID: ptr.Of("indomain_min")}},
						},
					}}},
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
				Parameters: [][]AnnParam{
					{},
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
					Variable:   Variable{Type: VarTypeIntRange},
					Annotations: []Annotation{
						{
							Identifier: "mzn_path",
							Parameters: [][]AnnParam{
								{{StringLit: ptr.Of("foo/bar")}},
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
					Variable:   Variable{Type: VarTypeIntRange},
					Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 12}},
					Annotations: []Annotation{
						{
							Identifier: "output_array",
							Parameters: [][]AnnParam{
								{
									{Literal: &Literal{SetInt: &SetIntLit{Values: [][]int{{1, 3}}}}},
									{Literal: &Literal{SetInt: &SetIntLit{Values: [][]int{{1, 4}}}}},
								},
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
							Parameters: [][]AnnParam{
								{{Annotation: &Annotation{
									Identifier: "int_search",
									Parameters: [][]AnnParam{
										{{VarID: ptr.Of("x")}, {VarID: ptr.Of("y")}},
										{{VarID: ptr.Of("first_fail")}},
										{{VarID: ptr.Of("indomain_min")}},
									},
								}}},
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
					Variable:   Variable{Type: VarTypeIntRange},
					Annotations: []Annotation{
						{
							Identifier: "foo",
							Parameters: [][]AnnParam{{}},
						},
					},
				},
			},
		},
	})
}
