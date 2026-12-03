package toml

import "testing"

func TestDecodeArrays(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "empty array",
			src:  "a = []\n",
			want: `{"a":[]}`,
		},
		{
			name: "empty array with inner whitespace",
			src:  "a = [  \t ]\n",
			want: `{"a":[]}`,
		},
		{
			name: "single integer",
			src:  "a = [1]\n",
			want: `{"a":[{"type":"integer","value":"1"}]}`,
		},
		{
			name: "several integers keep their order",
			src:  "a = [1, 2, 3]\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"},{"type":"integer","value":"3"}]}`,
		},
		{
			name: "mixed types in one array",
			src:  `a = [1, "two", true, 3.5]` + "\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"string","value":"two"},{"type":"bool","value":"true"},{"type":"float","value":"3.5"}]}`,
		},
		{
			name: "nested arrays",
			src:  "a = [[1, 2], [3], []]\n",
			want: `{"a":[[{"type":"integer","value":"1"},{"type":"integer","value":"2"}],[{"type":"integer","value":"3"}],[]]}`,
		},
		{
			name: "array with no whitespace",
			src:  "a=[1,2]\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}`,
		},
		{
			name: "one trailing comma",
			src:  "a = [1, 2,]\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}`,
		},
		{
			name: "multi-line array",
			src:  "a = [\n  1,\n  2\n]\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}`,
		},
		{
			name: "multi-line array with trailing comma",
			src:  "a = [\n  1,\n  2,\n]\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}`,
		},
		{
			name: "comments before values, commas, and the closing bracket",
			src:  "a = [ # open\n  1 # one\n  , # comma\n  2\n  # before close\n]\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}`,
		},
		{
			name: "CRLF line endings inside an array",
			src:  "a = [\r\n  1,\r\n  2\r\n]\r\n",
			want: `{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}`,
		},
		{
			name: "multi-line string as an array element",
			src:  "a = [\"\"\"x\ny\"\"\"]\n",
			want: `{"a":[{"type":"string","value":"x\ny"}]}`,
		},
		{
			name: "array followed by another key",
			src:  "a = [1]\nb = 2\n",
			want: `{"a":[{"type":"integer","value":"1"}],"b":{"type":"integer","value":"2"}}`,
		},
		{
			name: "array under a table header",
			src:  "[t]\na = [1]\n",
			want: `{"t":{"a":[{"type":"integer","value":"1"}]}}`,
		},
	})
}

func TestDecodeRejectsInvalidArrays(t *testing.T) {
	runRejectCases(t, []rejectCase{
		{name: "unterminated array", src: "a = [1\n"},
		{name: "unterminated array after comma", src: "a = [1,\n"},
		{name: "missing comma between values", src: "a = [1 2]\n"},
		{name: "leading comma", src: "a = [,1]\n"},
		{name: "lone comma", src: "a = [,]\n"},
		{name: "double comma", src: "a = [1,,2]\n"},
		{name: "two trailing commas", src: "a = [1,,]\n"},
		{name: "extra closing bracket", src: "a = [1]]\n"},
		{name: "text after closing bracket", src: "a = [1] 2\n"},
		{name: "array with a bare word", src: "a = [foo]\n"},
		{name: "array with invalid number", src: "a = [0x]\n"},
		{name: "array with a disallowed control character in a comment", src: "a = [1 # \x01\n]\n"},
	})
}

