package fzn_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rhartert/gofzn/fzn"
)

const fullItemsModel = `
predicate fzn_all_different_int(array [int] of var int: x);
int: limit = 10;
array [1..2] of int: weights = [1, 2];
var 1..10: x;
var 1..10: y;
array [1..2] of var int: xs = [x, y];
constraint fzn_all_different_int(xs);
constraint int_le(x, limit);
solve maximize x;
`

func TestBaseHandler(t *testing.T) {
	testCases := []struct {
		desc    string
		handler fzn.Handler
	}{
		{desc: "value", handler: fzn.BaseHandler{}},
		{desc: "pointer", handler: &fzn.BaseHandler{}},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			if err := fzn.Parse(strings.NewReader(fullItemsModel), tc.handler); err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}
		})
	}
}

func TestBaseHandler_PartialEmbedder(t *testing.T) {
	t.Run("overrides constraint and solve goal callbacks", func(t *testing.T) {
		var got partialHandler
		if err := fzn.Parse(strings.NewReader(fullItemsModel), &got); err != nil {
			t.Fatalf("Parse() unexpected error: %v", err)
		}

		wantConstraints := []string{"fzn_all_different_int", "int_le"}
		if diff := cmp.Diff(wantConstraints, got.constraints); diff != "" {
			t.Errorf("constraints mismatch (-want +got):\n%s", diff)
		}

		wantSolveGoals := []fzn.SolveGoal{{
			SolveMethod: fzn.SolveMethodMaximize,
			Objective:   fzn.BasicExpr{Identifier: "x"},
		}}
		if diff := cmp.Diff(wantSolveGoals, got.solveGoals); diff != "" {
			t.Errorf("solveGoals mismatch (-want +got):\n%s", diff)
		}
	})

	t.Run("propagates error from overridden callback", func(t *testing.T) {
		wantErr := errors.New("stop at constraint")
		h := &partialHandler{constraintErr: wantErr}

		err := fzn.Parse(strings.NewReader(fullItemsModel), h)
		if !errors.Is(err, wantErr) {
			t.Fatalf("Parse() error = %v, want %v", err, wantErr)
		}
		if len(h.solveGoals) != 0 {
			t.Errorf("HandleSolveGoal called after constraint error: got %d goals", len(h.solveGoals))
		}
	})
}

type partialHandler struct {
	fzn.BaseHandler
	constraints   []string
	solveGoals    []fzn.SolveGoal
	constraintErr error
}

func (h *partialHandler) HandleConstraint(c fzn.Constraint) error {
	if h.constraintErr != nil {
		return h.constraintErr
	}
	h.constraints = append(h.constraints, c.Identifier)
	return nil
}

func (h *partialHandler) HandleSolveGoal(s fzn.SolveGoal) error {
	h.solveGoals = append(h.solveGoals, s)
	return nil
}

type valueEmbedder struct {
	fzn.BaseHandler
}

var _ fzn.Handler = valueEmbedder{}
