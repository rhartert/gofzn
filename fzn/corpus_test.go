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

func (h *countingHandler) HandlePredicate(Predicate) error {
	h.summary.Predicates++
	return nil
}

func (h *countingHandler) HandleParamDeclaration(ParamDeclaration) error {
	h.summary.ParamDeclarations++
	return nil
}

func (h *countingHandler) HandleVarDeclaration(VarDeclaration) error {
	h.summary.VarDeclarations++
	return nil
}

func (h *countingHandler) HandleConstraint(Constraint) error {
	h.summary.Constraints++
	return nil
}

func (h *countingHandler) HandleSolveGoal(s SolveGoal) error {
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
						VarType:    VarTypeInt,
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
				Literals:   []Literal{{Kind: LiteralBool, Bool: true}},
			},
			{
				Identifier: "p_int",
				Type:       ParTypeInt,
				Literals:   []Literal{{Kind: LiteralInt, Int: 16}},
			},
			{
				Identifier: "p_oct",
				Type:       ParTypeInt,
				Literals:   []Literal{{Kind: LiteralInt, Int: -7}},
			},
			{
				Identifier: "p_float_sci",
				Type:       ParTypeFloat,
				Literals:   []Literal{{Kind: LiteralFloat, Float: 1e5}},
			},
			{
				Identifier: "p_float_exp",
				Type:       ParTypeFloat,
				Literals:   []Literal{{Kind: LiteralFloat, Float: 42.0}},
			},
			{
				Identifier: "p_set_empty",
				Type:       ParTypeSetOfInt,
				Literals:   []Literal{{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{}}}},
			},
			{
				Identifier: "p_set_range",
				Type:       ParTypeSetOfInt,
				Literals:   []Literal{{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 5}}}}},
			},
			{
				Identifier: "p_set_discrete",
				Type:       ParTypeSetOfInt,
				Literals:   []Literal{{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 1}, {Min: 3, Max: 3}, {Min: 5, Max: 5}}}}},
			},
			{
				Identifier: "pa_bool",
				Type:       ParTypeBool,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				Literals:   []Literal{{Kind: LiteralBool, Bool: true}, {Kind: LiteralBool, Bool: false}},
			},
			{
				Identifier: "pa_int",
				Type:       ParTypeInt,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				Literals:   []Literal{{Kind: LiteralInt, Int: -1}, {Kind: LiteralInt, Int: 42}},
			},
			{
				Identifier: "pa_float",
				Type:       ParTypeFloat,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
				Literals:   []Literal{{Kind: LiteralFloat, Float: 0.25}, {Kind: LiteralFloat, Float: 0.01}},
			},
			{
				Identifier: "pa_set",
				Type:       ParTypeSetOfInt,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 3}},
				Literals: []Literal{
					{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{}}},
					{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 1, Max: 2}}}},
					{Kind: LiteralSetInt, SetInt: &SetIntLit{Ranges: []IntRange{{Min: 2, Max: 2}, {Min: 4, Max: 4}}}},
				},
			},
		},
		VarDeclarations: []VarDeclaration{
			{
				Identifier:  "vb",
				Variable:    Variable{Type: VarTypeBool},
				Annotations: []Annotation{{Identifier: "output_var"}},
				Exprs:       []BasicExpr{{Literal: Literal{Kind: LiteralBool, Bool: false}}},
			},
			{
				Identifier: "vi",
				Variable:   Variable{Type: VarTypeInt},
			},
			{
				Identifier: "vi_alias",
				Variable:   Variable{Type: VarTypeInt},
				Exprs:      []BasicExpr{{Identifier: "vi"}},
			},
			{
				Identifier: "vr",
				Variable: Variable{
					Type:      VarTypeInt,
					IntDomain: []IntRange{{Min: 1, Max: 5}},
				},
				Annotations: []Annotation{{Identifier: "output_var"}},
			},
			{
				Identifier: "vd",
				Variable: Variable{
					Type:      VarTypeInt,
					IntDomain: []IntRange{{Min: 1, Max: 1}, {Min: 3, Max: 3}, {Min: 5, Max: 5}},
				},
			},
			{
				Identifier: "vf",
				Variable:   Variable{Type: VarTypeFloat},
			},
			{
				Identifier: "vfr",
				Variable: Variable{
					Type:        VarTypeFloat,
					FloatDomain: []FloatRange{{Min: 0.1, Max: 0.5}},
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
					IntDomain: []IntRange{{Min: 1, Max: 5}},
				},
			},
			{
				Identifier: "vsd",
				Variable: Variable{
					Type:      VarTypeSetOfInt,
					IntDomain: []IntRange{{Min: 1, Max: 1}, {Min: 3, Max: 3}},
				},
			},
			{
				Identifier: "vse",
				Variable: Variable{
					Type:      VarTypeSetOfInt,
					IntDomain: []IntRange{},
				},
			},
			{
				Identifier: "_objective",
				Variable: Variable{
					Type:      VarTypeInt,
					IntDomain: []IntRange{{Min: 0, Max: 100}},
				},
				Annotations: []Annotation{{Identifier: "is_defined_var"}},
			},
			{
				Identifier: "vx",
				Variable:   Variable{Type: VarTypeInt},
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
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
				Exprs: []BasicExpr{{Identifier: "vi"}, {Identifier: "vr"}},
			},
		},
		Constraints: []Constraint{
			{
				Identifier: "full_pred",
				Expressions: []Expr{
					{Basic: BasicExpr{Identifier: "pa_int"}},
					{IsArray: true, Array: []BasicExpr{{Identifier: "vi"}, {Identifier: "vr"}}},
					{Basic: BasicExpr{Identifier: "vsr"}},
					{Basic: BasicExpr{Identifier: "p_set_range"}},
					{Basic: BasicExpr{Identifier: "p_bool"}},
					{Basic: BasicExpr{Identifier: "p_float_sci"}},
					{Basic: BasicExpr{Identifier: "p_int"}},
				},
				Annotations: []Annotation{
					{
						Identifier: "defines_var",
						Args: []AnnExpr{
							{Param: AnnParam{Kind: AnnParamVarID, String: "_objective"}},
						},
					},
					{
						Identifier: "mzn_path",
						Args: []AnnExpr{
							{Param: AnnParam{Kind: AnnParamString, String: "model.mzn|12|5"}},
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
						Args: []AnnExpr{
							{IsArray: true, Array: []AnnParam{
								{
									Kind: AnnParamAnnotation,
									Annotation: &Annotation{
										Identifier: "int_search",
										Args: []AnnExpr{
											{IsArray: true, Array: []AnnParam{
												{Kind: AnnParamVarID, String: "vi"},
												{Kind: AnnParamVarID, String: "vr"},
											}},
											{Param: AnnParam{Kind: AnnParamVarID, String: "first_fail"}},
											{Param: AnnParam{Kind: AnnParamVarID, String: "indomain_min"}},
										},
									},
								},
							}},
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
		wantCoeffs[i] = Literal{Kind: LiteralInt, Int: v}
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
					{Identifier: "xs", Array: &Array{}, VarType: VarTypeInt},
					{Identifier: "s", VarType: VarTypeInt},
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
					Type:      VarTypeInt,
					IntDomain: []IntRange{{Min: 0, Max: 1000000}},
				},
				Annotations: []Annotation{{Identifier: "output_var"}},
			},
		},
		Constraints: []Constraint{
			{
				Identifier: "big_sum",
				Expressions: []Expr{
					{Basic: BasicExpr{Identifier: "coeffs"}},
					{IsArray: true, Array: []BasicExpr{{Identifier: "total"}}},
					{Basic: BasicExpr{Identifier: "total"}},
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