func TestDecodeInlineTables(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "empty inline table",
			src:  "t = {}\n",
			want: `{"t":{}}`,
		},
		{
			name: "empty inline table with inner whitespace",
			src:  "t = {  }\n",
			want: `{"t":{}}`,
		},
		{
			name: "one pair",
			src:  "t = { a = 1 }\n",
			want: `{"t":{"a":{"type":"integer","value":"1"}}}`,
		},
		{
			name: "several pairs",
			src:  `t = { name = "Nail", edible = false, count = 2 }` + "\n",
			want: `{"t":{"name":{"type":"string","value":"Nail"},"edible":{"type":"bool","value":"false"},"count":{"type":"integer","value":"2"}}}`,
		},
		{
			name: "dotted key inside an inline table",
			src:  "t = { a.b = 1, a.c = 2 }\n",
			want: `{"t":{"a":{"b":{"type":"integer","value":"1"},"c":{"type":"integer","value":"2"}}}}`,
		},
		{
			name: "nested inline table",
			src:  "t = { inner = { x = 1 } }\n",
			want: `{"t":{"inner":{"x":{"type":"integer","value":"1"}}}}`,
		},
		{
			name: "array inside an inline table",
			src:  "t = { a = [1, 2] }\n",
			want: `{"t":{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}}`,
		},
		{
			name: "inline table inside an array",
			src:  "a = [{ x = 1 }, { x = 2 }]\n",
			want: `{"a":[{"x":{"type":"integer","value":"1"}},{"x":{"type":"integer","value":"2"}}]}`,
		},
		{
			name: "inline table with a quoted key",
			src:  `t = { "a b" = 1 }` + "\n",
			want: `{"t":{"a b":{"type":"integer","value":"1"}}}`,
		},
		{
			name: "inline table followed by a table header",
			src:  "t = { a = 1 }\n[u]\nb = 2\n",
			want: `{"t":{"a":{"type":"integer","value":"1"}},"u":{"b":{"type":"integer","value":"2"}}}`,
		},
		{
			name: "inline table spanning lines inside a value is valid",
			src:  "t = { a = [\n  1,\n  2\n] }\n",
			want: `{"t":{"a":[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]}}`,
		},
	})
}

func TestDecodeRejectsInvalidInlineTables(t *testing.T) {
	runRejectCases(t, []rejectCase{
		{name: "trailing comma", src: "t = { a = 1, }\n"},
		{name: "lone comma", src: "t = { , }\n"},
		{name: "missing comma between pairs", src: "t = { a = 1 b = 2 }\n"},
		{name: "unterminated", src: "t = { a = 1\n"},
		{name: "newline after opening brace", src: "t = {\n a = 1 }\n"},
		{name: "newline before closing brace", src: "t = { a = 1\n}\n"},
		{name: "newline between pairs", src: "t = { a = 1,\n b = 2 }\n"},
		{name: "missing equals sign", src: "t = { a 1 }\n"},
		{name: "missing value", src: "t = { a = }\n"},
		{name: "comment inside braces", src: "t = { a = 1 # c\n}\n"},
		{name: "extra closing brace", src: "t = { a = 1 }}\n"},
		{name: "duplicate key", src: "t = { a = 1, a = 2 }\n"},
	})
}

func TestDecodeInlineTableClosure(t *testing.T) {
	runRejectCases(t, []rejectCase{
		{
			name: "adding a key with a dotted key after an inline table",
			src:  "type = { name = \"Nail\" }\ntype.edible = false\n",
		},
		{
			name: "adding a key with a dotted key that reaches into an inline table",
			src:  "type = { name = \"Nail\" }\ntype.name.x = 1\n",
		},
		{
			name: "inline table redefining a dotted table",
			src:  "type.name = \"Nail\"\ntype = { edible = false }\n",
		},
		{
			name: "inline table redefining an earlier key",
			src:  "type = 1\ntype = { edible = false }\n",
		},
		{
			name: "header redefining a table an inline table assigned",
			src:  "[product]\ntype = { name = \"Nail\" }\n[product.type]\n",
		},
		{
			name: "header defining an inline table directly",
			src:  "type = { name = \"Nail\" }\n[type]\n",
		},
		{
			name: "array-of-tables header under an inline table",
			src:  "type = { name = \"Nail\" }\n[[type.items]]\n",
		},
		{
			name: "sub-table header under an inline table",
			src:  "[product]\ntype = { name = \"Nail\" }\n[product.type.more]\n",
		},
		{
			name: "array-of-tables header naming an inline table",
			src:  "type = { name = \"Nail\" }\n[[type]]\n",
		},
		{
			name: "dotted key inside an inline table cannot extend a sibling inline table",
			src:  "t = { a = { x = 1 }, a.y = 2 }\n",
		},
		{
			name: "inline table cannot redefine a key inside itself",
			src:  "t = { a = { x = 1 }, a = { y = 2 } }\n",
		},
		{
			name: "dotted key cannot extend a table held in an array",
			src:  "a = [{ x = 1 }]\na.y = 2\n",
		},
		{
			name: "array of tables cannot extend an array value",
			src:  "a = [1]\n[[a]]\n",
		},
		{
			name: "header cannot extend an array value",
			src:  "a = [1]\n[a.b]\n",
		},
	})
}
