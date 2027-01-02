package tok

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

type testCase struct {
	input   string  // the string to tokenize
	want    []Token // excluding last EOF token
	wantErr bool    // whether an error should be returned or not
}

var testCases = []testCase{
	// Valid decimal IntLit.
	{"0", []Token{{IntLit, "0"}}, false},
	{"-0", []Token{{IntLit, "-0"}}, false},
	{"1", []Token{{IntLit, "1"}}, false},
	{"-1", []Token{{IntLit, "-1"}}, false},
	{"012345", []Token{{IntLit, "012345"}}, false},
	{"-012345", []Token{{IntLit, "-012345"}}, false},

	// Valid Hexadecimal IntLit.
	{"0x0", []Token{{IntLit, "0x0"}}, false},
	{"-0x0", []Token{{IntLit, "-0x0"}}, false},
	{"0x1", []Token{{IntLit, "0x1"}}, false},
	{"0x123abc45def", []Token{{IntLit, "0x123abc45def"}}, false},
	{"0x123ABC45DEF", []Token{{IntLit, "0x123ABC45DEF"}}, false},
	{"0x123AbC45dEf", []Token{{IntLit, "0x123AbC45dEf"}}, false},
	{"0x1e5", []Token{{IntLit, "0x1e5"}}, false},
	{"-0x1E5", []Token{{IntLit, "-0x1E5"}}, false},

	// Valid Octal IntLit.
	{"0o0", []Token{{IntLit, "0o0"}}, false},
	{"-0o0", []Token{{IntLit, "-0o0"}}, false},
	{"0o1", []Token{{IntLit, "0o1"}}, false},
	{"0o1234567", []Token{{IntLit, "0o1234567"}}, false},

	// Valid FloatLit
	{"0.0", []Token{{FloatLit, "0.0"}}, false},
	{"-0.0", []Token{{FloatLit, "-0.0"}}, false},
	{"0.1", []Token{{FloatLit, "0.1"}}, false},
	{"-0.1", []Token{{FloatLit, "-0.1"}}, false},
	{"1.0", []Token{{FloatLit, "1.0"}}, false},
	{"-1.0", []Token{{FloatLit, "-1.0"}}, false},
	{"12.345", []Token{{FloatLit, "12.345"}}, false},
	{"-12.345", []Token{{FloatLit, "-12.345"}}, false},
	{"12.34e5", []Token{{FloatLit, "12.34e5"}}, false},
	{"-12.34e5", []Token{{FloatLit, "-12.34e5"}}, false},
	{"12.34e-5", []Token{{FloatLit, "12.34e-5"}}, false},
	{"12.34e+5", []Token{{FloatLit, "12.34e+5"}}, false},
	{"12.34E5", []Token{{FloatLit, "12.34E5"}}, false},
	{"-12.34E5", []Token{{FloatLit, "-12.34E5"}}, false},
	{"12.34E-5", []Token{{FloatLit, "12.34E-5"}}, false},
	{"12.34E+5", []Token{{FloatLit, "12.34E+5"}}, false},
	{"0e0", []Token{{FloatLit, "0e0"}}, false},
	{"-0e0", []Token{{FloatLit, "-0e0"}}, false},
	{"1e5", []Token{{FloatLit, "1e5"}}, false},
	{"-1e5", []Token{{FloatLit, "-1e5"}}, false},
	{"1e+5", []Token{{FloatLit, "1e+5"}}, false},
	{"1e-5", []Token{{FloatLit, "1e-5"}}, false},
	{"-2E+3", []Token{{FloatLit, "-2E+3"}}, false},
	{"420E-1", []Token{{FloatLit, "420E-1"}}, false},
	{"1E5", []Token{{FloatLit, "1E5"}}, false},

	// Partial numbers.
	{"01234_5", []Token{{IntLit, "01234"}, {Identifier, "_5"}}, false},
	{"1x2345", []Token{{IntLit, "1"}, {Identifier, "x2345"}}, false},
	{"0x", []Token{{IntLit, "0"}, {Identifier, "x"}}, false},
	{"0o", []Token{{IntLit, "0"}, {Identifier, "o"}}, false},
	{"0o7e5", []Token{{IntLit, "0o7"}, {Identifier, "e5"}}, false},
	{"1e", []Token{{IntLit, "1"}, {Identifier, "e"}}, false},
	{"1E", []Token{{IntLit, "1"}, {Identifier, "E"}}, false},
	{"1.2e", []Token{{FloatLit, "1.2"}, {Identifier, "e"}}, false},
	{"1.2Ea", []Token{{FloatLit, "1.2"}, {Identifier, "Ea"}}, false},

	// Invalid numbers.
	{"0123+45", nil, true},
	{"+1", nil, true},
	{"-", nil, true},
	{"0.", nil, true},
	{"0xaF.2", nil, true},
	{"0x1e+5", nil, true},
	{"1.e5", nil, true},
	{"1e+", nil, true},
	{"1e-", nil, true},
	{"1E+", nil, true},
	{"1E-", nil, true},
	{"1e--5", nil, true},
	{"1.2e-", nil, true},
	{"1.2e+", nil, true},
	{"1.2.3", nil, true},

	// Ranges.
	{"12..345", []Token{{IntLit, "12"}, {Range, ".."}, {IntLit, "345"}}, false},
	{"123..45", []Token{{IntLit, "123"}, {Range, ".."}, {IntLit, "45"}}, false},
	{"0x1..45", []Token{{IntLit, "0x1"}, {Range, ".."}, {IntLit, "45"}}, false},
	{"0o1..45", []Token{{IntLit, "0o1"}, {Range, ".."}, {IntLit, "45"}}, false},
	{"1e5..2e5", []Token{{FloatLit, "1e5"}, {Range, ".."}, {FloatLit, "2e5"}}, false},
	{"1 .. 5", []Token{{IntLit, "1"}, {Range, ".."}, {IntLit, "5"}}, false},
	{"1 .. -2", []Token{{IntLit, "1"}, {Range, ".."}, {IntLit, "-2"}}, false},
	{"-10 .. -2", []Token{{IntLit, "-10"}, {Range, ".."}, {IntLit, "-2"}}, false},
	{"1.0 .. 2.5", []Token{{FloatLit, "1.0"}, {Range, ".."}, {FloatLit, "2.5"}}, false},
	{"1..", []Token{{IntLit, "1"}, {Range, ".."}}, false},

	// Annotations.
	{"::foo", []Token{{AnnStart, "::"}, {Identifier, "foo"}}, false},
	{":: foo", []Token{{AnnStart, "::"}, {Identifier, "foo"}}, false},
	{":: 123", []Token{{AnnStart, "::"}, {IntLit, "123"}}, false},
	{"::", []Token{{AnnStart, "::"}}, false},
	{"::  ", []Token{{AnnStart, "::"}}, false},
	{":: ::", []Token{{AnnStart, "::"}, {AnnStart, "::"}}, false},

	// Supported keywords.
	{"array", []Token{{Array, "array"}}, false},
	{"bool", []Token{{BoolType, "bool"}}, false},
	{"constraint", []Token{{Constraint, "constraint"}}, false},
	{"false", []Token{{BoolLit, "false"}}, false},
	{"float", []Token{{FloatType, "float"}}, false},
	{"int", []Token{{IntType, "int"}}, false},
	{"maximize", []Token{{Maximize, "maximize"}}, false},
	{"minimize", []Token{{Minimize, "minimize"}}, false},
	{"of", []Token{{Of, "of"}}, false},
	{"predicate", []Token{{Predicate, "predicate"}}, false},
	{"satisfy", []Token{{Satisfy, "satisfy"}}, false},
	{"set", []Token{{Set, "set"}}, false},
	{"solve", []Token{{Solve, "solve"}}, false},
	{"true", []Token{{BoolLit, "true"}}, false},
	{"var", []Token{{Var, "var"}}, false},

	// Unsupported keywords.
	{"ann", nil, true},
	{"annotation", nil, true},
	{"any", nil, true},
	{"case", nil, true},
	{"diff", nil, true},
	{"div", nil, true},
	{"else", nil, true},
	{"elseif", nil, true},
	{"endif", nil, true},
	{"enum", nil, true},
	{"function", nil, true},
	{"if", nil, true},
	{"in", nil, true},
	{"include", nil, true},
	{"intersect", nil, true},
	{"let", nil, true},
	{"list", nil, true},
	{"mod", nil, true},
	{"not", nil, true},
	{"op", nil, true},
	{"opt", nil, true},
	{"output", nil, true},
	{"par", nil, true},
	{"record", nil, true},
	{"string", nil, true},
	{"subset", nil, true},
	{"superset", nil, true},
	{"symdiff", nil, true},
	{"test", nil, true},
	{"then", nil, true},
	{"tuple", nil, true},
	{"type", nil, true},
	{"union", nil, true},
	{"where", nil, true},
	{"xor", nil, true},
	{"var int: if = 1;", nil, true},

	// Identifiers.
	{"_", []Token{{Identifier, "_"}}, false},
	{"_foo", []Token{{Identifier, "_foo"}}, false},
	{"_objective", []Token{{Identifier, "_objective"}}, false},
	{"_123", []Token{{Identifier, "_123"}}, false},
	{"__a_b_0", []Token{{Identifier, "__a_b_0"}}, false},
	{"var int: _objective;", []Token{{Var, "var"}, {IntType, "int"}, {Colon, ":"}, {Identifier, "_objective"}, {EOI, ";"}}, false},

	// Non-ASCII letters and digits are rejected outside strings and comments.
	{"é", nil, true},
	{"fooé", nil, true},
	{"_é", nil, true},
	{"αβγ", nil, true},
	{"²", nil, true},
	{"٣", nil, true},
	{"-٣", nil, true},
	{"1٣", nil, true},

	// Strings.
	{`""`, []Token{{StringLit, `""`}}, false},
	{`" foo  "`, []Token{{StringLit, `" foo  "`}}, false},
	{`"foo bar"`, []Token{{StringLit, `"foo bar"`}}, false},
	{`"foo" "bar"`, []Token{{StringLit, `"foo"`}, {StringLit, `"bar"`}}, false},
	{`"foo\" \\"`, []Token{{StringLit, `"foo\" \\"`}}, false},
	{`"foo\nbar"`, []Token{{StringLit, `"foo\nbar"`}}, false},
	{`"café ² ٣"`, []Token{{StringLit, `"café ² ٣"`}}, false},
	{"\"a\u00a0b\u3000c\"", []Token{{StringLit, "\"a\u00a0b\u3000c\""}}, false},

	// Invalid strings.
	{`"`, nil, true},
	{`"\"`, nil, true},
	{"\"foo\nbar\"", nil, true},
	{"\"\n\"", nil, true},
	{"\"foo\\\nbar\"", nil, true},
	{"\"foo\\\\\nbar\"", nil, true},

	// Arrays.
	{"[]", []Token{{ArrayStart, "["}, {ArrayEnd, "]"}}, false},
	{"[0]", []Token{{ArrayStart, "["}, {IntLit, "0"}, {ArrayEnd, "]"}}, false},
	{"[1, 2]", []Token{{ArrayStart, "["}, {IntLit, "1"}, {Comma, ","}, {IntLit, "2"}, {ArrayEnd, "]"}}, false},

	// Tuples.
	{"()", []Token{{TupleStart, "("}, {TupleEnd, ")"}}, false},
	{"(0)", []Token{{TupleStart, "("}, {IntLit, "0"}, {TupleEnd, ")"}}, false},
	{"(1, 2)", []Token{{TupleStart, "("}, {IntLit, "1"}, {Comma, ","}, {IntLit, "2"}, {TupleEnd, ")"}}, false},

	// Set.
	{"{}", []Token{{SetStart, "{"}, {SetEnd, "}"}}, false},
	{"{0}", []Token{{SetStart, "{"}, {IntLit, "0"}, {SetEnd, "}"}}, false},
	{"{1, 2}", []Token{{SetStart, "{"}, {IntLit, "1"}, {Comma, ","}, {IntLit, "2"}, {SetEnd, "}"}}, false},

	// Comment.
	{
		input: "%% comment line; var :: solve : %&_@!",
		want:  []Token{{Comment, "%% comment line; var :: solve : %&_@!"}},
	},
	{
		input: "%% comment 1\n%% comment 2",
		want:  []Token{{Comment, "%% comment 1"}, {Comment, "%% comment 2"}},
	},
	{
		input: "% café ² ٣",
		want:  []Token{{Comment, "% café ² ٣"}},
	},

	// Empty and ASCII whitespace inputs.
	{"", nil, false},
	{"   \t\r\n\v\f  ", nil, false},
	{
		input: "var\vint\f:\rx\t=\n1;",
		want: []Token{
			{Var, "var"},
			{IntType, "int"},
			{Colon, ":"},
			{Identifier, "x"},
			{Assign, "="},
			{IntLit, "1"},
			{EOI, ";"},
		},
	},

	// Non-ASCII whitespace is rejected outside strings and comments.
	{"\u00a0", nil, true},
	{"\u3000", nil, true},
	{"\u2003", nil, true},
	{"var\u00a0int: x;", nil, true},
	{"var\u3000int: x;", nil, true},

	// NUL bytes must not be mistaken for EOF.
	{"\x00", nil, true},
	{"a\x00b", nil, true},

	// Sample instructions.
	{
		input: "  var  bool: X_VAR_::foo :: bar = Y_VAR_;",
		want: []Token{
			{Var, "var"},
			{BoolType, "bool"},
			{Colon, ":"},
			{Identifier, "X_VAR_"},
			{AnnStart, "::"},
			{Identifier, "foo"},
			{AnnStart, "::"},
			{Identifier, "bar"},
			{Assign, "="},
			{Identifier, "Y_VAR_"},
			{EOI, ";"},
		},
	},
}

