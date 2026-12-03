package toml

import "testing"

func TestDecodeKeys(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "bare key with letters digits underscore and dash",
			src:  "bare_key-1 = 1\n",
			want: `{"bare_key-1":{"type":"integer","value":"1"}}`,
		},
		{
			name: "digit-only bare key is a string key",
			src:  "1234 = 5\n",
			want: `{"1234":{"type":"integer","value":"5"}}`,
		},
		{
			name: "boolean-looking bare key",
			src:  "true = 1\n",
			want: `{"true":{"type":"integer","value":"1"}}`,
		},
		{
			name: "basic quoted key",
			src:  `"quoted key" = 1` + "\n",
			want: `{"quoted key":{"type":"integer","value":"1"}}`,
		},
		{
			name: "literal quoted key has no escapes",
			src:  `'a\tb' = 2` + "\n",
			want: `{"a\\tb":{"type":"integer","value":"2"}}`,
		},
		{
			name: "basic quoted key processes escapes",
			src:  `"a\tb" = 3` + "\n",
			want: `{"a\tb":{"type":"integer","value":"3"}}`,
		},
		{
			name: "empty quoted key names the empty key",
			src:  `"" = 1` + "\n",
			want: `{"":{"type":"integer","value":"1"}}`,
		},
		{
			name: "quoted key containing dots is one key",
			src:  `"a.b" = 1` + "\n",
			want: `{"a.b":{"type":"integer","value":"1"}}`,
		},
		{
			name: "dotted key builds nested tables",
			src:  "a.b.c = 1\n",
			want: `{"a":{"b":{"c":{"type":"integer","value":"1"}}}}`,
		},
		{
			name: "dotted key ignores whitespace around dots",
			src:  "a . b = 1\n",
			want: `{"a":{"b":{"type":"integer","value":"1"}}}`,
		},
		{
			name: "dotted keys extend a table created implicitly",
			src:  "a.b = 1\na.c = 2\n",
			want: `{"a":{"b":{"type":"integer","value":"1"},"c":{"type":"integer","value":"2"}}}`,
		},
		{
			name: "digit-only dotted key is two string parts not a float",
			src:  `3.14159 = "pi"` + "\n",
			want: `{"3":{"14159":{"type":"string","value":"pi"}}}`,
		},
		{
			name: "keys are case sensitive",
			src:  "a = 1\nA = 2\n",
			want: `{"a":{"type":"integer","value":"1"},"A":{"type":"integer","value":"2"}}`,
		},
		{
			name: "key without spaces around equals",
			src:  "a=1\n",
			want: `{"a":{"type":"integer","value":"1"}}`,
		},
	})

	runRejectCases(t, []rejectCase{
		{name: "empty bare key", src: "= 1\n"},
		{name: "same bare key defined twice", src: "a = 1\na = 2\n"},
		{name: "same dotted key defined twice", src: "a.b = 1\na.b = 2\n"},
		{name: "quoted and bare key with equal text defined twice", src: "a = 1\n\"a\" = 2\n"},
		{name: "dotted key extends an integer", src: "fruit.apple = 1\nfruit.apple.smooth = true\n"},
		{name: "dotted key replaces a table with a value", src: "a.b.c = 1\na.b = 2\n"},
		{name: "value key then dotted key through it", src: "a = 1\na.b = 2\n"},
		{name: "dotted key with trailing dot", src: "a. = 1\n"},
		{name: "dotted key with leading dot", src: ".a = 1\n"},
		{name: "non-ASCII bare key", src: "é = 1\n"},
		{name: "two pairs on one line", src: "a = 1 b = 2\n"},
		{name: "pair followed by a value", src: "a = 1 2\n"},
	})
}
