// Package toml decodes TOML v1.0.0 documents into a tagged value model.
//
// Syntax, key and table semantics, and value typing live in this package.
// The package uses the standard library only.
package toml

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Value is a node of the tagged value model: a Table, an Array, or a Scalar.
// Every implementation encodes itself as tagged JSON.
type Value interface {
	json.Marshaler
}

// Table is the tagged model of a TOML table, keyed by bare or quoted key.
// It encodes as a JSON object.
type Table map[string]Value

// MarshalJSON encodes the table as a JSON object. A nil table encodes as {}.
func (t Table) MarshalJSON() ([]byte, error) {
	if t == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(map[string]Value(t))
}

// Array is the tagged model of a TOML array. It encodes as a JSON array.
type Array []Value

// MarshalJSON encodes the array as a JSON array. A nil array encodes as [].
func (a Array) MarshalJSON() ([]byte, error) {
	if a == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]Value(a))
}

// Scalar is the tagged model of a TOML leaf value. Type names the TOML type
// (for example "integer", "bool", "string", "float", "datetime") and Value
// holds the canonical text of the value.
type Scalar struct {
	Type  string
	Value string
}

// MarshalJSON encodes the scalar as {"type": ..., "value": ...}. The value is
// always a JSON string.
func (s Scalar) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}{Type: s.Type, Value: s.Value})
}

// Integer returns a tagged integer whose value is base-10 text.
func Integer(text string) Scalar {
	return Scalar{Type: "integer", Value: text}
}

// Decode parses a TOML document and returns its tagged root table. The input
// must be valid UTF-8. Key/value pairs fill the current table, which starts as
// the root and changes with each [table] or [[array]] header. Arrays and inline
// tables are parsed as values and are closed to later extension.
func Decode(src string) (Table, error) {
	if !utf8.ValidString(src) {
		return nil, errors.New("toml: input is not valid UTF-8")
	}

	p := &parser{src: src}
	root := newTable(originHeader)
	cur := root
	for !p.eof() {
		p.skipBlank()
		if p.eof() {
			break
		}
		if p.newlineLen() > 0 {
			p.pos += p.newlineLen()
			continue
		}
		if p.peek() == '#' {
			if err := p.skipComment(); err != nil {
				return nil, err
			}
			continue
		}
		if p.peek() == '[' {
			table, err := p.parseHeader(root)
			if err != nil {
				return nil, err
			}
			cur = table
		} else if err := p.parseKeyValue(cur); err != nil {
			return nil, err
		}
		if err := p.endOfLine(); err != nil {
			return nil, err
		}
	}
	return root.toValue().(Table), nil
}

// parseHeader parses a [table] or [[array]] header at pos and returns the
// table that the following key/value pairs fill.
func (p *parser) parseHeader(root *node) (*node, error) {
	p.pos++ // the opening '['
	array := false
	if !p.eof() && p.peek() == '[' {
		array = true
		p.pos++
	}
	p.skipBlank()
	path, err := p.parseKey()
	if err != nil {
		return nil, err
	}
	p.skipBlank()
	if p.eof() || p.peek() != ']' {
		return nil, p.errorf("expected ']' after table name")
	}
	p.pos++
	if !array {
		return p.defineTable(root, path)
	}
	if p.eof() || p.peek() != ']' {
		return nil, p.errorf("expected ']]' to close array of tables name")
	}
	p.pos++
	return p.defineArrayElement(root, path)
}

// parser is a cursor over a TOML document. Every parse method advances pos
// past what it consumes and reports errors with the current line number.
type parser struct {
	src string
	pos int
}

func (p *parser) eof() bool { return p.pos >= len(p.src) }

func (p *parser) peek() byte { return p.src[p.pos] }

// peekAt returns the byte at offset n from pos, or 0 past the end.
func (p *parser) peekAt(n int) byte {
	if p.pos+n >= len(p.src) {
		return 0
	}
	return p.src[p.pos+n]
}

// line returns the 1-based line number of pos.
func (p *parser) line() int {
	n := p.pos
	if n > len(p.src) {
		n = len(p.src)
	}
	return strings.Count(p.src[:n], "\n") + 1
}

func (p *parser) errorf(format string, args ...any) error {
	return fmt.Errorf("toml: line %d: %s", p.line(), fmt.Sprintf(format, args...))
}

// skipBlank advances past spaces and tabs.
func (p *parser) skipBlank() {
	for !p.eof() && (p.peek() == ' ' || p.peek() == '\t') {
		p.pos++
	}
}

