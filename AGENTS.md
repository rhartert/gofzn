# AGENTS.md

Guidance for coding agents working in **GoFZN** (`github.com/rhartert/gofzn`), a FlatZinc parser library written in Go.

## Repository Layout

| Path | Role |
| :--- | :--- |
| `fzn/` | Core recursive-descent FlatZinc parser, AST model types (`Model`, `Handler`, `Parse`, `ParseModel`), and `stringer`-generated enum `String()` files (`*_string.go`). |
| `fzn/tok/` | FlatZinc lexical scanner (`Tokenizer`, `Token`, `Type`) and `stringer`-generated `type_string.go`. |
| `fzn/testdata/` | FlatZinc model fixtures (`cakes.fzn`, `cakes_inline.fzn`, etc.) used by end-to-end parser tests. |

## Build, Lint & Test Commands

Run these before considering any change complete:

```bash
# Build all packages
go build ./...

# Lint & static analysis (configured in .golangci.yml)
golangci-lint run ./...
go vet ./...

# Unit & end-to-end tests (with race detector)
go test -race ./...

# Fuzzing (run per package for a bounded duration)
go test -fuzz=Fuzz -fuzztime=10s ./fzn/tok
go test -fuzz=Fuzz -fuzztime=10s ./fzn

# Benchmarks & allocation profiling
go test -bench=. -benchmem ./...
```

## Parser & Memory Discipline

- **Stream without arbitrary line limits:** Real FlatZinc models can contain very long lines (large array literals or constraints) and multi-line items. Stream input safely without hitting `bufio.Scanner`'s 64 KiB token limit.
- **Zero panics on malformed input:** Truncated, syntactically invalid, or adversarial input must always return a clear `error`—never panic, hang, or enter an infinite loop in `fzn/tok` or `fzn`.
- **Protect hot loops:** Lexing and recursive-descent parsing process every byte and token of large models—avoid unnecessary heap allocations, string copies, and redundant passes in hot loops.
- **Measure before assuming:** Verify performance-sensitive refactors with `go test -bench=. -benchmem ./...` or profiles rather than guessing.

## Testing & Verification Guidelines

- **Bug fixes:** Write a targeted regression test that reproduces the bug *before* applying the fix, verify it fails, then apply the fix and verify all tests pass.
- **Table-driven tests:** Prefer concise table-driven tests using `got`/`want` naming and `cmp.Diff` (`github.com/google/go-cmp/cmp`) for structured AST and token comparisons.
- **Fuzzing invariants:** Exercise tokenizer and parser entry points with fuzz tests to enforce no-panic, termination, and structural invariants on arbitrary inputs.
- **Black-box validation:** Prefer behavioral tests through `fzn.Parse`, `fzn.ParseModel`, and `tok.Tokenizer` (including full FlatZinc models in `fzn/testdata/`) over brittle tests coupled to private parser state.

## Go Conventions & Repo Hygiene

- Keep all code `gofmt`-formatted and passing `golangci-lint run ./...` and `go vet ./...` with zero warnings.
- Keep public API boundaries clean: avoid leaking or aliasing mutable internal slices across `Handler` callbacks or `Tokenizer` calls, and keep internal parser helpers unexported.
- Return errors with context (wrapping causes with `%w`) instead of calling `panic` or `log.Fatal*` in library packages.
- Do not hand-edit generated `*_string.go` files; regenerate them with `go generate ./...` when enum types change.
- Keep commits small, focused, and atomic. Never commit profiling outputs, temporary `.fzn` files, or unrelated `go.mod` edits.
