package fzn

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var fuzzMalformedSeeds = []string{
	"",
	"   \t\r\n  ",
	"% only comment",
	`var int: x :: mzn_path("unclosed string;`,
	`var int: x :: mzn_path("escaped\\\"quote;still open`,
	"var 1..............5: x;",
	"var 1..2..3..4..5: x;",
	"var int: x :: a(b(c(d(e(f(g(h(i(j(k(1)))))))))));",
	"var int: x :: a([b([c([d([e([1, 2])])])])]);",
	"predicate include(var int: x);",
	"var int: output = 1;",
	"int: where = 5;",
	"var set of {}: s;",
	"set of int: s = {};",
	"var {}: x;",
	"var int: αβγ = 1;",
	"var 1..5: x :: mzn_path(\"日本語/🚀\");",
	"\x00\xff\xfe\xfd\x80\x01\x02;",
	"array [1..2] of array [1..2] of var int: x;",
	"array [[[[[[[[[[[[[[[[[ of var int: x;",
	"constraint f(1, 2, [3, 4]) :: a(1..2, 3.0..4.0, {}, \"hi\");",
	"solve :: seq_search([int_search([x], first_fail, indomain_min)]) minimize _obj;",
}

func seedFuzzCorpus(f *testing.F) {
	f.Helper()

	files, err := filepath.Glob(filepath.Join("testdata", "*.fzn"))
	if err != nil {
		f.Fatalf("filepath.Glob(): %v", err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			f.Fatalf("os.ReadFile(%q): %v", file, err)
		}
		f.Add(string(data))
	}
	for _, seed := range fuzzMalformedSeeds {
		f.Add(seed)
	}
}

func FuzzParse(f *testing.F) {
	seedFuzzCorpus(f)

	f.Fuzz(func(t *testing.T, input string) {
		var h countingHandler
		parseErr := Parse(strings.NewReader(input), &h)
		model, modelErr := ParseModel(strings.NewReader(input))

		if (parseErr != nil) != (modelErr != nil) {
			t.Fatalf("error mismatch for %q: Parse err=%v, ParseModel err=%v", input, parseErr, modelErr)
		}
		if modelErr != nil {
			if model != nil {
				t.Fatalf("ParseModel(%q): err=%v, want nil model, got %+v", input, modelErr, model)
			}
			return
		}
		if model == nil {
			t.Fatalf("ParseModel(%q): nil error with nil model", input)
		}
		if h.summary.Predicates != len(model.Predicates) ||
			h.summary.Params != len(model.Params) ||
			h.summary.ParamArrays != len(model.ParamArrays) ||
			h.summary.Vars != len(model.Vars) ||
			h.summary.VarArrays != len(model.VarArrays) ||
			h.summary.Constraints != len(model.Constraints) ||
			h.summary.SolveGoals != len(model.SolveGoals) {
			t.Fatalf("count mismatch for %q: Parse=%+v, ParseModel=(preds=%d params=%d paramArrays=%d vars=%d varArrays=%d constrs=%d solves=%d)",
				input, h.summary,
				len(model.Predicates), len(model.Params), len(model.ParamArrays),
				len(model.Vars), len(model.VarArrays), len(model.Constraints), len(model.SolveGoals))
		}
	})
}

func FuzzParseModel(f *testing.F) {
	seedFuzzCorpus(f)

	f.Fuzz(func(t *testing.T, input string) {
		model, modelErr := ParseModel(strings.NewReader(input))
		var h countingHandler
		parseErr := Parse(strings.NewReader(input), &h)

		if (modelErr != nil) != (parseErr != nil) {
			t.Fatalf("error mismatch for %q: ParseModel err=%v, Parse err=%v", input, modelErr, parseErr)
		}
		if modelErr != nil {
			if model != nil {
				t.Fatalf("ParseModel(%q): err=%v, want nil model, got %+v", input, modelErr, model)
			}
			return
		}
		if model == nil {
			t.Fatalf("ParseModel(%q): nil error with nil model", input)
		}
	})
}
