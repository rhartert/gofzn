package fzn

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type nopHandler struct{}

func (nopHandler) HandlePredicate(*Predicate) error               { return nil }
func (nopHandler) HandleParamDeclaration(*ParamDeclaration) error { return nil }
func (nopHandler) HandleVarDeclaration(*VarDeclaration) error     { return nil }
func (nopHandler) HandleConstraint(*Constraint) error             { return nil }
func (nopHandler) HandleSolveGoal(*SolveGoal) error               { return nil }

func buildLargeBenchModel(numVars int) []byte {
	var b strings.Builder
	b.Grow(numVars * 96)

	b.WriteString("predicate fzn_all_different_int(array [int] of var int: x);\n")
	fmt.Fprintf(&b, "array [1..%d] of int: weights = [", numVars)
	for i := 0; i < numVars; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, "%d", (i%10)+1)
	}
	b.WriteString("];\n")

	for i := 0; i < numVars; i++ {
		fmt.Fprintf(&b, "var 0..100: x_%d :: output_var;\n", i)
	}
	b.WriteString("var 0..100000: _objective :: is_defined_var;\n")

	for i := 0; i < numVars; i++ {
		next := (i + 1) % numVars
		fmt.Fprintf(&b, "constraint int_lin_le([1, -1], [x_%d, x_%d], %d) :: domain;\n", i, next, i%7)
	}
	b.WriteString("constraint int_lin_eq([1, -1], [x_0, _objective], 0) :: defines_var(_objective);\n")
	b.WriteString("solve :: int_search([x_0, x_1], first_fail, indomain_min, complete) minimize _objective;\n")

	return []byte(b.String())
}

func benchmarkInputs(b *testing.B) []struct {
	name string
	data []byte
} {
	b.Helper()

	cakes, err := os.ReadFile(filepath.Join("testdata", "cakes.fzn"))
	if err != nil {
		b.Fatalf("os.ReadFile(cakes.fzn): %v", err)
	}

	return []struct {
		name string
		data []byte
	}{
		{name: "small_cakes", data: cakes},
		{name: "large_1000", data: buildLargeBenchModel(1000)},
	}
}

func BenchmarkParse(b *testing.B) {
	for _, tc := range benchmarkInputs(b) {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.data)))

			var reader bytes.Reader
			var handler nopHandler

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				reader.Reset(tc.data)
				if err := Parse(&reader, handler); err != nil {
					b.Fatalf("Parse() failed: %v", err)
				}
			}
		})
	}
}

func BenchmarkParseModel(b *testing.B) {
	for _, tc := range benchmarkInputs(b) {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(tc.data)))

			var reader bytes.Reader
			var sink *Model

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				reader.Reset(tc.data)
				m, err := ParseModel(&reader)
				if err != nil {
					b.Fatalf("ParseModel() failed: %v", err)
				}
				sink = m
			}
			if sink == nil {
				b.Fatal("expected non-nil model")
			}
		})
	}
}
