package fzn

import (
	"math"
	"strconv"
	"testing"

	"github.com/rhartert/gofzn/fzn/tok"
)

func TestParserInstruction_parseBoolLit(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    bool
		wantErr bool
	}{
		{
			desc:    "nil tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc:    "empty tokens",
			tokens:  []tok.Token{},
			wantErr: true,
		},
		{
			desc:    "EOF token",
			tokens:  []tok.Token{{Type: tok.EOF}},
			wantErr: true,
		},
		{
			desc:    "EOI token",
			tokens:  []tok.Token{{Type: tok.EOI}},
			wantErr: true,
		},
		{
			desc:    "empty BoolLit value",
			tokens:  []tok.Token{{Type: tok.BoolLit}},
			wantErr: true,
		},
		{
			desc:    "wrong token type",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "true"}},
			wantErr: true,
		},
		{
			desc:    "invalid BoolLit value",
			tokens:  []tok.Token{{Type: tok.BoolLit, Value: "foo"}},
			wantErr: true,
		},
		{
			desc:   "true",
			tokens: []tok.Token{{Type: tok.BoolLit, Value: "true"}},
			want:   true,
		},
		{
			desc:   "false",
			tokens: []tok.Token{{Type: tok.BoolLit, Value: "false"}},
			want:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseBoolLit(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseBoolLit: want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseBoolLit: want no error, got %s", gotErr)
			}
			if tc.want != got {
				t.Errorf("parseBoolLit: want %v, got %v", tc.want, got)
			}
		})
	}
}

func TestParserInstruction_parseIntLit(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    int
		wantErr bool
	}{
		{
			desc:    "nil tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc:    "empty tokens",
			tokens:  []tok.Token{},
			wantErr: true,
		},
		{
			desc:    "EOF token",
			tokens:  []tok.Token{{Type: tok.EOF}},
			wantErr: true,
		},
		{
			desc:    "EOI token",
			tokens:  []tok.Token{{Type: tok.EOI}},
			wantErr: true,
		},
		{
			desc:    "wrong token type",
			tokens:  []tok.Token{{Type: tok.BoolLit}},
			wantErr: true,
		},
		{
			desc:    "empty value",
			tokens:  []tok.Token{{Type: tok.IntLit}},
			wantErr: true,
		},
		{
			desc:    "non-numeric",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "foo"}},
			wantErr: true,
		},
		{
			desc:    "trailing letters",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "42foo"}},
			wantErr: true,
		},
		{
			desc:    "bare minus",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "-"}},
			wantErr: true,
		},
		{
			desc:    "double minus",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "--1"}},
			wantErr: true,
		},
		{
			desc:    "leading plus",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "+42"}},
			wantErr: true,
		},
		{
			desc:    "minus then plus",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "-+42"}},
			wantErr: true,
		},
		{
			desc:    "empty hex digits",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "0x"}},
			wantErr: true,
		},
		{
			desc:    "empty negative hex digits",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "-0x"}},
			wantErr: true,
		},
		{
			desc:    "empty negative octal digits",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "-0o"}},
			wantErr: true,
		},
		{
			desc:    "sign after hex prefix",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "0x-2A"}},
			wantErr: true,
		},
		{
			desc:    "sign after octal prefix",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "0o+52"}},
			wantErr: true,
		},
		{
			desc:    "invalid octal digit",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "0o8"}},
			wantErr: true,
		},
		{
			desc:    "underscore separator rejected",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "1_000"}},
			wantErr: true,
		},
		{
			desc:    "positive overflow",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "99999999999999999999999999999"}},
			wantErr: true,
		},
		{
			desc:    "negative overflow",
			tokens:  []tok.Token{{Type: tok.IntLit, Value: "-99999999999999999999999999999"}},
			wantErr: true,
		},
		{
			desc:   "zero",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "0"}},
			want:   0,
		},
		{
			desc:   "negative zero",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "-0"}},
			want:   0,
		},
		{
			desc:   "decimal",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "42"}},
			want:   42,
		},
		{
			desc:   "negative decimal",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "-42"}},
			want:   -42,
		},
		{
			desc:   "leading zero decimal 012345",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "012345"}},
			want:   12345,
		},
		{
			desc:   "leading zero decimal 08",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "08"}},
			want:   8,
		},
		{
			desc:   "negative leading zero decimal -08",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "-08"}},
			want:   -8,
		},
		{
			desc:   "hexadecimal",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "0x2A"}},
			want:   42,
		},
		{
			desc:   "negative hexadecimal",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "-0x2A"}},
			want:   -42,
		},
		{
			desc:   "octal",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "0o52"}},
			want:   42,
		},
		{
			desc:   "negative octal",
			tokens: []tok.Token{{Type: tok.IntLit, Value: "-0o52"}},
			want:   -42,
		},
		{
			desc:   "math.MinInt",
			tokens: []tok.Token{{Type: tok.IntLit, Value: strconv.Itoa(math.MinInt)}},
			want:   math.MinInt,
		},
		{
			desc:   "math.MaxInt",
			tokens: []tok.Token{{Type: tok.IntLit, Value: strconv.Itoa(math.MaxInt)}},
			want:   math.MaxInt,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseIntLit(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseIntLit: want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseIntLit: want no error, got %s", gotErr)
			}
			if tc.want != got {
				t.Errorf("parseIntLit: want %d, got %d", tc.want, got)
			}
		})
	}
}

