package toml

import "testing"

func TestDecodeCommentsAndEncoding(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "comment at end of file without newline",
			src:  "a = 1 # note",
			want: `{"a":{"type":"integer","value":"1"}}`,
		},
		{
			name: "comment at end of file with newline",
			src:  "a = 1 # note\n",
			want: `{"a":{"type":"integer","value":"1"}}`,
		},
		{
			name: "tab inside comment",
			src:  "a = 1 # tab\tinside\n",
			want: `{"a":{"type":"integer","value":"1"}}`,
		},
		{
			name: "non-ASCII text in comment",
			src:  "a = 1 # café 中\n",
			want: `{"a":{"type":"integer","value":"1"}}`,
		},
		{
			name: "comment directly after basic string",
			src:  `a = "x"# note` + "\n",
			want: `{"a":{"type":"string","value":"x"}}`,
		},
		{
			name: "comment-only document",
			src:  "# only a comment\n",
			want: `{}`,
		},
		{
			name: "comment lines between pairs",
			src:  "# head\na = 1\n# middle\nb = 2\n",
			want: `{"a":{"type":"integer","value":"1"},"b":{"type":"integer","value":"2"}}`,
		},
		{
			name: "CRLF line endings",
			src:  "a = 1 # c\r\nb = 2\r\n",
			want: `{"a":{"type":"integer","value":"1"},"b":{"type":"integer","value":"2"}}`,
		},
		{
			name: "hash inside a string is not a comment",
			src:  `a = "x # y"` + "\n",
			want: `{"a":{"type":"string","value":"x # y"}}`,
		},
	})

	runRejectCases(t, []rejectCase{
		{name: "bell character in comment", src: "a = 1 # bell\x07\n"},
		{name: "DEL character in comment", src: "a = 1 # del\x7f\n"},
		{name: "lone carriage return in comment", src: "a = 1 # x\ry\n"},
		{name: "control character in literal string", src: "a = 'x\x01'\n"},
		{name: "control character in basic string", src: "a = \"x\x01\"\n"},
		{name: "invalid UTF-8 in basic string", src: "a = \"\xff\"\n"},
		{name: "invalid UTF-8 in comment", src: "a = 1 # \xff\n"},
		{name: "invalid UTF-8 truncated sequence", src: "a = \"\xe4\xb8\"\n"},
		{name: "invalid UTF-8 in key", src: "\xff = 1\n"},
	})
}
