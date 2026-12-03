package toml

import (
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Shapes of the non-string, non-datetime scalars. Underscores are allowed only
// between digits, and leading zeros are rejected on decimal forms.
var (
	decimalIntRe = regexp.MustCompile(`^[+-]?(0|[1-9](_?[0-9])*)$`)
	hexIntRe     = regexp.MustCompile(`^0x[0-9a-fA-F](_?[0-9a-fA-F])*$`)
	octalIntRe   = regexp.MustCompile(`^0o[0-7](_?[0-7])*$`)
	binaryIntRe  = regexp.MustCompile(`^0b[01](_?[01])*$`)
	floatRe      = regexp.MustCompile(`^[+-]?(0|[1-9](_?[0-9])*)((\.[0-9](_?[0-9])*)([eE][+-]?[0-9](_?[0-9])*)?|[eE][+-]?[0-9](_?[0-9])*)$`)
)

// specialFloats maps the lowercase special float spellings to their canonical
// value text.
var specialFloats = map[string]string{
	"inf":  "inf",
	"+inf": "inf",
	"-inf": "-inf",
	"nan":  "nan",
	"+nan": "nan",
	"-nan": "nan",
}

// parseBareValue parses a boolean, integer, float, or datetime at pos. Tokens
// are read up to whitespace, a comment, or a line end, then checked against
// the exact shape of each form.
func (p *parser) parseBareValue() (Value, error) {
	rest := p.src[p.pos:]
	if dateRe.MatchString(rest) || timeRe.MatchString(rest) {
		return p.parseDateTime()
	}

	start := p.pos
	for !p.eof() && !isValueTerminator(p.peek()) {
		p.pos++
	}
	token := p.src[start:p.pos]
	if token == "" {
		return nil, p.errorf("expected a value")
	}

	if token == "true" || token == "false" {
		return Scalar{Type: "bool", Value: token}, nil
	}
	if text, ok := specialFloats[token]; ok {
		return Scalar{Type: "float", Value: text}, nil
	}

	clean := strings.ReplaceAll(token, "_", "")
	switch {
	case decimalIntRe.MatchString(token):
		n, err := strconv.ParseInt(clean, 10, 64)
		if err != nil {
			return nil, p.errorf("integer %s is outside the signed 64-bit range", token)
		}
		return Integer(strconv.FormatInt(n, 10)), nil
	case hexIntRe.MatchString(token):
		return p.parsePrefixedInt(clean[2:], 16, token)
	case octalIntRe.MatchString(token):
		return p.parsePrefixedInt(clean[2:], 8, token)
	case binaryIntRe.MatchString(token):
		return p.parsePrefixedInt(clean[2:], 2, token)
	case floatRe.MatchString(token):
		f, err := strconv.ParseFloat(clean, 64)
		if err != nil {
			return nil, p.errorf("float %s is out of range: %v", token, err)
		}
		return Scalar{Type: "float", Value: formatFloat(f)}, nil
	}
	return nil, p.errorf("invalid value %q", token)
}

// parsePrefixedInt converts hexadecimal, octal, or binary digits to base-10
// text. The value must fit the signed 64-bit range.
func (p *parser) parsePrefixedInt(digits string, base int, token string) (Value, error) {
	n, err := strconv.ParseInt(digits, base, 64)
	if err != nil {
		return nil, p.errorf("integer %s is outside the signed 64-bit range", token)
	}
	return Integer(strconv.FormatInt(n, 10)), nil
}

// isValueTerminator reports whether b ends a bare value token. The comma and
// closing brackets end a value inside an array or inline table.
func isValueTerminator(b byte) bool {
	switch b {
	case ' ', '\t', '\r', '\n', '#', ',', ']', '}':
		return true
	}
	return false
}

// formatFloat returns the shortest decimal text that round-trips to f.
// Infinities and NaN use the special spellings inf, -inf, and nan.
func formatFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}
