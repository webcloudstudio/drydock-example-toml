package toml

import "testing"

func TestDecodeStandardTables(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "empty table header",
			src:  "[a]\n",
			want: `{"a":{}}`,
		},
		{
			name: "values after a header belong to that table",
			src:  "x = 1\n[a]\ny = 2\n",
			want: `{"x":{"type":"integer","value":"1"},"a":{"y":{"type":"integer","value":"2"}}}`,
		},
		{
			name: "dotted table header",
			src:  "[a.b]\n",
			want: `{"a":{"b":{}}}`,
		},
		{
			name: "table header ignores whitespace around each part",
			src:  "[ g .  h  . i ]\n",
			want: `{"g":{"h":{"i":{}}}}`,
		},
		{
			name: "basic quoted header part containing a dot is one name",
			src:  `["a.b"]` + "\n",
			want: `{"a.b":{}}`,
		},
		{
			name: "literal quoted header part",
			src:  "['x y']\n",
			want: `{"x y":{}}`,
		},
		{
			name: "table header with no trailing newline",
			src:  "[a]",
			want: `{"a":{}}`,
		},
		{
			name: "table header followed by comment",
			src:  "[a] # section\nb = 1 # value\n",
			want: `{"a":{"b":{"type":"integer","value":"1"}}}`,
		},
		{
			name: "table header with CRLF line endings",
			src:  "[a]\r\nb = 1\r\n",
			want: `{"a":{"b":{"type":"integer","value":"1"}}}`,
		},
		{
			name: "table header name may be a keyword",
			src:  "[true]\n",
			want: `{"true":{}}`,
		},
		{
			name: "super-tables are created implicitly",
			src:  "[x.y.z.w]\n",
			want: `{"x":{"y":{"z":{"w":{}}}}}`,
		},
		{
			name: "later header defines a super-table of an earlier table",
			src:  "[x.y.z.w]\n[x]\n",
			want: `{"x":{"y":{"z":{"w":{}}}}}`,
		},
		{
			name: "header defines an implicit super-table and gives it values",
			src:  "[x.y]\nq = 1\n[x]\nr = 2\n",
			want: `{"x":{"y":{"q":{"type":"integer","value":"1"}},"r":{"type":"integer","value":"2"}}}`,
		},
		{
			name: "header adds a sibling of an implicit super-table",
			src:  "[x.y.z]\n[x.k]\n",
			want: `{"x":{"y":{"z":{}},"k":{}}}`,
		},
		{
			name: "header defines a sub-table of a table created by dotted keys",
			src:  "a.b = 1\n[a.c]\n",
			want: `{"a":{"b":{"type":"integer","value":"1"},"c":{}}}`,
		},
		{
			name: "dotted keys inside a header table and a sub-table below them",
			src: "[fruit]\napple.color = \"red\"\napple.taste.sweet = true\n" +
				"[fruit.apple.texture]\nsmooth = true\n",
			want: `{"fruit":{"apple":{"color":{"type":"string","value":"red"},` +
				`"taste":{"sweet":{"type":"bool","value":"true"}},` +
				`"texture":{"smooth":{"type":"bool","value":"true"}}}}}`,
		},
		{
			name: "order of key/value pairs in a table does not change the result",
			src:  "[t]\nb = 1\na = 2\n",
			want: `{"t":{"a":{"type":"integer","value":"2"},"b":{"type":"integer","value":"1"}}}`,
		},
		{
			name: "two sibling tables",
			src:  "[a]\nx = 1\n[b]\nx = 2\n",
			want: `{"a":{"x":{"type":"integer","value":"1"}},"b":{"x":{"type":"integer","value":"2"}}}`,
		},
		{
			name: "same key name in two tables is not a conflict",
			src:  "[a.b]\nc = 1\n[a.d]\nc = 2\n",
			want: `{"a":{"b":{"c":{"type":"integer","value":"1"}},"d":{"c":{"type":"integer","value":"2"}}}}`,
		},
	})

	runRejectCases(t, []rejectCase{
		{name: "table header defined twice", src: "[a]\n[a]\n"},
		{name: "table header defined twice with values between", src: "[a]\nx = 1\n[a]\ny = 2\n"},
		{name: "implicit super-table defined twice by header", src: "[a.b]\n[a]\n[a]\n"},
		{name: "header defines a table that dotted keys created", src: "[fruit]\napple.color = 1\n[fruit.apple]\n"},
		{name: "header redefines a table created by a dotted key at root", src: "a.b = 1\n[a.b]\n"},
		{name: "dotted keys redefine a table defined by header", src: "[a.b.c]\nz = 9\n[a]\nb.c.t = -1\n"},
		{name: "dotted keys extend an implicit super-table", src: "[a.b.c]\n[a]\nb.x = 1\n"},
		{name: "header through an integer value", src: "a = 1\n[a.b]\n"},
		{name: "table header with the name of an integer value", src: "a = 1\n[a]\n"},
		{name: "table header redefines a value inside a table", src: "[a]\nb = 1\n[a.b]\n"},
		{name: "table header with an empty name", src: "[]\n"},
		{name: "table header with trailing dot", src: "[a.]\n"},
		{name: "table header with leading dot", src: "[.a]\n"},
		{name: "table header without closing bracket", src: "[a\n"},
		{name: "table header with trailing text", src: "[a] b\n"},
		{name: "table header with extra closing bracket", src: "[a]]\n"},
		{name: "space between opening brackets of a nested header", src: "[ [a] ]\n"},
	})
}

