// Package tok provides the Tokenizer struct to parse strings into sequences
// of FlatZinc lexical tokens.
package tok

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

const eof = rune(-1)

//go:generate stringer -type=Type

// Type identifies the lexical category of a FlatZinc token.
type Type int

const (
	Error Type = iota
	AnnStart
	Array
	ArrayEnd
	ArrayStart
	Assign
	BoolLit
	BoolType
	Colon
	Comma
	Comment
	Constraint
	EOF
	EOI
	FloatLit
	FloatType
	Identifier
	IntLit
	IntType
	Maximize
	Minimize
	Of
	Predicate
	Range
	Satisfy
	Set
	SetEnd
	SetStart
	Solve
	StringLit
	TupleEnd
	TupleStart
	Var
)

// Token represents a single FlatZinc lexical token with its Type and raw source Value.
type Token struct {
	Type  Type
	Value string
}

func (t Token) String() string {
	return fmt.Sprintf("Token{%s %q}", t.Type, t.Value)
}

// Tokenizer scans FlatZinc source text into a sequence of lexical tokens.
// A Tokenizer instance can be reused across multiple calls to Tokenize and
// AppendTokens.
type Tokenizer struct {
	input  string  // the string being tokenized
	start  int     // start position of the token being parsed
	pos    int     // current position in the input
	width  int     // width of the last rune read
	tokens []Token // in order sequence of parsed tokens
}

// Tokenize returns the in-order sequence of tokens scanned from input,
// terminated by an EOF token. The returned slice is independent of t and
// remains valid across subsequent calls. On error, Tokenize returns nil and
// the error.
func (t *Tokenizer) Tokenize(input string) ([]Token, error) {
	tokens, err := t.scan(t.tokens[:0], input)
	t.tokens = tokens[:0]
	if err != nil {
		return nil, err
	}
	return slices.Clone(tokens), nil
}

// AppendTokens scans input and appends its in-order sequence of tokens,
// terminated by an EOF token, to dst, returning the extended slice. The
// Tokenizer retains no reference to dst after AppendTokens returns. On error,
// AppendTokens returns nil and the error; elements written beyond len(dst)
// within dst's spare capacity are unspecified.
func (t *Tokenizer) AppendTokens(dst []Token, input string) ([]Token, error) {
	saved := t.tokens
	tokens, err := t.scan(dst, input)
	t.tokens = saved
	if err != nil {
		return nil, err
	}
	return tokens, nil
}

// scan resets scanner state, appends tokens scanned from input onto dst, and
// returns the resulting slice along with any lexical error encountered. It
// clears t.input and t.tokens before returning so callers control buffer
// retention.
func (t *Tokenizer) scan(dst []Token, input string) ([]Token, error) {
	t.input = input
	t.start, t.pos, t.width = 0, 0, 0
	t.tokens = dst

	t.run()

	out := t.tokens
	t.input = ""
	t.tokens = nil

	if last := len(out) - 1; last >= 0 && out[last].Type == Error {
		return out, errors.New(out[last].Value)
	}
	return out, nil
}

// errorf returns an error token and terminates the tokenization by passing
// back a nil pointer that will be the next state, terminating t.run.
func (t *Tokenizer) errorf(format string, args ...any) stateFn {
	t.tokens = append(t.tokens, Token{Error, fmt.Sprintf(format, args...)})
	return nil
}

// emit adds a new token of the given type with the current run (i.e. the
// runes between t.start and t.pos) to t.tokens. It updates t.start to the
// current position t.pos to be ready for the next token.
func (t *Tokenizer) emit(tt Type) {
	t.tokens = append(t.tokens, Token{tt, t.input[t.start:t.pos]})
	t.start = t.pos
}

// next returns the next rune in the input.
func (t *Tokenizer) next() (r rune) {
	if t.pos >= len(t.input) {
		t.width = 0
		return eof
	}
	r, t.width = utf8.DecodeRuneInString(t.input[t.pos:])
	t.pos += t.width
	return r
}

// backup steps back one rune, it can be called only once per call of next.
func (t *Tokenizer) backup() {
	t.pos -= t.width
}

// trim drops the current run and skips all the following ASCII whitespace
// runes until a non-whitespace rune is found or the end of t.input is reached.
func (t *Tokenizer) trim() {
	for isASCIISpace(t.next()) {
		t.start = t.pos // ignore the last rune
	}
	t.backup()
}

