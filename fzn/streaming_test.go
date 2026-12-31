package fzn

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"unsafe"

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
							{Identifier: "x", VarType: VarTypeIntRange},
							{Identifier: "ys", Array: &Array{}, VarType: VarTypeIntRange},
						},
					},
				},
				ParamDeclarations: []ParamDeclaration{
					{
						Identifier: "coeffs",
						Type:       ParTypeInt,
						Array:      &Array{IndexSet: &IndexSet{Start: 1, End: 2}},
						Literals:   []Literal{{Int: new(10)}, {Int: new(20)}},
					},
				},
				VarDeclarations: []VarDeclaration{
					{
						Identifier: "x",
						Variable: Variable{
							Type:      VarTypeIntRange,
							IntDomain: &SetIntLit{Values: [][]int{{1, 5}}},
						},
						Annotations: []Annotation{
							{
								Identifier: "mzn_path",
								Parameters: [][]AnnParam{
									{{StringLit: new(`dir/file;name"quoted\;end%notcomment\`)}},
								},
							},
							{Identifier: "output_var"},
						},
						Exprs: []BasicExpr{{Literal: Literal{Int: new(3)}}},
					},
				},
				Constraints: []Constraint{
					{
						Identifier: "my_pred",
						Expressions: []Expr{
							{Expr: new(BasicExpr{Identifier: "x"})},
							{Exprs: []BasicExpr{{Identifier: "x"}, {Literal: Literal{Int: new(2)}}}},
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
								Parameters: [][]AnnParam{
									{{Annotation: &Annotation{
										Identifier: "int_search",
										Parameters: [][]AnnParam{
											{{VarID: new("x")}},
											{{VarID: new("first_fail")}},
											{{VarID: new("indomain_min")}},
										},
									}}},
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
				VarDeclarations: []VarDeclaration{
					{
						Identifier: "x",
						Variable:   Variable{Type: VarTypeIntRange},
					},
				},
			},
		},
		{
			desc:  "CRLF line endings with mid-statement comments",
			input: "var int: % comment\r\n x = 1;\r\nsolve satisfy;\r\n",
			want: &Model{
				VarDeclarations: []VarDeclaration{
					{
						Identifier: "x",
						Variable:   Variable{Type: VarTypeIntRange},
						Exprs:      []BasicExpr{{Literal: Literal{Int: new(1)}}},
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
		wantLits[i] = Literal{Int: new(i)}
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
		ParamDeclarations: []ParamDeclaration{
			{
				Identifier: "big",
				Type:       ParTypeInt,
				Array:      &Array{IndexSet: &IndexSet{Start: 1, End: n}},
				Literals:   wantLits,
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
	predErr   error
	paramErr  error
	varErr    error
	constrErr error
	solveErr  error
}

func (h *failingHandler) HandlePredicate(*Predicate) error               { return h.predErr }
func (h *failingHandler) HandleParamDeclaration(*ParamDeclaration) error { return h.paramErr }
func (h *failingHandler) HandleVarDeclaration(*VarDeclaration) error     { return h.varErr }
func (h *failingHandler) HandleConstraint(*Constraint) error             { return h.constrErr }
func (h *failingHandler) HandleSolveGoal(*SolveGoal) error               { return h.solveErr }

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
			desc:     "HandleParamDeclaration",
			input:    "int: a = 1;\nint: b = 2;",
			handler:  &failingHandler{paramErr: sentinel},
			wantLine: 1,
		},
		{
			desc:     "HandleVarDeclaration",
			input:    "\nvar int: x;",
			handler:  &failingHandler{varErr: sentinel},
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

func TestStatementReader_trailingVerticalTabAndFormFeed(t *testing.T) {
	sr := newStatementReader(strings.NewReader("\f\vvar int: x;\f\v"))

	stmt, line, err := sr.next()
	if err != nil {
		t.Fatalf("first sr.next(): unexpected error: %v", err)
	}
	if stmt != "var int: x;" || line != 1 {
		t.Fatalf("first sr.next(): got (%q, %d), want (%q, 1)", stmt, line, "var int: x;")
	}

	stmt, line, err = sr.next()
	if !errors.Is(err, io.EOF) {
		t.Fatalf("second sr.next(): got (%q, %d, %v), want io.EOF", stmt, line, err)
	}
}

func aliasesString(sub, parent string) bool {
	if len(sub) == 0 || len(parent) == 0 {
		return false
	}
	subStart := uintptr(unsafe.Pointer(unsafe.StringData(sub)))
	parentStart := uintptr(unsafe.Pointer(unsafe.StringData(parent)))
	return subStart >= parentStart && subStart < parentStart+uintptr(len(parent))
}

func TestParse_detachLargeStatementStrings(t *testing.T) {
	// Small statement: identifiers stay zero-copy slices of stmt.
	smallInput := `constraint my_pred([x_first, x_last]) :: my_ann(z_var, "hello_world");`
	var tokenizer tok.Tokenizer

	smallSR := newStatementReader(strings.NewReader(smallInput))
	smallStmt, _, err := smallSR.next()
	if err != nil {
		t.Fatalf("small sr.next(): %v", err)
	}
	if len(smallStmt) > detachStringThreshold {
		t.Fatalf("expected small statement <= %d bytes, got %d", detachStringThreshold, len(smallStmt))
	}
	smallTokens, err := tokenizer.Tokenize(smallStmt)
	if err != nil {
		t.Fatalf("small Tokenize(): %v", err)
	}
	var smallMB modelBuilder
	if err := parseInstruction(smallTokens, &smallMB, len(smallStmt) > detachStringThreshold); err != nil {
		t.Fatalf("small parseInstruction(): %v", err)
	}
	smallC := smallMB.Model.Constraints[0]
	for name, s := range map[string]string{
		"Constraint.Identifier": smallC.Identifier,
		"BasicExpr.Identifier":  smallC.Expressions[0].Exprs[0].Identifier,
		"Annotation.Identifier": smallC.Annotations[0].Identifier,
		"AnnParam.VarID":        *smallC.Annotations[0].Parameters[0][0].VarID,
	} {
		if !aliasesString(s, smallStmt) {
			t.Errorf("small statement %s (%q): expected zero-copy slice of stmt", name, s)
		}
	}

	// Large statement (> detachStringThreshold): retained identifiers and string
	// literals must not alias the raw statement backing memory.
	const padCount = 1500
	padding := strings.Repeat("0, ", padCount)
	largeInput := fmt.Sprintf(
		`constraint my_pred([x_first, %sx_last]) :: my_ann(z_var, "hello_world");`,
		padding,
	)

	largeSR := newStatementReader(strings.NewReader(largeInput))
	largeStmt, _, err := largeSR.next()
	if err != nil {
		t.Fatalf("large sr.next(): %v", err)
	}
	if len(largeStmt) <= detachStringThreshold {
		t.Fatalf("expected large statement > %d bytes, got %d", detachStringThreshold, len(largeStmt))
	}
	largeTokens, err := tokenizer.Tokenize(largeStmt)
	if err != nil {
		t.Fatalf("large Tokenize(): %v", err)
	}
	var largeMB modelBuilder
	if err := parseInstruction(largeTokens, &largeMB, len(largeStmt) > detachStringThreshold); err != nil {
		t.Fatalf("large parseInstruction(): %v", err)
	}
	largeC := largeMB.Model.Constraints[0]
	lastIdx := len(largeC.Expressions[0].Exprs) - 1
	retained := []struct {
		name string
		got  string
		want string
	}{
		{"Constraint.Identifier", largeC.Identifier, "my_pred"},
		{"BasicExpr.Identifier (first)", largeC.Expressions[0].Exprs[0].Identifier, "x_first"},
		{"BasicExpr.Identifier (last)", largeC.Expressions[0].Exprs[lastIdx].Identifier, "x_last"},
		{"Annotation.Identifier", largeC.Annotations[0].Identifier, "my_ann"},
		{"AnnParam.VarID", *largeC.Annotations[0].Parameters[0][0].VarID, "z_var"},
		{"AnnParam.StringLit", *largeC.Annotations[0].Parameters[1][0].StringLit, "hello_world"},
	}
	for _, tc := range retained {
		if tc.got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, tc.got, tc.want)
		}
		if aliasesString(tc.got, largeStmt) {
			t.Errorf("%s (%q): aliases raw %d-byte statement buffer", tc.name, tc.got, len(largeStmt))
		}
	}

	// Verify full ParseModel path on the same large statement.
	gotModel, err := ParseModel(strings.NewReader(largeInput))
	if err != nil {
		t.Fatalf("ParseModel(largeInput): %v", err)
	}
	if diff := cmp.Diff(&largeMB.Model, gotModel); diff != "" {
		t.Errorf("ParseModel(largeInput): mismatch (-want +got):\n%s", diff)
	}
}