func TestDecodeArraysOfTables(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "single array of tables element",
			src:  "[[fruits]]\nname = \"apple\"\n",
			want: `{"fruits":[{"name":{"type":"string","value":"apple"}}]}`,
		},
		{
			name: "empty array of tables element",
			src:  "[[a]]\n",
			want: `{"a":[{}]}`,
		},
		{
			name: "each occurrence appends an element",
			src:  "[[a]]\nx = 1\n[[a]]\nx = 2\n[[a]]\nx = 3\n",
			want: `{"a":[{"x":{"type":"integer","value":"1"}},{"x":{"type":"integer","value":"2"}},{"x":{"type":"integer","value":"3"}}]}`,
		},
		{
			name: "array of tables inside an implicit parent",
			src:  "[[albums.songs]]\nname = \"s\"\n",
			want: `{"albums":{"songs":[{"name":{"type":"string","value":"s"}}]}}`,
		},
		{
			name: "sub-array refers to the most recent element",
			src: "[[albums]]\nname = \"a\"\n[[albums.songs]]\nname = \"s1\"\n" +
				"[[albums.songs]]\nname = \"s2\"\n[[albums]]\nname = \"b\"\n",
			want: `{"albums":[` +
				`{"name":{"type":"string","value":"a"},"songs":[{"name":{"type":"string","value":"s1"}},{"name":{"type":"string","value":"s2"}}]},` +
				`{"name":{"type":"string","value":"b"}}]}`,
		},
		{
			name: "table header under an array element",
			src:  "[[a]]\n[a.b]\nc = 1\n",
			want: `{"a":[{"b":{"c":{"type":"integer","value":"1"}}}]}`,
		},
		{
			name: "table header under each element of an array",
			src:  "[[a]]\n[a.b]\n[[a]]\n[a.b]\n",
			want: `{"a":[{"b":{}},{"b":{}}]}`,
		},
		{
			name: "dotted keys in an array element belong to that element",
			src:  "[[a]]\np.q = 1\n[[a]]\np.q = 2\n",
			want: `{"a":[{"p":{"q":{"type":"integer","value":"1"}}},{"p":{"q":{"type":"integer","value":"2"}}}]}`,
		},
		{
			name: "array of tables after a table of the same parent",
			src:  "[t]\nx = 1\n[[t.a]]\ny = 2\n",
			want: `{"t":{"x":{"type":"integer","value":"1"},"a":[{"y":{"type":"integer","value":"2"}}]}}`,
		},
		{
			name: "array of tables after a table with a different name",
			src:  "[a]\n[[b]]\n",
			want: `{"a":{},"b":[{}]}`,
		},
	})

	runRejectCases(t, []rejectCase{
		{name: "array of tables defined where a table exists", src: "[a]\n[[a]]\n"},
		{name: "table defined where an array of tables exists", src: "[[a]]\n[a]\n"},
		{name: "array of tables defined where an implicit table exists", src: "[a.b]\n[[a]]\n"},
		{name: "array of tables defined where a dotted table exists", src: "a.b = 1\n[[a]]\n"},
		{name: "table header with the name of an array of tables", src: "[[fruits.physical]]\n[fruits.physical]\n"},
		{name: "array of tables with the name of a table", src: "[fruits.physical]\n[[fruits.physical]]\n"},
		{name: "array of tables with the name of a value", src: "a = 1\n[[a]]\n"},
		{name: "array of tables through a value", src: "a = 1\n[[a.b]]\n"},
		{name: "array of tables with an empty name", src: "[[]]\n"},
		{name: "array of tables with a closing bracket missing", src: "[[a]\n"},
		{name: "array of tables with a space before the closing bracket", src: "[[a] ]\n"},
		{name: "array of tables with trailing text", src: "[[a]] b\n"},
		{name: "array of tables with no opening bracket", src: "[a]]\n"},
	})
}
