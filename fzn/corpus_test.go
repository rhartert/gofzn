package fzn

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func testPtr[T any](v T) *T {
	return &v
}

type modelSummary struct {
	Predicates        int
	ParamDeclarations int
	VarDeclarations   int
	Constraints       int
	SolveGoals        int
	SolveMethod       SolveMethod
}

type countingHandler struct {
	summary modelSummary
}

func (h *countingHandler) HandlePredicate(*Predicate) error {
	h.summary.Predicates++
	return nil
}

func (h *countingHandler) HandleParamDeclaration(*ParamDeclaration) error {
	h.summary.ParamDeclarations++
	return nil
}

func (h *countingHandler) HandleVarDeclaration(*VarDeclaration) error {
	h.summary.VarDeclarations++
	return nil
}

func (h *countingHandler) HandleConstraint(*Constraint) error {
	h.summary.Constraints++
	return nil
}

func (h *countingHandler) HandleSolveGoal(s *SolveGoal) error {
	h.summary.SolveGoals++
	h.summary.SolveMethod = s.SolveMethod
	return nil
}

func TestCorpus_allFiles(t *testing.T) {
	t.Parallel()

	wantSummaries := map[string]modelSummary{
		"all_constructs.fzn": {
			Predicates:        1,
			ParamDeclarations: 12,
			VarDeclarations:   13,
			Constraints:       1,
			SolveGoals:        1,
			SolveMethod:       SolveMethodMinimize,
		},
		"cakes.fzn": {
			ParamDeclarations: 3,
			VarDeclarations:   3,
			Constraints:       4,
			SolveGoals:        1,
			SolveMethod:       SolveMethodMaximize,
		},
		"cakes_inline.fzn": {
			ParamDeclarations: 3,
			VarDeclarations:   3,
			Constraints:       4,
			SolveGoals:        1,
			SolveMethod:       SolveMethodMaximize,
		},
		"knapsack_float.fzn": {
			Predicates:        1,
			ParamDeclarations: 5,
			VarDeclarations:   9,
			Constraints:       2,
			SolveGoals:        1,
			SolveMethod:       SolveMethodMinimize,
		},
		"nqueens.fzn": {
			Predicates:        1,
			ParamDeclarations: 3,
			VarDeclarations:   13,
			Constraints:       11,
			SolveGoals:        1,
			SolveMethod:       SolveMethodSatisfy,
		},
		"set_cover.fzn": {
			Predicates:        2,
			ParamDeclarations: 4,
			VarDeclarations:   7,
			Constraints:       3,
			SolveGoals:        1,
			SolveMethod:       SolveMethodMaximize,
		},
	}

	files, err := filepath.Glob(filepath.Join("testdata", "*.fzn"))
	if err != nil {
		t.Fatalf("filepath.Glob(): %v", err)
	}
	if len(files) == 0 {
		t.Fatal("expected at least one .fzn file in testdata/")
	}

	for _, file := range files {
		base := filepath.Base(file)
		t.Run(base, func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatalf("os.ReadFile(%q): %v", file, err)
			}

			gotModel, err := ParseModel(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("ParseModel(%q): unexpected error: %v", file, err)
			}

			gotSummary := modelSummary{
				Predicates:        len(gotModel.Predicates),
				ParamDeclarations: len(gotModel.ParamDeclarations),
				VarDeclarations:   len(gotModel.VarDeclarations),
				Constraints:       len(gotModel.Constraints),
				SolveGoals:        len(gotModel.SolveGoals),
			}
			if len(gotModel.SolveGoals) > 0 {
				gotSummary.SolveMethod = gotModel.SolveGoals[len(gotModel.SolveGoals)-1].SolveMethod
			}

			if want, ok := wantSummaries[base]; ok {
				if diff := cmp.Diff(want, gotSummary); diff != "" {
					t.Errorf("ParseModel(%q) summary mismatch (-want +got):\n%s", file, diff)
				}
			}

			var h countingHandler
			if err := Parse(bytes.NewReader(data), &h); err != nil {
				t.Fatalf("Parse(%q): unexpected error: %v", file, err)
			}
			if diff := cmp.Diff(gotSummary, h.summary); diff != "" {
				t.Errorf("Parse(%q) vs ParseModel summary mismatch (-want +got):\n%s", file, diff)
			}
		})
	}
}

