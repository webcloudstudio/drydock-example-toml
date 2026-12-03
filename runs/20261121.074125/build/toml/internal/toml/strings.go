package toml

import (
	"strings"
	"unicode"
)

// parseBasicString parses a single-line basic string at '"'. Escapes are
// processed; newlines and disallowed control characters are errors.
func (p *parser) parseBasicString() (string, error) {
	p.pos++
	var b strings.Builder
	for {
		if p.eof() {
			return "", p.errorf("unterminated basic string")
		}
		c := p.peek()
		switch {
		case c == '"':
			p.pos++
			return b.String(), nil
		case c == '\\':
			r, err := p.parseEscape()
			if err != nil {
				return "", err
			}
			b.WriteRune(r)
		case isDisallowedControl(c) || c == '\n' || c == '\r':
			return "", p.errorf("control character 0x%02X not allowed in a basic string", c)
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
}

// parseLiteralString parses a single-line literal string that opens with a
// single quote. No escapes are processed; newlines and disallowed control
// characters are errors.
func (p *parser) parseLiteralString() (string, error) {
	p.pos++
	start := p.pos
	for {
		if p.eof() {
			return "", p.errorf("unterminated literal string")
		}
		c := p.peek()
		if c == '\'' {
			s := p.src[start:p.pos]
			p.pos++
			return s, nil
		}
		if isDisallowedControl(c) || c == '\n' || c == '\r' {
			return "", p.errorf("control character 0x%02X not allowed in a literal string", c)
		}
		p.pos++
	}
}

// parseMultilineBasic parses a multi-line basic string at `"""`. The newline
// right after the opening delimiter is trimmed, escapes are processed, and a
// backslash at the end of a line trims the following whitespace and newlines.
func (p *parser) parseMultilineBasic() (string, error) {
	p.pos += 3
	p.trimOpeningNewline()
	var b strings.Builder
	for {
		if p.eof() {
			return "", p.errorf("unterminated multi-line basic string")
		}
		c := p.peek()
		switch {
		case c == '"':
			content, closes, err := p.quoteRun('"')
			if err != nil {
				return "", err
			}
			b.WriteString(content)
			if closes {
				return b.String(), nil
			}
		case c == '\\':
			if p.atLineEndingBackslash() {
				p.skipLineEndingBackslash()
				continue
			}
			r, err := p.parseEscape()
			if err != nil {
				return "", err
			}
			b.WriteRune(r)
		case p.newlineLen() > 0:
			n := p.newlineLen()
			b.WriteString(p.src[p.pos : p.pos+n])
			p.pos += n
		case isDisallowedControl(c):
			return "", p.errorf("control character 0x%02X not allowed in a multi-line string", c)
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
}

// parseMultilineLiteral parses a multi-line literal string that opens with
// three single quotes. The
// newline right after the opening delimiter is trimmed and no escapes are
// processed.
func (p *parser) parseMultilineLiteral() (string, error) {
	p.pos += 3
	p.trimOpeningNewline()
	var b strings.Builder
	for {
		if p.eof() {
			return "", p.errorf("unterminated multi-line literal string")
		}
		c := p.peek()
		switch {
		case c == '\'':
			content, closes, err := p.quoteRun('\'')
			if err != nil {
				return "", err
			}
			b.WriteString(content)
			if closes {
				return b.String(), nil
			}
		case p.newlineLen() > 0:
			n := p.newlineLen()
			b.WriteString(p.src[p.pos : p.pos+n])
			p.pos += n
		case isDisallowedControl(c):
			return "", p.errorf("control character 0x%02X not allowed in a multi-line literal string", c)
		default:
			b.WriteByte(c)
			p.pos++
		}
	}
}

// trimOpeningNewline skips one newline immediately after an opening
// multi-line delimiter.
func (p *parser) trimOpeningNewline() {
	p.pos += p.newlineLen()
}

// quoteRun consumes a run of quote characters q inside a multi-line string.
// A run of one or two quotes is content. A run of three to five ends the
// string: the first three are the closing delimiter and any extra are content.
// A longer run is an error. It returns the content quotes and whether the
// string closed.
func (p *parser) quoteRun(q byte) (string, bool, error) {
	n := 0
	for p.pos+n < len(p.src) && p.src[p.pos+n] == q {
		n++
	}
	if n < 3 {
		p.pos += n
		return strings.Repeat(string(q), n), false, nil
	}
	if n > 5 {
		return "", false, p.errorf("too many quotation marks in a multi-line string")
	}
	p.pos += n
	return strings.Repeat(string(q), n-3), true, nil
}

// atLineEndingBackslash reports whether the backslash at pos is followed by
// optional spaces or tabs and then a newline.
func (p *parser) atLineEndingBackslash() bool {
	j := p.pos + 1
	for j < len(p.src) && (p.src[j] == ' ' || p.src[j] == '\t') {
		j++
	}
	if j >= len(p.src) {
		return false
	}
	if p.src[j] == '\n' {
		return true
	}
	return p.src[j] == '\r' && j+1 < len(p.src) && p.src[j+1] == '\n'
}

// skipLineEndingBackslash consumes a line-ending backslash together with all
// following whitespace and newlines, up to the next non-whitespace character.
func (p *parser) skipLineEndingBackslash() {
	p.pos++
	for !p.eof() {
		switch {
		case p.peek() == ' ' || p.peek() == '\t':
			p.pos++
		case p.newlineLen() > 0:
			p.pos += p.newlineLen()
		default:
			return
		}
	}
}

// parseEscape parses the escape sequence at the backslash at pos and returns
// the character it names. Only the escapes TOML lists are accepted.
func (p *parser) parseEscape() (rune, error) {
	p.pos++
	if p.eof() {
		return 0, p.errorf("unterminated escape sequence")
	}
	c := p.peek()
	p.pos++
	switch c {
	case 'b':
		return '\b', nil
	case 't':
		return '\t', nil
	case 'n':
		return '\n', nil
	case 'f':
		return '\f', nil
	case 'r':
		return '\r', nil
	case '"':
		return '"', nil
	case '\\':
		return '\\', nil
	case 'u':
		return p.parseHexScalar(4)
	case 'U':
		return p.parseHexScalar(8)
	}
	return 0, p.errorf("invalid escape sequence \\%c", c)
}

// parseHexScalar reads n hex digits at pos and returns the Unicode scalar
// value they encode. Surrogates and values above U+10FFFF are errors.
func (p *parser) parseHexScalar(n int) (rune, error) {
	if p.pos+n > len(p.src) {
		return 0, p.errorf("truncated unicode escape")
	}
	var v uint32
	for i := 0; i < n; i++ {
		d, ok := hexValue(p.src[p.pos+i])
		if !ok {
			return 0, p.errorf("invalid hex digit %q in unicode escape", p.src[p.pos+i])
		}
		v = v<<4 | uint32(d)
	}
	p.pos += n
	if v > unicode.MaxRune || (v >= 0xD800 && v <= 0xDFFF) {
		return 0, p.errorf("unicode escape U+%X is not a scalar value", v)
	}
	return rune(v), nil
}

// hexValue returns the value of a hex digit.
func hexValue(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	}
	return 0, false
}
