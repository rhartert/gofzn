package fzn_test

import (
	"fmt"
	"log"
	"strings"

	"github.com/rhartert/gofzn/fzn"
)

func ExampleParseModel() {
	input := `
% Simple optimization model
array [1..2] of int: weights = [400, 450];
var 0..3: b :: output_var;
var 0..6: c :: output_var;
var 0..5000: profit :: is_defined_var;
constraint int_lin_eq([400, 450, -1], [b, c, profit], 0) :: defines_var(profit);
solve maximize profit;
`
	model, err := fzn.ParseModel(strings.NewReader(input))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("params=%d vars=%d constraints=%d solve=%s %s\n",
		len(model.ParamDeclarations),
		len(model.VarDeclarations),
		len(model.Constraints),
		model.SolveGoals[0].SolveMethod,
		model.SolveGoals[0].Objective.Identifier,
	)
	// Output:
	// params=1 vars=3 constraints=1 solve=SolveMethodMaximize profit
}

type summaryHandler struct {
	predicates  int
	params      int
	vars        int
	constraints int
	solveGoals  int
}

func (h *summaryHandler) HandlePredicate(*fzn.Predicate) error {
	h.predicates++
	return nil
}

func (h *summaryHandler) HandleParamDeclaration(*fzn.ParamDeclaration) error {
	h.params++
	return nil
}

func (h *summaryHandler) HandleVarDeclaration(*fzn.VarDeclaration) error {
	h.vars++
	return nil
}

func (h *summaryHandler) HandleConstraint(*fzn.Constraint) error {
	h.constraints++
	return nil
}

func (h *summaryHandler) HandleSolveGoal(*fzn.SolveGoal) error {
	h.solveGoals++
	return nil
}

func ExampleParse() {
	input := `
predicate fzn_all_different_int(array [int] of var int: x);
var 1..3: x;
var 1..3: y;
constraint fzn_all_different_int([x, y]);
solve satisfy;
`
	var h summaryHandler
	if err := fzn.Parse(strings.NewReader(input), &h); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("predicates=%d params=%d vars=%d constraints=%d solves=%d\n",
		h.predicates, h.params, h.vars, h.constraints, h.solveGoals)
	// Output:
	// predicates=1 params=0 vars=2 constraints=1 solves=1
}
