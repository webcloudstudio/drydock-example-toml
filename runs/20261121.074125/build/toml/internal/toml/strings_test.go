package toml

import "testing"

func TestDecodeStrings(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "basic compact escapes",
			src:  `s = "\b\t\n\f\r\"\\"` + "\n",
			want: `{"s":{"type":"string","value":"\b\t\n\f\r\"\\"}}`,
		},
		{
			name: "basic unicode escapes",
			src:  `s = "\u00e9\U0001F600"` + "\n",
			want: `{"s":{"type":"string","value":"é😀"}}`,
		},
		{
			name: "basic tab character allowed",
			src:  "s = \"a\tb\"\n",
			want: `{"s":{"type":"string","value":"a\tb"}}`,
		},
		{
			name: "empty basic string",
			src:  `s = ""` + "\n",
			want: `{"s":{"type":"string","value":""}}`,
		},
		{
			name: "basic string with escaped quote and backslash",
			src:  `s = "say \"hi\" \\ bye"` + "\n",
			want: `{"s":{"type":"string","value":"say \"hi\" \\ bye"}}`,
		},
		{
			name: "literal keeps backslashes",
			src:  `s = 'C:\Users\nodejs'` + "\n",
			want: `{"s":{"type":"string","value":"C:\\Users\\nodejs"}}`,
		},
		{
			name: "literal keeps double quotes",
			src:  `s = 'say "hi"'` + "\n",
			want: `{"s":{"type":"string","value":"say \"hi\""}}`,
		},
		{
			name: "multi-line basic trims opening newline",
			src:  "s = \"\"\"\nline1\nline2\"\"\"\n",
			want: `{"s":{"type":"string","value":"line1\nline2"}}`,
		},
		{
			name: "multi-line basic without opening newline",
			src:  `s = """abc"""` + "\n",
			want: `{"s":{"type":"string","value":"abc"}}`,
		},
		{
			name: "multi-line basic trims CRLF opening newline",
			src:  "s = \"\"\"\r\nabc\"\"\"\n",
			want: `{"s":{"type":"string","value":"abc"}}`,
		},
		{
			name: "multi-line basic line-ending backslash joins lines",
			src:  "s = \"\"\"a \\\n   b\"\"\"\n",
			want: `{"s":{"type":"string","value":"a b"}}`,
		},
		{
			name: "multi-line basic backslash trims following blank lines",
			src:  "s = \"\"\"first \\\n\n   second\"\"\"\n",
			want: `{"s":{"type":"string","value":"first second"}}`,
		},
		{
			name: "multi-line basic escaped quote before closing",
			src:  `s = """a""""` + "\n",
			want: `{"s":{"type":"string","value":"a\""}}`,
		},
		{
			name: "multi-line basic two quotes inside content",
			src:  `s = """a""b"""` + "\n",
			want: `{"s":{"type":"string","value":"a\"\"b"}}`,
		},
		{
			name: "multi-line basic empty",
			src:  `s = """"""` + "\n",
			want: `{"s":{"type":"string","value":""}}`,
		},
		{
			name: "multi-line literal trims opening newline without escapes",
			src:  "s = '''\nC:\\path\\n'''\n",
			want: `{"s":{"type":"string","value":"C:\\path\\n"}}`,
		},
		{
			name: "multi-line literal quote before closing",
			src:  `s = '''a''''` + "\n",
			want: `{"s":{"type":"string","value":"a'"}}`,
		},
	})

	runRejectCases(t, []rejectCase{
		{name: "unknown escape", src: `s = "bad\q"` + "\n"},
		{name: "escape single quote in basic string", src: `s = "bad\'"` + "\n"},
		{name: "surrogate code point", src: `s = "surrogate\uD800"` + "\n"},
		{name: "unicode escape above U+10FFFF", src: `s = "\U00110000"` + "\n"},
		{name: "truncated unicode escape", src: `s = "\u12"` + "\n"},
		{name: "non-hex unicode escape", src: `s = "\u12G4"` + "\n"},
		{name: "newline in literal string", src: "s = 'one\ntwo'\n"},
		{name: "newline in basic string", src: "s = \"one\ntwo\"\n"},
		{name: "control character in basic string", src: "s = \"x\x01\"\n"},
		{name: "DEL in literal string", src: "s = 'x\x7f'\n"},
		{name: "control character in multi-line basic string", src: "s = \"\"\"a\x01\"\"\"\n"},
		{name: "lone carriage return in multi-line literal", src: "s = '''a\rb'''\n"},
		{name: "unterminated basic string", src: `s = "abc` + "\n"},
		{name: "unterminated literal string", src: `s = 'abc` + "\n"},
		{name: "unterminated multi-line basic string", src: `s = """abc`},
		{name: "unterminated multi-line literal string", src: `s = '''abc`},
		{name: "too many quotes closing multi-line basic", src: `s = """a""""""` + "\n"},
		{name: "backslash space before a non-newline is an invalid escape", src: "s = \"\"\"a\\ b\"\"\"\n"},
	})
}
