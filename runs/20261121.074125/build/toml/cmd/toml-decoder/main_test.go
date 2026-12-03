package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

// failingReader reports a read error on every call, to exercise the stdin
// read-failure path.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("simulated read failure")
}

// failingWriter reports a write error on every call, to exercise the stdout
// write-failure path.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

// parseStdout reads back the JSON document written to stdout.
func parseStdout(t *testing.T, stdout []byte) any {
	t.Helper()
	var parsed any
	if err := json.Unmarshal(stdout, &parsed); err != nil {
		t.Fatalf("stdout %q is not a JSON document: %v", stdout, err)
	}
	return parsed
}

func TestRunSuccessWritesTaggedJSON(t *testing.T) {
	tests := []struct {
		name  string
		stdin string
		want  any
	}{
		{
			name:  "empty document",
			stdin: "",
			want:  map[string]any{},
		},
		{
			name:  "bare integer assignment",
			stdin: "answer = 42\n",
			want: map[string]any{
				"answer": map[string]any{"type": "integer", "value": "42"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(nil, strings.NewReader(tt.stdin), &stdout, &stderr)
			if code != 0 {
				t.Fatalf("run() = %d, want 0; stderr = %q", code, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Errorf("stderr = %q, want empty on success", stderr.String())
			}
			if !bytes.HasSuffix(stdout.Bytes(), []byte("\n")) {
				t.Errorf("stdout = %q, want a trailing newline", stdout.String())
			}
			if got := parseStdout(t, stdout.Bytes()); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("stdout decodes to %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestRunInvalidInputWritesNothingToStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, strings.NewReader("answer = [\n"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() = %d, want 1", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty on failure", stdout.String())
	}
	if stderr.Len() == 0 {
		t.Errorf("stderr is empty, want a diagnostic on failure")
	}
}

func TestRunRejectsArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"extra"}, strings.NewReader("answer = 42\n"), &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() = %d, want 1 when arguments are given", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty on failure", stdout.String())
	}
	if stderr.Len() == 0 {
		t.Errorf("stderr is empty, want a diagnostic on failure")
	}
}

func TestRunStdinReadFailureWritesNothingToStdout(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(nil, failingReader{}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() = %d, want 1 on read failure", code)
	}
	if stdout.Len() != 0 {
		t.Errorf("stdout = %q, want empty on failure", stdout.String())
	}
	if stderr.Len() == 0 {
		t.Errorf("stderr is empty, want a diagnostic on failure")
	}
}

func TestRunStdoutWriteFailureExitsNonZero(t *testing.T) {
	var stderr bytes.Buffer
	code := run(nil, strings.NewReader("answer = 42\n"), failingWriter{}, &stderr)
	if code != 1 {
		t.Fatalf("run() = %d, want 1 on write failure", code)
	}
	if stderr.Len() == 0 {
		t.Errorf("stderr is empty, want a diagnostic on write failure")
	}
}