func TestParserInstruction_parseFloatLit(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    float64
		wantErr bool
	}{
		{
			desc:    "nil tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc:    "empty tokens",
			tokens:  []tok.Token{},
			wantErr: true,
		},
		{
			desc:    "EOF token",
			tokens:  []tok.Token{{Type: tok.EOF}},
			wantErr: true,
		},
		{
			desc:    "EOI token",
			tokens:  []tok.Token{{Type: tok.EOI}},
			wantErr: true,
		},
		{
			desc:    "wrong token type",
			tokens:  []tok.Token{{Type: tok.BoolLit}},
			wantErr: true,
		},
		{
			desc:    "empty value",
			tokens:  []tok.Token{{Type: tok.FloatLit}},
			wantErr: true,
		},
		{
			desc:    "non-numeric",
			tokens:  []tok.Token{{Type: tok.FloatLit, Value: "foo"}},
			wantErr: true,
		},
		{
			desc:    "trailing letters",
			tokens:  []tok.Token{{Type: tok.FloatLit, Value: "42foo"}},
			wantErr: true,
		},
		{
			desc:   "decimal float",
			tokens: []tok.Token{{Type: tok.FloatLit, Value: "42.0"}},
			want:   42,
		},
		{
			desc:   "uppercase exponent without decimal",
			tokens: []tok.Token{{Type: tok.FloatLit, Value: "420E-1"}},
			want:   42,
		},
		{
			desc:   "lowercase exponent with decimal",
			tokens: []tok.Token{{Type: tok.FloatLit, Value: "0.042e3"}},
			want:   42,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseFloatLit(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseFloatLit: want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseFloatLit: want no error, got %s", gotErr)
			}
			if tc.want != got {
				t.Errorf("parseFloatLit: want %f, got %f", tc.want, got)
			}
		})
	}
}

