package fzn_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rhartert/gofzn/fzn"
)

func TestParse_errStop(t *testing.T) {
	testCases := []struct {
		desc      string
		input     string
		stopOn    string
		wantCalls []string
	}{
		{
			desc:      "HandlePredicate",
			input:     "predicate p(var int: x);\ninvalid syntax here;\n",
			stopOn:    "predicate",
			wantCalls: []string{"predicate:p"},
		},
		{
			desc:      "HandleParam",
			input:     "predicate p(var int: x);\nint: a = 1;\ninvalid syntax here;\n",
			stopOn:    "param",
			wantCalls: []string{"predicate:p", "param:a"},
		},
		{
			desc:      "HandleParamArray",
			input:     "int: a = 1;\narray [1..2] of int: as = [1, 2];\ninvalid syntax here;\n",
			stopOn:    "param_array",
			wantCalls: []string{"param:a", "param_array:as"},
		},
		{
			desc:      "HandleVar",
			input:     "int: a = 1;\nvar 1..3: x;\ninvalid syntax here;\n",
			stopOn:    "var",
			wantCalls: []string{"param:a", "var:x"},
		},
		{
			desc:      "HandleVarArray",
			input:     "var 1..3: x;\narray [1..1] of var int: xs = [x];\ninvalid syntax here;\n",
			stopOn:    "var_array",
			wantCalls: []string{"var:x", "var_array:xs"},
		},
		{
			desc:      "HandleConstraint",
			input:     "var 1..3: x;\nconstraint p(x);\ninvalid syntax here;\n",
			stopOn:    "constraint",
			wantCalls: []string{"var:x", "constraint:p"},
		},
		{
			desc:      "HandleSolveGoal",
			input:     "var 1..3: x;\nsolve satisfy;\ninvalid syntax here;\n",
			stopOn:    "solve",
			wantCalls: []string{"var:x", "solve:SolveMethodSatisfy"},
		},
	}

	stopErrors := []struct {
		desc string
		err  error
	}{
		{desc: "direct", err: fzn.ErrStop},
		{desc: "wrapped", err: fmt.Errorf("early exit: %w", fzn.ErrStop)},
	}

	for _, tc := range testCases {
		for _, se := range stopErrors {
			t.Run(tc.desc+"/"+se.desc, func(t *testing.T) {
				h := &stopHandler{stopOn: tc.stopOn, err: se.err}
				if err := fzn.Parse(strings.NewReader(tc.input), h); err != nil {
					t.Fatalf("Parse(): want nil error, got %v", err)
				}
				if diff := cmp.Diff(tc.wantCalls, h.calls); diff != "" {
					t.Errorf("Parse() handler calls mismatch (-want +got):\n%s", diff)
				}
			})
		}
	}
}

type stopHandler struct {
	stopOn string
	err    error
	calls  []string
}

func (h *stopHandler) record(kind, id string) error {
	h.calls = append(h.calls, kind+":"+id)
	if kind == h.stopOn {
		return h.err
	}
	return nil
}

func (h *stopHandler) HandlePredicate(p fzn.Predicate) error {
	return h.record("predicate", p.Identifier)
}

func (h *stopHandler) HandleParam(p fzn.Param) error {
	return h.record("param", p.Identifier)
}

func (h *stopHandler) HandleParamArray(p fzn.ParamArray) error {
	return h.record("param_array", p.Identifier)
}

func (h *stopHandler) HandleVar(v fzn.Var) error {
	return h.record("var", v.Identifier)
}

func (h *stopHandler) HandleVarArray(v fzn.VarArray) error {
	return h.record("var_array", v.Identifier)
}

func (h *stopHandler) HandleConstraint(c fzn.Constraint) error {
	return h.record("constraint", c.Identifier)
}

func (h *stopHandler) HandleSolveGoal(s fzn.SolveGoal) error {
	return h.record("solve", s.SolveMethod.String())
}
