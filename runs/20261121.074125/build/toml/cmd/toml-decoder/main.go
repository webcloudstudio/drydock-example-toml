// Command toml-decoder reads a TOML document from stdin and writes its
// tagged JSON encoding to stdout.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/owner/toml-decoder/internal/toml"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run decodes the document on stdin and writes its tagged JSON encoding to
// stdout followed by a newline, returning 0. The command takes no arguments.
// On any failure (arguments given, read, decode, encode, or write) it writes
// a diagnostic to stderr, writes nothing to stdout, and returns 1.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintln(stderr, "toml-decoder: takes no arguments")
		return 1
	}

	src, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "toml-decoder: read stdin: %v\n", err)
		return 1
	}

	doc, err := toml.Decode(string(src))
	if err != nil {
		fmt.Fprintf(stderr, "toml-decoder: %v\n", err)
		return 1
	}

	out, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintf(stderr, "toml-decoder: encode: %v\n", err)
		return 1
	}
	out = append(out, '\n')

	if _, err := stdout.Write(out); err != nil {
		fmt.Fprintf(stderr, "toml-decoder: write stdout: %v\n", err)
		return 1
	}
	return 0
}
