package toml

// parseArray parses an array at pos, which holds '['. Values may be of any
// type, mixed and nested. Whitespace, newlines, and comments may appear
// between elements. One trailing comma is allowed after the last value.
func (p *parser) parseArray() (Value, error) {
	p.pos++ // the opening '['
	arr := make(Array, 0)
	for {
		if err := p.skipWhitespaceAndComments(); err != nil {
			return nil, err
		}
		if p.eof() {
			return nil, p.errorf("unterminated array")
		}
		if p.peek() == ']' {
			p.pos++
			return arr, nil
		}
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		arr = append(arr, value)

		if err := p.skipWhitespaceAndComments(); err != nil {
			return nil, err
		}
		if p.eof() {
			return nil, p.errorf("unterminated array")
		}
		switch p.peek() {
		case ',':
			p.pos++
		case ']':
			// The loop head consumes the closing bracket.
		default:
			return nil, p.errorf("expected ',' or ']' in array")
		}
	}
}

// parseInlineTable parses a single-line inline table at pos, which holds '{'.
// It holds zero or more comma-separated key/value pairs. Dotted keys are
// allowed inside it, and a trailing comma is not. Newlines are not allowed
// between the braces. The result is a closed Table value: once the closing
// brace is read, no later statement can extend it.
func (p *parser) parseInlineTable() (Value, error) {
	p.pos++ // the opening '{'
	body := newTable(originHeader)
	p.skipBlank()
	if !p.eof() && p.peek() == '}' {
		p.pos++
		return body.toValue(), nil
	}
	for {
		path, err := p.parseKey()
		if err != nil {
			return nil, err
		}
		p.skipBlank()
		if p.eof() || p.peek() != '=' {
			return nil, p.errorf("expected '=' after key in inline table")
		}
		p.pos++
		p.skipBlank()
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		if err := p.insert(body, path, value); err != nil {
			return nil, err
		}

		p.skipBlank()
		if p.eof() {
			return nil, p.errorf("unterminated inline table")
		}
		switch p.peek() {
		case '}':
			p.pos++
			return body.toValue(), nil
		case ',':
			p.pos++
			p.skipBlank()
		default:
			return nil, p.errorf("expected ',' or '}' in inline table")
		}
	}
}

// skipWhitespaceAndComments advances past spaces, tabs, line terminators, and
// comments. It is used inside arrays, where newlines are permitted.
func (p *parser) skipWhitespaceAndComments() error {
	for !p.eof() {
		switch {
		case p.peek() == ' ' || p.peek() == '\t':
			p.pos++
		case p.newlineLen() > 0:
			p.pos += p.newlineLen()
		case p.peek() == '#':
			if err := p.skipComment(); err != nil {
				return err
			}
		default:
			return nil
		}
	}
	return nil
}
