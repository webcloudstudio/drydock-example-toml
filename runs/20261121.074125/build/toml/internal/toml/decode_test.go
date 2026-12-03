package toml

import (
	"reflect"
	"testing"
)

// checkDecodes decodes src, reads the tagged result back as generic JSON, and
// compares it with the expected JSON document.
func checkDecodes(t *testing.T, src, want string) {
	t.Helper()
	doc, err := Decode(src)
	if err != nil {
		t.Fatalf("Decode(%q) error = %v, want success", src, err)
	}
	got := readBack(t, doc)
	if expected := parseExpected(t, want); !reflect.DeepEqual(got, expected) {
		t.Errorf("Decode(%q) = %#v, want %#v", src, got, expected)
	}
}

// checkRejects asserts that src is an error: Decode returns a non-nil error
// and no table.
func checkRejects(t *testing.T, src string) {
	t.Helper()
	doc, err := Decode(src)
	if err == nil {
		t.Errorf("Decode(%q) = %#v, want an error", src, doc)
	}
	if doc != nil {
		t.Errorf("Decode(%q) returned a non-nil table with an error", src)
	}
}

type decodeCase struct {
	name string
	src  string
	want string
}

func runDecodeCases(t *testing.T, cases []decodeCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			checkDecodes(t, tt.src, tt.want)
		})
	}
}

type rejectCase struct {
	name string
	src  string
}

func runRejectCases(t *testing.T, cases []rejectCase) {
	t.Helper()
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			checkRejects(t, tt.src)
		})
	}
}
