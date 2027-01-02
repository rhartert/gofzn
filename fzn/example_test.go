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
int: flour_limit = 4000;
array [1..2] of int: weights = [400, 450];
var 0..3: b :: output_var;
var 0..6: c :: output_var;
var 0..5000: profit :: is_defined_var;
array [1..2] of var int: cakes = [b, c];
constraint int_lin_eq([400, 450, -1], [b, c, profit], 0) :: defines_var(profit);
solve maximize profit;
`
	model, err := fzn.ParseModel(strings.NewReader(input))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("params=%d paramArrays=%d vars=%d varArrays=%d constraints=%d solve=%s %s\n",
		len(model.Params),
		len(model.ParamArrays),
		len(model.Vars),
		len(model.VarArrays),
		len(model.Constraints),
		model.SolveGoals[0].SolveMethod,
		model.SolveGoals[0].Objective.Identifier,
	)
	// Output:
	// params=1 paramArrays=1 vars=3 varArrays=1 constraints=1 solve=SolveMethodMaximize profit
}

type summaryHandler struct {
	fzn.BaseHandler
	vars        int
	constraints int
}

func (h *summaryHandler) HandleVar(fzn.Var) error {
	h.vars++
	return nil
}

func (h *summaryHandler) HandleConstraint(fzn.Constraint) error {
	h.constraints++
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

	fmt.Printf("vars=%d constraints=%d\n", h.vars, h.constraints)
	// Output:
	// vars=2 constraints=1
}

type solveGoalHandler struct {
	fzn.BaseHandler
	goal fzn.SolveGoal
}

func (h *solveGoalHandler) HandleSolveGoal(s fzn.SolveGoal) error {
	h.goal = s
	return nil
}

func ExampleBaseHandler() {
	input := `
var 0..10: x;
solve maximize x;
`
	var h solveGoalHandler
	if err := fzn.Parse(strings.NewReader(input), &h); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s %s\n", h.goal.SolveMethod, h.goal.Objective.Identifier)
	// Output:
	// SolveMethodMaximize x
}
