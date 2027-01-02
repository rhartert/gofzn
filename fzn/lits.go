package fzn

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rhartert/gofzn/fzn/tok"
)

// Parsers for terminal literals
// -----------------------------
//
// Grammar:
//
//  <bool-literal>    ::= "false"
//                      | "true"
//
//  <int-literal>     ::= [-]?[0-9]+
//                      | [-]?0x[0-9A-Fa-f]+
//                      | [-]?0o[0-7]+
//
//  <float-literal>   ::= [-]?[0-9]+.[0-9]+
//                      | [-]?[0-9]+.[0-9]+[Ee][-+]?[0-9]+
//                      | [-]?[0-9]+[Ee][-+]?[0-9]+
//
//  <string-literal>  ::= '"' ... '"'
//
//  <identifier>      ::= [A-Za-z_][A-Za-z0-9_]*

func isLiteral(p *parser) bool {
	switch p.lookAhead(0).Type {
	case tok.BoolLit, tok.IntLit, tok.FloatLit:
		return true
	default:
		return isSetIntLit(p) || isSetFloatLit(p)
	}
}

func parseLiteral(p *parser) (Literal, error) {
	if isSetIntLit(p) {
		s, err := parseSetIntLit(p)
		if err != nil {
			return Literal{}, err
		}
		return Literal{Kind: LiteralSetInt, SetInt: &s}, nil
	}

	if isSetFloatLit(p) {
		s, err := parseSetFloatLit(p)
		if err != nil {
			return Literal{}, err
		}
		return Literal{Kind: LiteralSetFloat, SetFloat: &s}, nil
	}

	switch tt := p.lookAhead(0).Type; tt {
	case tok.BoolLit:
		b, err := parseBoolLit(p)
		if err != nil {
			return Literal{}, err
		}
		return Literal{Kind: LiteralBool, Bool: b}, nil
	case tok.IntLit:
		i, err := parseIntLit(p)
		if err != nil {
			return Literal{}, err
		}
		return Literal{Kind: LiteralInt, Int: i}, nil
	case tok.FloatLit:
		f, err := parseFloatLit(p)
		if err != nil {
			return Literal{}, err
		}
		return Literal{Kind: LiteralFloat, Float: f}, nil
	default:
		return Literal{}, fmt.Errorf("token is not part of valid literal: %s", tt)
	}
}

// parseBoolLit parses a bool. The function expects the parser to be positioned
// on a BoolLit token.
func parseBoolLit(p *parser) (bool, error) {
	t := p.next()
	if t.Type != tok.BoolLit {
		return false, fmt.Errorf("not a BoolLit token %s", t)
	}
	switch t.Value {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("invalid BoolLit token %s", t)
	}
}

// parseIntLit parses an int. The function expects the parser to be positioned
// on an IntLit token.
func parseIntLit(p *parser) (int, error) {
	t := p.next()
	if t.Type != tok.IntLit {
		return 0, fmt.Errorf("not a IntLit token %s", t)
	}
	i, err := parseIntValue(t.Value)
	if err != nil {
		return 0, fmt.Errorf("invalid IntLit token %s: %w", t, err)
	}
	return i, nil
}

func parseIntValue(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty integer literal")
	}

	neg := ""
	rest := s
	if rest[0] == '-' {
		neg = "-"
		rest = rest[1:]
	}

	base := 10
	switch {
	case strings.HasPrefix(rest, "0x"):
		base = 16
		rest = rest[2:]
	case strings.HasPrefix(rest, "0o"):
		base = 8
		rest = rest[2:]
	}

	if rest == "" || rest[0] == '+' || rest[0] == '-' {
		return 0, fmt.Errorf("invalid integer literal %q", s)
	}

	num := s
	if base != 10 {
		num = neg + rest
	}
	i, err := strconv.ParseInt(num, base, 0)
	if err != nil {
		return 0, err
	}
	return int(i), nil
}

// parseFloatLit parses a float. The function expects the parser to be positioned
// on a FloatLit token.
func parseFloatLit(p *parser) (float64, error) {
	t := p.next()
	if t.Type != tok.FloatLit {
		return 0, fmt.Errorf("not a FloatLit token %s", t)
	}
	f, err := strconv.ParseFloat(t.Value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid FloatLit token %s: %w", t, err)
	}
	return f, nil
}

func isStringLit(p *parser) bool {
	return p.lookAhead(0).Type == tok.StringLit
}

func parseStringLit(p *parser) (string, error) {
	t := p.next()
	if t.Type != tok.StringLit {
		return "", fmt.Errorf("not a string token %s", t)
	}
	s, err := unquoteStringLit(t.Value)
	if err != nil {
		return "", fmt.Errorf("invalid StringLit token %s: %w", t, err)
	}
	return s, nil
}

func unquoteStringLit(raw string) (string, error) {
	if len(raw) < 2 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return "", fmt.Errorf("string literal must be enclosed in double quotes")
	}
	inner := raw[1 : len(raw)-1]
	var b strings.Builder
	b.Grow(len(inner))
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		switch c {
		case '"':
			return "", fmt.Errorf("unescaped quote in string literal")
		case '\n':
			return "", fmt.Errorf("unescaped newline in string literal")
		case '\\':
			i++
			if i >= len(inner) {
				return "", fmt.Errorf("unterminated escape sequence")
			}
			switch inner[i] {
			case '"':
				b.WriteByte('"')
			case '\'':
				b.WriteByte('\'')
			case '\\':
				b.WriteByte('\\')
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'r':
				b.WriteByte('\r')
			case 'b':
				b.WriteByte('\b')
			case 'f':
				b.WriteByte('\f')
			case 'v':
				b.WriteByte('\v')
			case 'a':
				b.WriteByte('\a')
			default:
				return "", fmt.Errorf("invalid escape sequence \\%c", inner[i])
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String(), nil
}

func isIdentifier(p *parser) bool {
	return p.lookAhead(0).Type == tok.Identifier
}

func parseIdentifier(p *parser) (string, error) {
	t := p.next()
	if t.Type != tok.Identifier {
		return "", fmt.Errorf("not an identifier token %s", t)
	}
	if t.Value == "" {
		return "", fmt.Errorf("empty identifier %s", t)
	}
	return t.Value, nil
}