// accept returns true and consumes the next rune if it is part of the valid
// runes. It returns false and does nothing otherwise.
func (t *Tokenizer) accept(valid string) bool {
	if strings.ContainsRune(valid, t.next()) {
		return true
	}
	t.backup()
	return false
}

// acceptRun consumes the next runes until it encounters a rune that is not in
// valid. It is equivalent to calling t.accept until it returns false.
func (t *Tokenizer) acceptRun(valid string) {
	for strings.ContainsRune(valid, t.next()) {
		// nothing
	}
	t.backup()
}

// State machine
// -------------

type stateFn func(*Tokenizer) stateFn

func (t *Tokenizer) run() {
	for state := tokenizeAnything; state != nil; {
		state = state(t)
	}
}

// tokenizeAnything represents the generic state in which no assumption is made
// on the nature of the next token in the sequence.
func tokenizeAnything(t *Tokenizer) stateFn {
	for {
		t.trim()

		switch s := t.input[t.pos:]; {
		case strings.HasPrefix(s, "%"):
			return tokenizeComment
		case strings.HasPrefix(s, "\""):
			return tokenizeString
		case strings.HasPrefix(s, ".."):
			return tokenizeRange
		case strings.HasPrefix(s, "::"):
			return tokenizeAnnotation
		}

		r := t.next()
		if r == eof {
			break
		}

		switch {
		case isASCIILetter(r) || r == '_':
			t.backup()
			return tokenizeIdentifierOrKeyword
		case isASCIIDigit(r) || r == '-':
			t.backup()
			return tokenizeNumber
		}

		tt := tokenTypeFromRune(r)
		if tt == Error {
			return t.errorf("unexpected rune %q (%v)", string(r), r)
		}
		t.emit(tt)
	}

	t.emit(EOF) // cleanly indicate the end of the input
	return nil  // stops the state machine
}

func isASCIILetter(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isASCIISpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\r' || r == '\n' || r == '\v' || r == '\f'
}

func tokenTypeFromRune(r rune) Type {
	switch r {
	case ':':
		return Colon
	case '{':
		return SetStart
	case '}':
		return SetEnd
	case '[':
		return ArrayStart
	case ']':
		return ArrayEnd
	case '(':
		return TupleStart
	case ')':
		return TupleEnd
	case ',':
		return Comma
	case '=':
		return Assign
	case ';':
		return EOI
	default:
		return Error
	}
}

// tokenizeComment parses a Comment token made of all the incoming runes until
// a new line rune is found.
func tokenizeComment(t *Tokenizer) stateFn {
	for {
		r := t.next()
		if r == eof {
			t.emit(Comment)
			return tokenizeAnything
		}
		if r == '\n' {
			t.backup() // do not include the \n rune
			t.emit(Comment)
			t.trim() // drop the \n rune
			return tokenizeAnything
		}
	}
}

// tokenizeAnnotation parses an AnnStart token.
func tokenizeAnnotation(t *Tokenizer) stateFn {
	t.pos += len("::")
	t.emit(AnnStart)
	return tokenizeAnything
}

// tokenizeRange parses a Range token.
func tokenizeRange(t *Tokenizer) stateFn {
	t.pos += len("..")
	t.emit(Range)
	return tokenizeAnything
}

// tokenizeString parses a String token.
func tokenizeString(t *Tokenizer) stateFn {
	t.pos += len("\"")

	escape := false
	for {
		r := t.next()
		if r == eof {
			return t.errorf("string wasn't closed")
		}
		if r == '\n' {
			return t.errorf("unexpected newline in string")
		}
		if r == '"' && !escape {
			break
		}
		if r == '\\' && !escape {
			escape = true
			continue
		}
		escape = false
	}

	t.emit(StringLit)
	return tokenizeAnything
}