func TestTokenizer_Tokenize(t *testing.T) {
	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			tok := Tokenizer{}
			got, gotErr := tok.Tokenize(tc.input)

			if tc.wantErr && gotErr == nil {
				t.Errorf("Tokenize(%q): want error, got nil", tc.input)
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("Tokenize(%q): want no error, got %s", tc.input, gotErr)
			}

			want := tc.want
			if !tc.wantErr {
				want = append(want, Token{EOF, ""})
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Tokenize(%q): mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestTokenizer_TokenizeNoAliasing(t *testing.T) {
	var tz Tokenizer

	first, err := tz.Tokenize("var int: x = 1;")
	if err != nil {
		t.Fatalf("first Tokenize unexpected error: %v", err)
	}
	wantFirst := []Token{
		{Var, "var"},
		{IntType, "int"},
		{Colon, ":"},
		{Identifier, "x"},
		{Assign, "="},
		{IntLit, "1"},
		{EOI, ";"},
		{EOF, ""},
	}

	// Second call reuses the same Tokenizer and must not overwrite first.
	second, err := tz.Tokenize("solve satisfy;")
	if err != nil {
		t.Fatalf("second Tokenize unexpected error: %v", err)
	}
	wantSecond := []Token{
		{Solve, "solve"},
		{Satisfy, "satisfy"},
		{EOI, ";"},
		{EOF, ""},
	}

	// An error call must not corrupt previously returned slices either.
	if _, err := tz.Tokenize("if"); err == nil {
		t.Fatalf("third Tokenize: want error, got nil")
	}

	// A subsequent valid call after an error must succeed and stay isolated.
	third, err := tz.Tokenize("1 .. 5")
	if err != nil {
		t.Fatalf("fourth Tokenize unexpected error: %v", err)
	}
	wantThird := []Token{
		{IntLit, "1"},
		{Range, ".."},
		{IntLit, "5"},
		{EOF, ""},
	}

	if diff := cmp.Diff(wantFirst, first); diff != "" {
		t.Errorf("first slice mutated after reuse (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantSecond, second); diff != "" {
		t.Errorf("second slice mutated after reuse (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantThird, third); diff != "" {
		t.Errorf("third slice mismatch (-want +got):\n%s", diff)
	}
}

func TestTokenizer_AppendTokens(t *testing.T) {
	tests := []struct {
		name    string
		dst     []Token
		input   string
		want    []Token
		wantErr bool
	}{
		{
			name:  "nil dst",
			dst:   nil,
			input: "var int: x = 1;",
			want: []Token{
				{Var, "var"},
				{IntType, "int"},
				{Colon, ":"},
				{Identifier, "x"},
				{Assign, "="},
				{IntLit, "1"},
				{EOI, ";"},
				{EOF, ""},
			},
		},
		{
			name:  "non-empty prefix grows dst",
			dst:   []Token{{Comment, "% prefix"}},
			input: "solve satisfy;",
			want: []Token{
				{Comment, "% prefix"},
				{Solve, "solve"},
				{Satisfy, "satisfy"},
				{EOI, ";"},
				{EOF, ""},
			},
		},
		{
			name: "non-empty prefix with spare capacity",
			dst: func() []Token {
				buf := make([]Token, 1, 16)
				buf[0] = Token{Identifier, "pre"}
				return buf
			}(),
			input: "1 .. 5",
			want: []Token{
				{Identifier, "pre"},
				{IntLit, "1"},
				{Range, ".."},
				{IntLit, "5"},
				{EOF, ""},
			},
		},
		{
			name:  "empty input with nil dst",
			dst:   nil,
			input: "",
			want:  []Token{{EOF, ""}},
		},
		{
			name:  "whitespace input with nil dst",
			dst:   nil,
			input: "  \t\r\n\v\f  ",
			want:  []Token{{EOF, ""}},
		},
		{
			name:  "empty input preserves prefix ending in Error token",
			dst:   []Token{{Error, "prior"}},
			input: "",
			want:  []Token{{Error, "prior"}, {EOF, ""}},
		},
		{
			name:    "invalid input with nil dst",
			dst:     nil,
			input:   "if",
			want:    nil,
			wantErr: true,
		},
		{
			name:    "invalid input with non-empty prefix",
			dst:     []Token{{IntLit, "1"}},
			input:   `"unterminated`,
			want:    nil,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var tz Tokenizer
			got, err := tz.AppendTokens(tc.dst, tc.input)
			if tc.wantErr && err == nil {
				t.Fatalf("AppendTokens(%q): want error, got nil", tc.input)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("AppendTokens(%q): unexpected error: %v", tc.input, err)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("AppendTokens(%q) mismatch (-want +got):\n%s", tc.input, diff)
			}
		})
	}
}

func TestTokenizer_AppendTokensReuseAndIsolation(t *testing.T) {
	var tz Tokenizer

	// Reuse a single caller-owned buffer across valid calls, an error call,
	// and a subsequent valid call.
	buf := make([]Token, 0, 32)
	basePtr := &buf[:1][0]

	first, err := tz.AppendTokens(buf[:0], "var int: x = 1;")
	if err != nil {
		t.Fatalf("first AppendTokens unexpected error: %v", err)
	}
	if &first[0] != basePtr {
		t.Fatalf("first AppendTokens did not reuse caller backing array")
	}

	if got, err := tz.AppendTokens(first[:0], "if"); err == nil || got != nil {
		t.Fatalf("error AppendTokens: got (%v, %v), want (nil, non-nil error)", got, err)
	}

	// Tokenizer state must reset cleanly after an error.
	second, err := tz.AppendTokens(buf[:0], "solve satisfy;")
	if err != nil {
		t.Fatalf("second AppendTokens unexpected error: %v", err)
	}
	if &second[0] != basePtr {
		t.Fatalf("second AppendTokens did not reuse caller backing array")
	}
	wantSecond := []Token{
		{Solve, "solve"},
		{Satisfy, "satisfy"},
		{EOI, ";"},
		{EOF, ""},
	}
	if diff := cmp.Diff(wantSecond, second); diff != "" {
		t.Fatalf("second AppendTokens mismatch (-want +got):\n%s", diff)
	}

	// Calling Tokenize on the same Tokenizer must not mutate the slice
	// populated by AppendTokens.
	tokOut, err := tz.Tokenize("1 .. 5")
	if err != nil {
		t.Fatalf("Tokenize after AppendTokens unexpected error: %v", err)
	}
	if diff := cmp.Diff(wantSecond, second); diff != "" {
		t.Errorf("AppendTokens buffer mutated by subsequent Tokenize (-want +got):\n%s", diff)
	}
	wantTokOut := []Token{
		{IntLit, "1"},
		{Range, ".."},
		{IntLit, "5"},
		{EOF, ""},
	}
	if diff := cmp.Diff(wantTokOut, tokOut); diff != "" {
		t.Errorf("Tokenize output mismatch (-want +got):\n%s", diff)
	}

	// Subsequent AppendTokens with a separate buffer must not mutate either
	// previous result or retain a reference to the caller's slice.
	third, err := tz.AppendTokens(nil, "true")
	if err != nil {
		t.Fatalf("third AppendTokens unexpected error: %v", err)
	}
	if diff := cmp.Diff(wantSecond, second); diff != "" {
		t.Errorf("second slice mutated by separate AppendTokens (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff(wantTokOut, tokOut); diff != "" {
		t.Errorf("Tokenize slice mutated by subsequent AppendTokens (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]Token{{BoolLit, "true"}, {EOF, ""}}, third); diff != "" {
		t.Errorf("third AppendTokens mismatch (-want +got):\n%s", diff)
	}

	// An error in AppendTokens must also not retain dst for subsequent Tokenize
	// calls.
	errPrefix := make([]Token, 1, 8)
	errPrefix[0] = Token{Identifier, "sentinel"}
	if got, err := tz.AppendTokens(errPrefix, "if"); err == nil || got != nil {
		t.Fatalf("AppendTokens error with prefix: got (%v, %v), want (nil, non-nil error)", got, err)
	}
	if _, err := tz.Tokenize("1 .. 5"); err != nil {
		t.Fatalf("Tokenize after AppendTokens error unexpected error: %v", err)
	}
	if want := (Token{Identifier, "sentinel"}); errPrefix[0] != want {
		t.Errorf("errPrefix[0] mutated by subsequent Tokenize: got %v, want %v", errPrefix[0], want)
	}
}

func TestTokenizer_AppendTokensZeroAllocs(t *testing.T) {
	var tz Tokenizer
	buf, err := tz.AppendTokens(nil, benchmarkInput)
	if err != nil {
		t.Fatalf("warmup AppendTokens failed: %v", err)
	}

	allocs := testing.AllocsPerRun(100, func() {
		var err error
		buf, err = tz.AppendTokens(buf[:0], benchmarkInput)
		if err != nil {
			t.Fatalf("AppendTokens failed: %v", err)
		}
	})
	if allocs != 0 {
		t.Errorf("AppendTokens allocated %.1f times per run, want 0", allocs)
	}
}

func TestToken_String(t *testing.T) {
	testCases := []struct {
		token Token
		want  string
	}{
		{
			token: Token{},
			want:  `Token{Error ""}`,
		},
		{
			token: Token{EOF, ""},
			want:  `Token{EOF ""}`,
		},
		{
			token: Token{IntLit, "123"},
			want:  `Token{IntLit "123"}`,
		},
		{
			token: Token{Type(-1), "foobar"},
			want:  `Token{Type(-1) "foobar"}`,
		},
	}

	for _, tc := range testCases {
		if got := tc.token.String(); got != tc.want {
			t.Errorf("(%#v).String(): want %q, got %q", tc.token, tc.want, got)
		}
	}
}

func FuzzTokenize(f *testing.F) {
	for _, tc := range testCases {
		f.Add(tc.input)
	}
	f.Add("\xff")
	f.Add("\"\\\\\"")
	f.Add("var 1 .. 10: _x :: output_var = 1e-2;\nsolve minimize _x;")

	f.Fuzz(func(t *testing.T, input string) {
		var tz Tokenizer
		tokens, err := tz.Tokenize(input)
		appended, appendErr := tz.AppendTokens(nil, input)
		if (err == nil) != (appendErr == nil) {
			t.Fatalf("Tokenize(%q) err=%v, AppendTokens err=%v", input, err, appendErr)
		}
		if err != nil {
			if tokens != nil {
				t.Fatalf("Tokenize(%q): err=%v, want nil tokens, got %v", input, err, tokens)
			}
			if appended != nil {
				t.Fatalf("AppendTokens(%q): err=%v, want nil tokens, got %v", input, appendErr, appended)
			}
			return
		}
		if diff := cmp.Diff(tokens, appended); diff != "" {
			t.Fatalf("AppendTokens(%q) mismatch vs Tokenize (-Tokenize +AppendTokens):\n%s", input, diff)
		}
		if len(tokens) == 0 {
			t.Fatalf("Tokenize(%q): got empty token slice with nil error", input)
		}
		last := tokens[len(tokens)-1]
		if last != (Token{EOF, ""}) {
			t.Fatalf("Tokenize(%q): last token = %v, want %v", input, last, Token{EOF, ""})
		}
		for i, tok := range tokens[:len(tokens)-1] {
			if tok.Type == Error {
				t.Fatalf("Tokenize(%q): unexpected Error token at index %d: %v", input, i, tok)
			}
			if tok.Type == EOF {
				t.Fatalf("Tokenize(%q): premature EOF token at index %d: %v", input, i, tok)
			}
			if tok.Value == "" {
				t.Fatalf("Tokenize(%q): empty value for non-EOF token at index %d: %v", input, i, tok)
			}
		}
	})
}

const benchmarkInput = `
% Sample FlatZinc model for benchmarking
predicate fzn_all_different_int(array [int] of var int: x);
int: n = 0x10;
float: scale = 420E-1;
array [1 .. 4] of int: weights = [1, -2, 0o7, 42];
var 0 .. 100: _objective :: output_var;
var 0.0 .. 1e5: y :: defines_var(y);
var set of {1, 2, 3}: s;
constraint int_lin_le(weights, [1, 2, 3, 4], _objective) :: domain;
constraint fzn_all_different_int([_objective, 1]);
solve :: int_search([_objective], first_fail, indomain_min, complete) minimize _objective;
`

func BenchmarkTokenize(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(benchmarkInput)))

	var tz Tokenizer
	var n int
	for i := 0; i < b.N; i++ {
		tokens, err := tz.Tokenize(benchmarkInput)
		if err != nil {
			b.Fatalf("Tokenize failed: %v", err)
		}
		n += len(tokens)
	}
	if n == 0 {
		b.Fatal("expected non-zero token count")
	}
}

func BenchmarkAppendTokens(b *testing.B) {
	b.ReportAllocs()
	b.SetBytes(int64(len(benchmarkInput)))

	var tz Tokenizer
	tokens, err := tz.AppendTokens(nil, benchmarkInput)
	if err != nil {
		b.Fatalf("AppendTokens warmup failed: %v", err)
	}

	b.ResetTimer()
	var n int
	for i := 0; i < b.N; i++ {
		tokens, err = tz.AppendTokens(tokens[:0], benchmarkInput)
		if err != nil {
			b.Fatalf("AppendTokens failed: %v", err)
		}
		n += len(tokens)
	}
	if n == 0 {
		b.Fatal("expected non-zero token count")
	}
}
