package toml

import (
	"encoding/json"
	"reflect"
	"testing"
)

// readBack marshals v to JSON and parses the result back into a generic value,
// so tests compare decoded structure rather than JSON text.
func readBack(t *testing.T, v Value) any {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", raw, err)
	}
	return parsed
}

func parseExpected(t *testing.T, literal string) any {
	t.Helper()
	var parsed any
	if err := json.Unmarshal([]byte(literal), &parsed); err != nil {
		t.Fatalf("test fixture is not valid JSON: %v", err)
	}
	return parsed
}

func TestTaggedEncoder(t *testing.T) {
	tests := []struct {
		name  string
		value Value
		want  string
	}{
		{
			name:  "table",
			value: Table{"answer": Integer("42")},
			want:  `{"answer":{"type":"integer","value":"42"}}`,
		},
		{
			name:  "empty table",
			value: Table{},
			want:  `{}`,
		},
		{
			name:  "nil table encodes as object",
			value: Table(nil),
			want:  `{}`,
		},
		{
			name:  "nested table",
			value: Table{"outer": Table{"inner": Scalar{Type: "string", Value: "x"}}},
			want:  `{"outer":{"inner":{"type":"string","value":"x"}}}`,
		},
		{
			name:  "array",
			value: Array{Integer("1"), Integer("2")},
			want:  `[{"type":"integer","value":"1"},{"type":"integer","value":"2"}]`,
		},
		{
			name:  "empty array",
			value: Array{},
			want:  `[]`,
		},
		{
			name:  "nil array encodes as array",
			value: Array(nil),
			want:  `[]`,
		},
		{
			name:  "boolean",
			value: Scalar{Type: "bool", Value: "true"},
			want:  `{"type":"bool","value":"true"}`,
		},
		{
			name:  "string",
			value: Scalar{Type: "string", Value: "hello \"world\""},
			want:  `{"type":"string","value":"hello \"world\""}`,
		},
		{
			name:  "float",
			value: Scalar{Type: "float", Value: "3.14"},
			want:  `{"type":"float","value":"3.14"}`,
		},
		{
			name:  "datetime",
			value: Scalar{Type: "datetime", Value: "1979-05-27T07:32:00Z"},
			want:  `{"type":"datetime","value":"1979-05-27T07:32:00Z"}`,
		},
		{
			name:  "integer uses base-10 text",
			value: Integer("-17"),
			want:  `{"type":"integer","value":"-17"}`,
		},
		{
			name: "mixed table with array and scalars",
			value: Table{
				"flag":  Scalar{Type: "bool", Value: "false"},
				"items": Array{Scalar{Type: "float", Value: "1.5"}},
				"when":  Scalar{Type: "datetime", Value: "1979-05-27T00:32:00-07:00"},
			},
			want: `{"flag":{"type":"bool","value":"false"},` +
				`"items":[{"type":"float","value":"1.5"}],` +
				`"when":{"type":"datetime","value":"1979-05-27T00:32:00-07:00"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := readBack(t, tt.value)
			want := parseExpected(t, tt.want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("encoded value = %#v, want %#v", got, want)
			}
		})
	}
}

func TestDecodeAcceptsEmptyDocument(t *testing.T) {
	for _, src := range []string{"", "\n", " \t\r\n"} {
		doc, err := Decode(src)
		if err != nil {
			t.Errorf("Decode(%q) error = %v, want nil", src, err)
			continue
		}
		if got := readBack(t, doc); !reflect.DeepEqual(got, map[string]any{}) {
			t.Errorf("Decode(%q) = %#v, want empty object", src, got)
		}
	}
}

func TestDecodeBareIntegerAssignment(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{name: "plain", src: "answer = 42\n", want: "42"},
		{name: "no trailing newline", src: "answer = 42", want: "42"},
		{name: "no spaces around equals", src: "answer=42\n", want: "42"},
		{name: "zero", src: "answer = 0\n", want: "0"},
		{name: "negative", src: "answer = -17\n", want: "-17"},
		{name: "explicit plus sign normalized", src: "answer = +5\n", want: "5"},
		{name: "underscores removed", src: "answer = 1_000\n", want: "1000"},
		{name: "int64 maximum", src: "answer = 9223372036854775807\n", want: "9223372036854775807"},
		{name: "int64 minimum", src: "answer = -9223372036854775808\n", want: "-9223372036854775808"},
		{name: "bare key with dash and underscore", src: "my-key_1 = 7\n", want: "7"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Decode(tt.src)
			if err != nil {
				t.Fatalf("Decode(%q) error = %v", tt.src, err)
			}
			if len(doc) != 1 {
				t.Fatalf("Decode(%q) has %d keys, want 1", tt.src, len(doc))
			}
			for key, value := range doc {
				want := Integer(tt.want)
				if !reflect.DeepEqual(value, want) {
					t.Errorf("Decode(%q)[%q] = %#v, want %#v", tt.src, key, value, want)
				}
			}
		})
	}
}

func TestDecodeRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{name: "unterminated array", src: "answer = [\n"},
		{name: "missing equals", src: "answer 42\n"},
		{name: "missing value", src: "answer = \n"},
		{name: "missing key", src: " = 42\n"},
		{name: "leading zero", src: "answer = 042\n"},
		{name: "leading underscore", src: "answer = _42\n"},
		{name: "trailing underscore", src: "answer = 42_\n"},
		{name: "double underscore", src: "answer = 4__2\n"},
		{name: "sign only", src: "answer = -\n"},
		{name: "out of int64 range", src: "answer = 9223372036854775808\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc, err := Decode(tt.src)
			if err == nil {
				t.Errorf("Decode(%q) = %#v, want an error", tt.src, doc)
			}
			if doc != nil {
				t.Errorf("Decode(%q) returned a non-nil table with an error", tt.src)
			}
		})
	}
}
