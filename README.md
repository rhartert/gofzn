# Go FlatZinc

[![Go Reference](https://pkg.go.dev/badge/github.com/rhartert/gofzn.svg)](https://pkg.go.dev/github.com/rhartert/gofzn)
[![Go Report Card](https://goreportcard.com/badge/github.com/rhartert/gofzn)](https://goreportcard.com/report/github.com/rhartert/gofzn)
[![Tests](https://github.com/rhartert/gofzn/actions/workflows/test.yml/badge.svg)](https://github.com/rhartert/gofzn/actions/workflows/test.yml)
[![Lint](https://github.com/rhartert/gofzn/actions/workflows/lint.yml/badge.svg)](https://github.com/rhartert/gofzn/actions/workflows/lint.yml)

GoFZN is a parser for FlatZinc models written in Go. The goal of this project is
to foster the development of new constraint solvers in Go by providing
researchers and constraint programming practitioners with a convenient way to
interface their solvers with MiniZinc.

Under the hood, GoFZN is a handwritten [recursive descent parser] with a
structure that closely mirrors the FlatZinc grammar. Its tokenizer (or lexer)
is inspired by Rob Pike's talk [Lexical Scanning in Go].

## What's FlatZinc?

FlatZinc is a subset of [MiniZinc], a high-level constraint modeling language
designed to easily express and solve discrete optimization problems. Think of
MiniZinc as the language humans use to write models, while FlatZinc serves as
the language constraint solvers use to read and process these models.

## Installation

GoFZN requires Go 1.26 or later and has no non-test external dependencies:

```bash
go get github.com/rhartert/gofzn
```

## Usage

### Reading a FlatZinc Model

The easiest way to use GoFZN is to use the `fzn.ParseModel` function to read a
`fzn.Model` struct from a reader (e.g. a file descriptor).

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rhartert/gofzn/fzn"
)

func main() {
	file, err := os.Open("model.fzn")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	model, err := fzn.ParseModel(file)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Parsed model: %+v\n", model)
}
```

Note that GoFZN only takes care of verifying that components in the `fzn.Model`
are *syntactically* correct. For example, the following variable declaration
will be parsed successfully despite having an inconsistent domain.

```
var 10..0: X; % domain is inconsistent
```

### Interfacing Directly with a Solver

You can stream a FlatZinc model directly into your solver without materializing
a full `fzn.Model` in memory by passing an `fzn.Handler` implementation to
`fzn.Parse`. Embed `fzn.BaseHandler` to override only the callbacks you need:

```go
type solverHandler struct {
	fzn.BaseHandler
}

func (h *solverHandler) HandleVarDeclaration(v fzn.VarDeclaration) error {
	// Register variable in solver...
	return nil
}

func (h *solverHandler) HandleConstraint(c fzn.Constraint) error {
	// Post constraint in solver...
	return nil
}

func (h *solverHandler) HandleSolveGoal(s fzn.SolveGoal) error {
	// Configure objective/search, or return fzn.ErrStop to halt early without error.
	return nil
}
```

Call `fzn.Parse` with the handler and inspect failures with `*fzn.ParseError`:

```go
if err := fzn.Parse(file, &solverHandler{}); err != nil {
	if pErr, ok := errors.AsType[*fzn.ParseError](err); ok {
		log.Fatalf("line %d: %v", pErr.Line, pErr.Err)
	}
	log.Fatal(err)
}
```

Key streaming guarantees:
- **Ownership**: each item is passed by value, and nested slices (such as `Expressions`, `Annotations`, and `Literals`) are owned by the caller and never reused by the parser after a callback returns. Parsed strings may share backing memory with the raw statement buffer and can be detached with `strings.Clone` if kept long-term.
- **Early stop**: returning `fzn.ErrStop` (directly or wrapped) from any callback stops `fzn.Parse` immediately and returns `nil`.

## Contributions

Contributions are welcome! Please feel free to submit a pull request or open an
issue. Also, don't hesitate to reach out at [ren.hartert@gmail.com] if you plan
to use this parser for your own project.

[ren.hartert@gmail.com]: mailto:ren.hartert@gmail.com
[MiniZinc]: https://www.minizinc.org/
[Lexical Scanning in Go]: https://www.youtube.com/watch?v=HxaD_trXwRE
[recursive descent parser]: https://en.wikipedia.org/wiki/Recursive_descent_parser
