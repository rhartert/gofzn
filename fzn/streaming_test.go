package fzn

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/rhartert/gofzn/fzn/tok"
)

func TestParse_multilineAndComments(t *testing.T) {
	testCases := []struct {
		desc    string
		input   string
		want    *Model
		wantErr bool
	}{
		{
			desc: "multi-line predicate, param, var, constraint, solve with comments and string semicolons",
			input: `% header comment ; with semicolon and "quote
predicate
  my_pred(
    % comment before param
    var int: x,
    array [int] of var int: ys % trailing param comment
  );

array [1..2] of
  int: coeffs = [
    10, % first coeff ; ignored
    20
  ];

var 1..5: x
  :: mzn_path("dir/file;name\"quoted\\;end%notcomment\\")
  :: output_var
  = 3;

constraint
  my_pred(
    x,
    [x, 2]
  )
  :: domain; % end-of-line comment

solve
  :: seq_search([
    int_search([x], first_fail, indomain_min)
  ])
  minimize
    x;
% trailing comment without newline or semicolon`,
			want: &Model{
				Predicates: []Predicate{
					{
						Identifier: "my_pred",
						Parameters: []PredParam{
							{Identifier: "x", VarType: VarTypeInt},
							{Identifier: "ys", IsArray: true, VarType: VarTypeInt},
						},
					},
				},
				ParamArrays: []ParamArray{
					{
						Identifier: "coeffs",
						Type:       ParTypeInt,
						IndexSet:   IndexSet{Start: 1, End: 2},
						Values:     []Literal{{Kind: LiteralInt, Int: 10}, {Kind: LiteralInt, Int: 20}},
					},
				},
				Vars: []Var{
					{
						Identifier: "x",
						Variable: Variable{
							Type:      VarTypeInt,
							IntDomain: []IntRange{{Min: 1, Max: 5}},
						},
						Annotations: []Annotation{
							{
								Identifier: "mzn_path",
								Args: []AnnExpr{
									{Param: AnnParam{Kind: AnnParamString, String: `dir/file;name"quoted\;end%notcomment\`}},
								},
							},
							{Identifier: "output_var"},
						},
						Value: &BasicExpr{Literal: Literal{Kind: LiteralInt, Int: 3}},
					},
				},
				Constraints: []Constraint{
					{
						Identifier: "my_pred",
						Expressions: []Expr{
							{Basic: BasicExpr{Identifier: "x"}},
							{IsArray: true, Array: []BasicExpr{{Identifier: "x"}, {Literal: Literal{Kind: LiteralInt, Int: 2}}}},
						},
						Annotations: []Annotation{{Identifier: "domain"}},
					},
				},
				SolveGoals: []SolveGoal{
					{
						SolveMethod: SolveMethodMinimize,
						Objective:   BasicExpr{Identifier: "x"},
						Annotations: []Annotation{
							{
								Identifier: "seq_search",
								Args: []AnnExpr{
									{IsArray: true, Array: []AnnParam{
										{Kind: AnnParamAnnotation, Annotation: &Annotation{
											Identifier: "int_search",
											Args: []AnnExpr{
												{IsArray: true, Array: []AnnParam{{Kind: AnnParamVarID, String: "x"}}},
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
		},
		{
			desc:  "only whitespace and comments",
			input: "   \n% comment 1\n\t% comment 2 ; not a statement\n  ",
			want:  &Model{},
		},
		{
			desc:  "vertical tab and form feed whitespace",
			input: "\f\vvar int: x;\f\v\n\v\f",
			want: &Model{
				Vars: []Var{
					{
						Identifier: "x",
						Variable:   Variable{Type: VarTypeInt},
					},
				},
			},
		},
		{
			desc:  "CRLF line endings with mid-statement comments",
			input: "var int: % comment\r\n x = 1;\r\nsolve satisfy;\r\n",
			want: &Model{
				Vars: []Var{
					{
						Identifier: "x",
						Variable:   Variable{Type: VarTypeInt},
						Value:      &BasicExpr{Literal: Literal{Kind: LiteralInt, Int: 1}},
					},
				},
				SolveGoals: []SolveGoal{{SolveMethod: SolveMethodSatisfy}},
			},
		},
		{
			desc:    "trailing statement missing semicolon",
			input:   "var int: x;\nvar int: y",
			wantErr: true,
		},
		{
			desc:    "unterminated string with semicolon inside",
			input:   `var int: x :: mzn_path("unterminated; string`,
			wantErr: true,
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

func TestParse_longLineExceedsScannerLimit(t *testing.T) {
	// Construct a single-line array parameter declaration > 100 KiB
	// (well above bufio.MaxScanTokenSize of 64 KiB).
	const n = 20000
	var b strings.Builder
	b.Grow(n * 7)
	fmt.Fprintf(&b, "array [1..%d] of int: big = [", n)
	wantLits := make([]Literal, n)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%d", i)
		wantLits[i] = Literal{Kind: LiteralInt, Int: i}
	}
	b.WriteString("];\n")

	if b.Len() <= 100*1024 {
		t.Fatalf("expected test input > 100 KiB, got %d bytes", b.Len())
	}

	got, err := ParseModel(strings.NewReader(b.String()))
	if err != nil {
		t.Fatalf("ParseModel() on %d-byte line failed: %v", b.Len(), err)
	}

	want := &Model{
		ParamArrays: []ParamArray{
			{
				Identifier: "big",
				Type:       ParTypeInt,
				IndexSet:   IndexSet{Start: 1, End: n},
				Values:     wantLits,
			},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("ParseModel(): mismatch (-want +got):\n%s", diff)
	}
}

func TestParse_nilHandlerAndReader(t *testing.T) {
	if err := Parse(strings.NewReader("solve satisfy;"), nil); err == nil {
		t.Errorf("Parse() with nil handler: want error, got nil")
	}
	if err := Parse(nil, &instruction{}); err == nil {
		t.Errorf("Parse() with nil reader: want error, got nil")
	}
}

type failingHandler struct {
	predErr     error
	paramErr    error
	paramArrErr error
	varErr      error
	varArrErr   error
	constrErr   error
	solveErr    error
}

func (h *failingHandler) HandlePredicate(Predicate) error   { return h.predErr }
func (h *failingHandler) HandleParam(Param) error           { return h.paramErr }
func (h *failingHandler) HandleParamArray(ParamArray) error { return h.paramArrErr }
func (h *failingHandler) HandleVar(Var) error               { return h.varErr }
func (h *failingHandler) HandleVarArray(VarArray) error     { return h.varArrErr }
func (h *failingHandler) HandleConstraint(Constraint) error { return h.constrErr }
func (h *failingHandler) HandleSolveGoal(SolveGoal) error   { return h.solveErr }

func TestParse_handlerErrorPropagation(t *testing.T) {
	sentinel := errors.New("boom")

	testCases := []struct {
		desc     string
		input    string
		handler  Handler
		wantLine int
	}{
		{
			desc:     "HandlePredicate",
			input:    "% comment\n\npredicate p(var int: x);",
			handler:  &failingHandler{predErr: sentinel},
			wantLine: 3,
		},
		{
			desc:     "HandleParam",
			input:    "int: a = 1;\nint: b = 2;",
			handler:  &failingHandler{paramErr: sentinel},
			wantLine: 1,
		},
		{
			desc:     "HandleParamArray",
			input:    "int: a = 1;\narray [1..2] of int: bs = [1, 2];",
			handler:  &failingHandler{paramArrErr: sentinel},
			wantLine: 2,
		},
		{
			desc:     "HandleVar",
			input:    "\nvar int: x;",
			handler:  &failingHandler{varErr: sentinel},
			wantLine: 2,
		},
		{
			desc:     "HandleVarArray",
			input:    "var int: x;\narray [1..1] of var int: xs = [x];",
			handler:  &failingHandler{varArrErr: sentinel},
			wantLine: 2,
		},
		{
			desc:     "HandleConstraint",
			input:    "var int: x;\n% comment\nconstraint p(x);",
			handler:  &failingHandler{constrErr: sentinel},
			wantLine: 3,
		},
		{
			desc:     "HandleSolveGoal",
			input:    "var int: x;\n\n\nsolve satisfy;",
			handler:  &failingHandler{solveErr: sentinel},
			wantLine: 4,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			err := Parse(strings.NewReader(tc.input), tc.handler)
			if err == nil {
				t.Fatalf("Parse(): want error, got nil")
			}
			if !errors.Is(err, sentinel) {
				t.Errorf("Parse(): errors.Is(err, sentinel) = false; err = %v", err)
			}
			wantPrefix := fmt.Sprintf("handler error at line %d:", tc.wantLine)
			if !strings.HasPrefix(err.Error(), wantPrefix) {
				t.Errorf("Parse(): error %q does not start with %q", err.Error(), wantPrefix)
			}
			if strings.Contains(err.Error(), "parser error") {
				t.Errorf("Parse(): handler error must not be wrapped as parser error: %q", err.Error())
			}
		})
	}
}

func TestParse_lineNumbersOnErrors(t *testing.T) {
	testCases := []struct {
		desc       string
		input      string
		wantPrefix string
	}{
		{
			desc:       "parser error after blank lines and comments",
			input:      "% line 1\n\nvar int: x;\n% line 4\nbad_stmt;",
			wantPrefix: "parser error at line 5:",
		},
		{
			desc:       "tokenizer error after multi-line statement",
			input:      "var int:\n  x;\n!@--->",
			wantPrefix: "tokenizer error at line 3:",
		},
		{
			desc:       "parser error after leading form feed and comment",
			input:      "\f\n% comment\nbad_stmt;",
			wantPrefix: "parser error at line 3:",
		},
		{
			desc:       "parser error after leading vertical tab and comment",
			input:      "\v\n% comment\nbad_stmt;",
			wantPrefix: "parser error at line 3:",
		},
		{
			desc:       "parser error after form feed and vertical tab between statements",
			input:      "var int: x;\n\f\v\n% comment\nbad_stmt;",
			wantPrefix: "parser error at line 4:",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			err := Parse(strings.NewReader(tc.input), &modelBuilder{})
			if err == nil {
				t.Fatalf("Parse(): want error, got nil")
			}
			if !strings.HasPrefix(err.Error(), tc.wantPrefix) {
				t.Errorf("Parse(): error %q does not start with %q", err.Error(), tc.wantPrefix)
			}
		})
	}
}

func TestParser_skipComments(t *testing.T) {
	p := &parser{
		tokens: []tok.Token{
			{Type: tok.Comment, Value: "% c1"},
			{Type: tok.Var, Value: "var"},
			{Type: tok.Comment, Value: "% c2"},
			{Type: tok.Comment, Value: "% c3"},
			{Type: tok.IntType, Value: "int"},
			{Type: tok.Comment, Value: "% c4"},
		},
	}

	if got := p.lookAhead(0).Type; got != tok.Var {
		t.Errorf("lookAhead(0): want Var, got %s", got)
	}
	if got := p.lookAhead(1).Type; got != tok.IntType {
		t.Errorf("lookAhead(1): want IntType, got %s", got)
	}
	if got := p.lookAhead(2).Type; got != tok.EOF {
		t.Errorf("lookAhead(2): want EOF, got %s", got)
	}
	if got := p.lookAhead(-1).Type; got != tok.EOF {
		t.Errorf("lookAhead(-1): want EOF, got %s", got)
	}
	if !p.nextIf(tok.Var) {
		t.Errorf("nextIf(Var): want true, got false")
	}
	if got := p.next().Type; got != tok.IntType {
		t.Errorf("next(): want IntType, got %s", got)
	}
	if !p.nextIf(tok.EOF) {
		t.Errorf("nextIf(EOF): want true, got false")
	}
	if got := p.next().Type; got != tok.EOF {
		t.Errorf("next() at end: want EOF, got %s", got)
	}
}

func TestStatementReader_next(t *testing.T) {
	type statement struct {
		Stmt string
		Line int
	}

	testCases := []struct {
		desc  string
		input string
		want  []statement
	}{
		{
			desc:  "only whitespace and comments",
			input: " \t\r\n\v\f% comment ; ignored\n\f\v",
			want:  nil,
		},
		{
			desc:  "leading and trailing vertical tab and form feed",
			input: "\f\vvar int: x;\f\v",
			want:  []statement{{Stmt: "var int: x;", Line: 1}},
		},
		{
			desc:  "whitespace and comments between statements",
			input: "\f\n% header ; ignored\nvar int: x;\n\v\f\nsolve satisfy;\v\f",
			want: []statement{
				{Stmt: "var int: x;", Line: 3},
				{Stmt: "solve satisfy;", Line: 5},
			},
		},
		{
			desc:  "semicolon and percent inside quoted string",
			input: "var int: x :: path(\"a;b%c\\\"d\\\\\");\nsolve satisfy;",
			want: []statement{
				{Stmt: "var int: x :: path(\"a;b%c\\\"d\\\\\");", Line: 1},
				{Stmt: "solve satisfy;", Line: 2},
			},
		},
		{
			desc:  "mid-statement comment and CRLF",
			input: "var int: % ; ignored\r\n  x = 1;\r\nsolve satisfy;",
			want: []statement{
				{Stmt: "var int: % ; ignored\r\n  x = 1;", Line: 1},
				{Stmt: "solve satisfy;", Line: 3},
			},
		},
		{
			desc:  "trailing unterminated statement",
			input: "var int: x;\nvar int: y",
			want: []statement{
				{Stmt: "var int: x;", Line: 1},
				{Stmt: "var int: y", Line: 2},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			sr := newStatementReader(strings.NewReader(tc.input))
			var got []statement
			for {
				stmt, line, err := sr.next()
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Fatalf("sr.next(): unexpected error: %v", err)
				}
				got = append(got, statement{Stmt: stmt, Line: line})
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("statementReader.next(): mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