var keywords = map[string]Type{
	"array":      Array,
	"bool":       BoolType,
	"constraint": Constraint,
	"false":      BoolLit,
	"float":      FloatType,
	"int":        IntType,
	"maximize":   Maximize,
	"minimize":   Minimize,
	"of":         Of,
	"predicate":  Predicate,
	"satisfy":    Satisfy,
	"set":        Set,
	"solve":      Solve,
	"true":       BoolLit,
	"var":        Var,

	// Reserved MiniZinc keywords that are not part of FlatZinc.
	"ann":        Error,
	"annotation": Error,
	"any":        Error,
	"case":       Error,
	"diff":       Error,
	"div":        Error,
	"else":       Error,
	"elseif":     Error,
	"endif":      Error,
	"enum":       Error,
	"function":   Error,
	"if":         Error,
	"in":         Error,
	"include":    Error,
	"intersect":  Error,
	"let":        Error,
	"list":       Error,
	"mod":        Error,
	"not":        Error,
	"op":         Error,
	"opt":        Error,
	"output":     Error,
	"par":        Error,
	"record":     Error,
	"string":     Error,
	"subset":     Error,
	"superset":   Error,
	"symdiff":    Error,
	"test":       Error,
	"then":       Error,
	"tuple":      Error,
	"type":       Error,
	"union":      Error,
	"where":      Error,
	"xor":        Error,
}

// tokenizeIdentifierOrKeyword parses either an Identifier token or one of the
// reserved keyword tokens defined in keywords.
func tokenizeIdentifierOrKeyword(t *Tokenizer) stateFn {
	r := t.next()
	for isASCIILetter(r) || isASCIIDigit(r) || r == '_' {
		r = t.next()
	}
	t.backup()

	s := t.input[t.start:t.pos]
	if tt, ok := keywords[s]; ok {
		if tt == Error {
			return t.errorf("reserved keyword %q is not supported in FlatZinc", s)
		}
		t.emit(tt) // the identifier is a reserved keyword
	} else {
		t.emit(Identifier)
	}

	return tokenizeAnything
}

const (
	digitsOctal       = "01234567"
	digitsDecimal     = "0123456789"
	digitsHexadecimal = "0123456789abcdefABCDEF"
)

// tokenizeNumber parses either an IntLit or FloatLit token. The function
// assumes that the tokenizer is positioned on the first rune of a valid
// number as defined by the following expressions:
//
//	IntLit   ::= [-]?[0-9]+
//	           | [-]?0x[0-9A-Fa-f]+
//	           | [-]?0o[0-7]+
//
//	FloatLit ::= [-]?[0-9]+.[0-9]+
//	           | [-]?[0-9]+.[0-9]+[Ee][-+]?[0-9]+
//	           | [-]?[0-9]+[Ee][-+]?[0-9]+
func tokenizeNumber(t *Tokenizer) stateFn {
	t.accept("-")

	r := t.next()
	if !isASCIIDigit(r) {
		return t.errorf("invalid number")
	}

	// Parsing FlatZinc numbers requires either a two-runes look ahead or
	// backtracking (see "0x" or "1.2Ea"). The function relies on lastOK to
	// keep track of the last rune at which the current run was a valid number.
	// This enables easy backtracking by resetting the t.pos to lastOK.
	lastOK := t.pos

	digits := digitsDecimal
	if r == '0' {
		switch {
		case t.accept("x"):
			digits = digitsHexadecimal
		case t.accept("o"):
			digits = digitsOctal
		}
	}

	// Verify that there is at least one digit after 'x' or 'o' for
	// hexadecimal and octal numbers. If not, this means that the number
	// stopped before reaching 'x' or 'o'. FloatLit only contains decimal
	// numbers, so hex and octal literals always emit IntLit.
	if digits != digitsDecimal {
		if !t.accept(digits) {
			t.pos = lastOK
			t.emit(IntLit)
			return tokenizeAnything
		}
		t.acceptRun(digits)
		t.emit(IntLit)
		return tokenizeAnything
	}

	t.acceptRun(digitsDecimal)

	// This point marks the end of IntLit. The rest of the function attempts
	// to keep parsing the stream of runes to build a FloatLit. If it fails,
	// it backtracks and emits an IntLit.
	lastOK = t.pos

	isFloat := false
	if t.accept(".") {
		if !t.accept(digitsDecimal) {
			t.pos = lastOK
			t.emit(IntLit)
			return tokenizeAnything
		}
		t.acceptRun(digitsDecimal)
		lastOK = t.pos
		isFloat = true
	}

	if t.accept("eE") {
		t.accept("-+")
		if t.accept(digitsDecimal) {
			t.acceptRun(digitsDecimal)
			isFloat = true
		} else {
			t.pos = lastOK // missing digit after exponent
		}
	}

	if isFloat {
		t.emit(FloatLit)
	} else {
		t.emit(IntLit)
	}
	return tokenizeAnything
}