// newlineLen returns the length of the newline at pos (LF or CRLF), or 0.
func (p *parser) newlineLen() int {
	if p.eof() {
		return 0
	}
	if p.peek() == '\n' {
		return 1
	}
	if p.peek() == '\r' && p.peekAt(1) == '\n' {
		return 2
	}
	return 0
}

// isDisallowedControl reports whether b is a control character that TOML
// forbids in strings and comments. Tab is allowed; LF, CR, and the rest of
// U+0000 to U+001F, plus U+007F, are not. Callers handle newlines first.
func isDisallowedControl(b byte) bool {
	return (b < 0x20 && b != '\t') || b == 0x7f
}

// skipComment consumes a comment starting at '#', stopping before its line
// terminator or at end of input.
func (p *parser) skipComment() error {
	p.pos++
	for !p.eof() {
		if p.newlineLen() > 0 {
			return nil
		}
		if isDisallowedControl(p.peek()) {
			return p.errorf("control character 0x%02X not allowed in a comment", p.peek())
		}
		p.pos++
	}
	return nil
}

// endOfLine requires that only whitespace, an optional comment, and a line
// terminator (or end of input) follow a key/value pair.
func (p *parser) endOfLine() error {
	p.skipBlank()
	if !p.eof() && p.peek() == '#' {
		if err := p.skipComment(); err != nil {
			return err
		}
	}
	if p.eof() {
		return nil
	}
	if n := p.newlineLen(); n > 0 {
		p.pos += n
		return nil
	}
	return p.errorf("expected a newline after the value")
}

// parseKeyValue parses `key = value` and inserts it into the table cur.
func (p *parser) parseKeyValue(cur *node) error {
	path, err := p.parseKey()
	if err != nil {
		return err
	}
	p.skipBlank()
	if p.eof() || p.peek() != '=' {
		return p.errorf("expected '=' after key")
	}
	p.pos++
	p.skipBlank()
	value, err := p.parseValue()
	if err != nil {
		return err
	}
	return p.insert(cur, path, value)
}

// parseKey parses a dotted key. Whitespace around each dot is ignored.
func (p *parser) parseKey() ([]string, error) {
	var path []string
	for {
		part, err := p.parseSimpleKey()
		if err != nil {
			return nil, err
		}
		path = append(path, part)
		p.skipBlank()
		if p.eof() || p.peek() != '.' {
			return path, nil
		}
		p.pos++
		p.skipBlank()
	}
}

// parseSimpleKey parses one bare, basic-quoted, or literal-quoted key part.
func (p *parser) parseSimpleKey() (string, error) {
	if p.eof() {
		return "", p.errorf("expected a key")
	}
	switch p.peek() {
	case '"':
		return p.parseBasicString()
	case '\'':
		return p.parseLiteralString()
	}
	start := p.pos
	for !p.eof() && isBareKeyByte(p.peek()) {
		p.pos++
	}
	if p.pos == start {
		return "", p.errorf("expected a key")
	}
	return p.src[start:p.pos], nil
}

// isBareKeyByte reports whether b may appear in a bare key: ASCII letters,
// ASCII digits, underscore, and dash.
func isBareKeyByte(b byte) bool {
	switch {
	case b >= 'A' && b <= 'Z', b >= 'a' && b <= 'z', b >= '0' && b <= '9', b == '_', b == '-':
		return true
	}
	return false
}

// parseValue parses the value of a key/value pair at pos.
func (p *parser) parseValue() (Value, error) {
	if p.eof() {
		return nil, p.errorf("expected a value")
	}
	rest := p.src[p.pos:]
	switch {
	case strings.HasPrefix(rest, `"""`):
		return stringValue(p.parseMultilineBasic())
	case strings.HasPrefix(rest, `'''`):
		return stringValue(p.parseMultilineLiteral())
	case p.peek() == '"':
		return stringValue(p.parseBasicString())
	case p.peek() == '\'':
		return stringValue(p.parseLiteralString())
	case p.peek() == '[':
		return p.parseArray()
	case p.peek() == '{':
		return p.parseInlineTable()
	}
	return p.parseBareValue()
}

// stringValue wraps a parsed string as a tagged string scalar.
func stringValue(s string, err error) (Value, error) {
	if err != nil {
		return nil, err
	}
	return Scalar{Type: "string", Value: s}, nil
}
