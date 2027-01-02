package fzn

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type failingReader struct {
	err error
}

func (r failingReader) Read([]byte) (int, error) {
	return 0, r.err
}

func TestParse_ParseError(t *testing.T) {
	t.Parallel()

	handlerSentinel := errors.New("boom")

	testCases := []struct {
		desc       string
		input      string
		handler    Handler
		wantLine   int
		wantMsg    string
		wantTarget error
	}{
		{
			desc:     "tokenizer error on line 3",
			input:    "var int:\n  x;\n!@--->",
			handler:  &failingHandler{},
			wantLine: 3,
			wantMsg:  `tokenizer error at line 3: unexpected rune "!" (33)`,
		},
		{
			desc:     "parser error on line 5",
			input:    "% line 1\n\nvar int: x;\n% line 4\nbad_stmt;",
			handler:  &failingHandler{},
			wantLine: 5,
			wantMsg:  "parser error at line 5: unrecognized instruction",
		},
		{
			desc:       "handler error on predicate at line 3",
			input:      "% comment\n\npredicate p(var int: x);",
			handler:    &failingHandler{predErr: handlerSentinel},
			wantLine:   3,
			wantMsg:    "handler error at line 3: boom",
			wantTarget: handlerSentinel,
		},
		{
			desc:       "handler error on param at line 1",
			input:      "int: a = 1;",
			handler:    &failingHandler{paramErr: handlerSentinel},
			wantLine:   1,
			wantMsg:    "handler error at line 1: boom",
			wantTarget: handlerSentinel,
		},
		{
			desc:       "handler error on param array at line 2",
			input:      "int: a = 1;\narray [1..2] of int: bs = [1, 2];",
			handler:    &failingHandler{paramArrErr: handlerSentinel},
			wantLine:   2,
			wantMsg:    "handler error at line 2: boom",
			wantTarget: handlerSentinel,
		},
		{
			desc:       "handler error on var at line 2",
			input:      "\nvar int: x;",
			handler:    &failingHandler{varErr: handlerSentinel},
			wantLine:   2,
			wantMsg:    "handler error at line 2: boom",
			wantTarget: handlerSentinel,
		},
		{
			desc:       "handler error on var array at line 2",
			input:      "var int: x;\narray [1..1] of var int: xs = [x];",
			handler:    &failingHandler{varArrErr: handlerSentinel},
			wantLine:   2,
			wantMsg:    "handler error at line 2: boom",
			wantTarget: handlerSentinel,
		},
		{
			desc:       "handler error on constraint at line 3",
			input:      "var int: x;\n% comment\nconstraint p(x);",
			handler:    &failingHandler{constrErr: handlerSentinel},
			wantLine:   3,
			wantMsg:    "handler error at line 3: boom",
			wantTarget: handlerSentinel,
		},
		{
			desc:       "handler error on solve goal at line 4",
			input:      "var int: x;\n\n\nsolve satisfy;",
			handler:    &failingHandler{solveErr: handlerSentinel},
			wantLine:   4,
			wantMsg:    "handler error at line 4: boom",
			wantTarget: handlerSentinel,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			err := Parse(strings.NewReader(tc.input), tc.handler)
			if err == nil {
				t.Fatalf("Parse(): want error, got nil")
			}

			pErr, ok := errors.AsType[*ParseError](err)
			if !ok {
				t.Fatalf("errors.AsType[*ParseError](%v): want true, got false", err)
			}
			if pErr.Line != tc.wantLine {
				t.Errorf("ParseError.Line: want %d, got %d", tc.wantLine, pErr.Line)
			}
			if pErr.Err == nil {
				t.Errorf("ParseError.Err: want non-nil, got nil")
			}
			if got := pErr.Error(); got != tc.wantMsg {
				t.Errorf("ParseError.Error(): want %q, got %q", tc.wantMsg, got)
			}
			if !errors.Is(err, pErr.Err) {
				t.Errorf("errors.Is(err, ParseError.Err): want true, got false")
			}
			if tc.wantTarget != nil && !errors.Is(err, tc.wantTarget) {
				t.Errorf("errors.Is(err, %v): want true, got false", tc.wantTarget)
			}
		})
	}
}

func TestParseModel_ParseError(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc     string
		input    string
		wantLine int
		wantMsg  string
	}{
		{
			desc:     "tokenizer error",
			input:    "\n!bad",
			wantLine: 2,
			wantMsg:  `tokenizer error at line 2: unexpected rune "!" (33)`,
		},
		{
			desc:     "parser error",
			input:    "var int: x;\nbad_stmt;",
			wantLine: 2,
			wantMsg:  "parser error at line 2: unrecognized instruction",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			got, err := ParseModel(strings.NewReader(tc.input))
			if got != nil {
				t.Errorf("ParseModel(): want nil model on error, got %+v", got)
			}
			if err == nil {
				t.Fatalf("ParseModel(): want error, got nil")
			}

			pErr, ok := errors.AsType[*ParseError](err)
			if !ok {
				t.Fatalf("errors.AsType[*ParseError](%v): want true, got false", err)
			}
			if pErr.Line != tc.wantLine {
				t.Errorf("ParseError.Line: want %d, got %d", tc.wantLine, pErr.Line)
			}
			if gotMsg := pErr.Error(); gotMsg != tc.wantMsg {
				t.Errorf("ParseError.Error(): want %q, got %q", tc.wantMsg, gotMsg)
			}
		})
	}
}

func TestParse_nonParseErrors(t *testing.T) {
	t.Parallel()

	readErr := errors.New("disk read failed")

	testCases := []struct {
		desc       string
		reader     io.Reader
		handler    Handler
		wantTarget error
	}{
		{
			desc:    "nil reader",
			reader:  nil,
			handler: &failingHandler{},
		},
		{
			desc:    "nil handler",
			reader:  strings.NewReader("solve satisfy;"),
			handler: nil,
		},
		{
			desc:       "reader IO error",
			reader:     failingReader{err: readErr},
			handler:    &failingHandler{},
			wantTarget: readErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			err := Parse(tc.reader, tc.handler)
			if err == nil {
				t.Fatalf("Parse(): want error, got nil")
			}
			if pErr, ok := errors.AsType[*ParseError](err); ok {
				t.Errorf("errors.AsType[*ParseError](%v): want false, got %+v", err, pErr)
			}
			if tc.wantTarget != nil && !errors.Is(err, tc.wantTarget) {
				t.Errorf("errors.Is(err, %v): want true, got false", tc.wantTarget)
			}
		})
	}
}