func TestCorpus_allConstructs(t *testing.T) {
	t.Parallel()

	f, err := os.Open(filepath.Join("testdata", "all_constructs.fzn"))
	if err != nil {
		t.Fatalf("os.Open(): %v", err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			t.Errorf("Close(): %v", closeErr)
		}
	}()

	got, err := ParseModel(f)
	if err != nil {
		t.Fatalf("ParseModel(): unexpected error: %v", err)
	}

	want := &Model{
		Predicates: []Predicate{
			{
				Identifier: "full_pred",
				Parameters: []PredParam{
					{
						Identifier: "fixed_par",
						Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
						ParType:    ParTypeInt,
					},
					{
						Identifier: "open_var",
						Array:      &Array{},
						VarType:    VarTypeIntRange,
					},
					{Identifier: "vs", VarType: VarTypeSetOfInt},
					{Identifier: "ps", ParType: ParTypeSetOfInt},
					{Identifier: "pb", ParType: ParTypeBool},
					{Identifier: "pf", ParType: ParTypeFloat},
					{Identifier: "pi", ParType: ParTypeInt},
				},
			},
		},
		ParamDeclarations: []ParamDeclaration{
			{
				Identifier: "p_bool",
				Type:       ParTypeBool,
				Literals:   []Literal{{Bool: testPtr(true)}},
			},
			{
				Identifier: "p_int",
				Type:       ParTypeInt,
				Literals:   []Literal{{Int: testPtr(16)}},
			},
			{
				Identifier: "p_oct",
				Type:       ParTypeInt,
				Literals:   []Literal{{Int: testPtr(-7)}},
			},
			{
				Identifier: "p_float_sci",
				Type:       ParTypeFloat,
				Literals:   []Literal{{Float: testPtr(1e5)}},
			},
			{
				Identifier: "p_float_exp",
				Type:       ParTypeFloat,
				Literals:   []Literal{{Float: testPtr(42.0)}},
			},
			{
				Identifier: "p_set_empty",
				Type:       ParTypeSetOfInt,
				Literals:   []Literal{{SetInt: &SetIntLit{Values: [][]int{}}}},
			},
			{
				Identifier: "p_set_range",
				Type:       ParTypeSetOfInt,
				Literals:   []Literal{{SetInt: &SetIntLit{Values: [][]int{{1, 5}}}}},
			},
			{
				Identifier: "p_set_discrete",
				Type:       ParTypeSetOfInt,
				Literals:   []Literal{{SetInt: &SetIntLit{Values: [][]int{{1, 1}, {3, 3}, {5, 5}}}}},
			},
			{
				Identifier: "pa_bool",
				Type:       ParTypeBool,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				Literals:   []Literal{{Bool: testPtr(true)}, {Bool: testPtr(false)}},
			},
			{
				Identifier: "pa_int",
				Type:       ParTypeInt,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				Literals:   []Literal{{Int: testPtr(-1)}, {Int: testPtr(42)}},
			},
			{
				Identifier: "pa_float",
				Type:       ParTypeFloat,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				Literals:   []Literal{{Float: testPtr(0.25)}, {Float: testPtr(0.01)}},
			},
			{
				Identifier: "pa_set",
				Type:       ParTypeSetOfInt,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 3}},
				Literals: []Literal{
					{SetInt: &SetIntLit{Values: [][]int{}}},
					{SetInt: &SetIntLit{Values: [][]int{{1, 2}}}},
					{SetInt: &SetIntLit{Values: [][]int{{2, 2}, {4, 4}}}},
				},
			},
		},
		VarDeclarations: []VarDeclaration{
			{
				Identifier:  "vb",
				Variable:    Variable{Type: VarTypeBool},
				Annotations: []Annotation{{Identifier: "output_var"}},
				Exprs:       []BasicExpr{{Literal: Literal{Bool: testPtr(false)}}},
			},
			{
				Identifier: "vi",
				Variable:   Variable{Type: VarTypeIntRange},
			},
			{
				Identifier: "vi_alias",
				Variable:   Variable{Type: VarTypeIntRange},
				Exprs:      []BasicExpr{{Identifier: "vi"}},
			},
			{
				Identifier: "vr",
				Variable: Variable{
					Type:      VarTypeIntRange,
					IntDomain: &SetIntLit{Values: [][]int{{1, 5}}},
				},
				Annotations: []Annotation{{Identifier: "output_var"}},
			},
			{
				Identifier: "vd",
				Variable: Variable{
					Type:      VarTypeIntSet,
					IntDomain: &SetIntLit{Values: [][]int{{1, 1}, {3, 3}, {5, 5}}},
				},
			},
			{
				Identifier: "vf",
				Variable:   Variable{Type: VarTypeFloatRange},
			},
			{
				Identifier: "vfr",
				Variable: Variable{
					Type:        VarTypeFloatRange,
					FloatDomain: &SetFloatLit{Values: [][]float64{{0.1, 0.5}}},
				},
			},
			{
				Identifier: "vsi",
				Variable:   Variable{Type: VarTypeSetOfInt},
			},
			{
				Identifier: "vsr",
				Variable: Variable{
					Type:      VarTypeSetOfInt,
					IntDomain: &SetIntLit{Values: [][]int{{1, 5}}},
				},
			},
			{
				Identifier: "vsd",
				Variable: Variable{
					Type:      VarTypeSetOfInt,
					IntDomain: &SetIntLit{Values: [][]int{{1, 1}, {3, 3}}},
				},
			},
			{
				Identifier: "vse",
				Variable: Variable{
					Type:      VarTypeSetOfInt,
					IntDomain: &SetIntLit{Values: [][]int{}},
				},
			},
			{
				Identifier: "_objective",
				Variable: Variable{
					Type:      VarTypeIntRange,
					IntDomain: &SetIntLit{Values: [][]int{{0, 100}}},
				},
				Annotations: []Annotation{{Identifier: "is_defined_var"}},
			},
			{
				Identifier: "vx",
				Variable:   Variable{Type: VarTypeIntRange},
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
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
				Exprs: []BasicExpr{{Identifier: "vi"}, {Identifier: "vr"}},
			},
		},
		Constraints: []Constraint{
			{
				Identifier: "full_pred",
				Expressions: []Expr{
					{Expr: testPtr(BasicExpr{Identifier: "pa_int"})},
					{Exprs: []BasicExpr{{Identifier: "vi"}, {Identifier: "vr"}}},
					{Expr: testPtr(BasicExpr{Identifier: "vsr"})},
					{Expr: testPtr(BasicExpr{Identifier: "p_set_range"})},
					{Expr: testPtr(BasicExpr{Identifier: "p_bool"})},
					{Expr: testPtr(BasicExpr{Identifier: "p_float_sci"})},
					{Expr: testPtr(BasicExpr{Identifier: "p_int"})},
				},
				Annotations: []Annotation{
					{
						Identifier: "defines_var",
						Parameters: [][]AnnParam{
							{{VarID: testPtr("_objective")}},
						},
					},
					{
						Identifier: "mzn_path",
						Parameters: [][]AnnParam{
							{{StringLit: testPtr("model.mzn|12|5")}},
						},
					},
				},
			},
		},
		SolveGoals: []SolveGoal{
			{
				SolveMethod: SolveMethodMinimize,
				Objective:   BasicExpr{Identifier: "_objective"},
				Annotations: []Annotation{
					{
						Identifier: "seq_search",
						Parameters: [][]AnnParam{
							{
								{
									Annotation: &Annotation{
										Identifier: "int_search",
										Parameters: [][]AnnParam{
											{{VarID: testPtr("vi")}, {VarID: testPtr("vr")}},
											{{VarID: testPtr("first_fail")}},
											{{VarID: testPtr("indomain_min")}},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseModel(all_constructs.fzn): mismatch (-want +got):\n%s", diff)
	}
}

func TestCorpus_largeSingleLineModel(t *testing.T) {
	t.Parallel()

	// Build a single-line FlatZinc model exceeding 100 KiB (well beyond
	// bufio.MaxScanTokenSize of 64 KiB) with multiple statements on one line.
	const numTerms = 25000
	var b strings.Builder
	b.Grow(numTerms * 12)

	b.WriteString("predicate big_sum(array [int] of int: cs, array [int] of var int: xs, var int: s); ")
	fmt.Fprintf(&b, "array [1..%d] of int: coeffs = [", numTerms)
	wantCoeffs := make([]Literal, numTerms)
	for i := 0; i < numTerms; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		v := i + 1
		fmt.Fprintf(&b, "%d", v)
		wantCoeffs[i] = Literal{Int: testPtr(v)}
	}
	b.WriteString("]; var 0..1000000: total :: output_var; ")
	b.WriteString("constraint big_sum(coeffs, [total], total); ")
	b.WriteString("solve minimize total;")

	input := b.String()
	if len(input) <= 100*1024 {
		t.Fatalf("expected single-line input > 100 KiB, got %d bytes", len(input))
	}
	if strings.ContainsRune(input, '\n') {
		t.Fatal("expected single-line input with no newlines")
	}

	got, err := ParseModel(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseModel() on %d-byte single-line model failed: %v", len(input), err)
	}

	want := &Model{
		Predicates: []Predicate{
			{
				Identifier: "big_sum",
				Parameters: []PredParam{
					{Identifier: "cs", Array: &Array{}, ParType: ParTypeInt},
					{Identifier: "xs", Array: &Array{}, VarType: VarTypeIntRange},
					{Identifier: "s", VarType: VarTypeIntRange},
				},
			},
		},
		ParamDeclarations: []ParamDeclaration{
			{
				Identifier: "coeffs",
				Type:       ParTypeInt,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: numTerms}},
				Literals:   wantCoeffs,
			},
		},
		VarDeclarations: []VarDeclaration{
			{
				Identifier: "total",
				Variable: Variable{
					Type:      VarTypeIntRange,
					IntDomain: &SetIntLit{Values: [][]int{{0, 1000000}}},
				},
				Annotations: []Annotation{{Identifier: "output_var"}},
			},
		},
		Constraints: []Constraint{
			{
				Identifier: "big_sum",
				Expressions: []Expr{
					{Expr: testPtr(BasicExpr{Identifier: "coeffs"})},
					{Exprs: []BasicExpr{{Identifier: "total"}}},
					{Expr: testPtr(BasicExpr{Identifier: "total"})},
				},
			},
		},
		SolveGoals: []SolveGoal{
			{
				SolveMethod: SolveMethodMinimize,
				Objective:   BasicExpr{Identifier: "total"},
			},
		},
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseModel() large single-line mismatch (-want +got):\n%s", diff)
	}
}