func TestParserInstruction_parseIdentifier(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    string
		wantErr bool
	}{
		{
			desc:    "nil tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc:    "empty tokens",
			tokens:  []tok.Token{},
			wantErr: true,
		},
		{
			desc:    "EOF token",
			tokens:  []tok.Token{{Type: tok.EOF}},
			wantErr: true,
		},
		{
			desc:    "EOI token",
			tokens:  []tok.Token{{Type: tok.EOI}},
			wantErr: true,
		},
		{
			desc:    "wrong token type",
			tokens:  []tok.Token{{Type: tok.BoolLit}},
			wantErr: true,
		},
		{
			desc:    "empty identifier",
			tokens:  []tok.Token{{Type: tok.Identifier, Value: ""}},
			wantErr: true,
		},
		{
			desc:   "valid identifier",
			tokens: []tok.Token{{Type: tok.Identifier, Value: "foo_bar42_"}},
			want:   "foo_bar42_",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseIdentifier(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseIdentifier: want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseIdentifier: want no error, got %s", gotErr)
			}
			if tc.want != got {
				t.Errorf("parseIdentifier: want %s, got %s", tc.want, got)
			}
		})
	}
}

func TestParserInstruction_parseStringLit(t *testing.T) {
	testCases := []struct {
		desc    string
		tokens  []tok.Token
		want    string
		wantErr bool
	}{
		{
			desc:    "nil tokens",
			tokens:  nil,
			wantErr: true,
		},
		{
			desc:    "empty tokens",
			tokens:  []tok.Token{},
			wantErr: true,
		},
		{
			desc:    "EOF token",
			tokens:  []tok.Token{{Type: tok.EOF}},
			wantErr: true,
		},
		{
			desc:    "EOI token",
			tokens:  []tok.Token{{Type: tok.EOI}},
			wantErr: true,
		},
		{
			desc:    "wrong token type",
			tokens:  []tok.Token{{Type: tok.BoolLit}},
			wantErr: true,
		},
		{
			desc:    "empty token value",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: ""}},
			wantErr: true,
		},
		{
			desc:    "unquoted string",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: "foobar42"}},
			wantErr: true,
		},
		{
			desc:    "single quote char",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: `"`}},
			wantErr: true,
		},
		{
			desc:    "missing closing quote",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: `"foobar`}},
			wantErr: true,
		},
		{
			desc:    "escaped closing quote",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: `"foobar\"`}},
			wantErr: true,
		},
		{
			desc:    "unescaped inner quote",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: `"foo"bar"`}},
			wantErr: true,
		},
		{
			desc:    "unknown escape sequence",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: `"foo\qbar"`}},
			wantErr: true,
		},
		{
			desc:    "raw newline in string",
			tokens:  []tok.Token{{Type: tok.StringLit, Value: "\"foo\nbar\""}},
			wantErr: true,
		},
		{
			desc:   "empty quoted string",
			tokens: []tok.Token{{Type: tok.StringLit, Value: `""`}},
			want:   "",
		},
		{
			desc:   "simple string",
			tokens: []tok.Token{{Type: tok.StringLit, Value: `"foobar42"`}},
			want:   "foobar42",
		},
		{
			desc:   "escaped quotes and backslashes",
			tokens: []tok.Token{{Type: tok.StringLit, Value: `"a\"b\'c\\d"`}},
			want:   "a\"b'c\\d",
		},
		{
			desc:   "whitespace and control escapes",
			tokens: []tok.Token{{Type: tok.StringLit, Value: `"a\nb\tc\rd\be\ff\vg\ah"`}},
			want:   "a\nb\tc\rd\be\ff\vg\ah",
		},
		{
			desc:   "trailing escaped backslash",
			tokens: []tok.Token{{Type: tok.StringLit, Value: `"foo\\"`}},
			want:   `foo\`,
		},
		{
			desc:   "utf8 string",
			tokens: []tok.Token{{Type: tok.StringLit, Value: `"héllo 世界"`}},
			want:   "héllo 世界",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			p := &parser{tokens: tc.tokens}

			got, gotErr := parseStringLit(p)

			if tc.wantErr && gotErr == nil {
				t.Errorf("parseStringLit: want error, got nil")
			}
			if !tc.wantErr && gotErr != nil {
				t.Errorf("parseStringLit: want no error, got %s", gotErr)
			}
			if tc.want != got {
				t.Errorf("parseStringLit: want %q, got %q", tc.want, got)
			}
		})
	}
}
