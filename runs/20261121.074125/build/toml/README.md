# toml

A TOML v1.0.0 parser in Go that decodes TOML from stdin into tagged JSON and is verified by the toml-test conformance suite.

## Intent

This product is a TOML v1.0.0 decoder written in Go. It reads a TOML document from stdin and writes its tagged JSON encoding to stdout. Its correctness is judged entirely by the upstream toml-test conformance suite, run through `sh sources/full_test.sh`. Rejecting invalid input is scored as heavily as accepting valid input, so the parser must be strict and must not be merely permissive.

## What It Does

`internal/toml` treats a hash outside a string as the start of a comment, enforces the control-character rules the specification names, and requires valid UTF-8 input.

This is the terminal story. It is the last story in the build order, and every implementation story precedes it. It verifies the assembled `./cmd/toml-decoder` command against the whole supplied suite. It owns no parsing behavior.

`toml.Decode` parses TOML arrays and inline tables. Inline tables are closed to later extension, so the decoder rejects any later statement that adds to or redefines them. This story depends on the table rules of FEATURE-Tables.

`toml.Decode` recognizes the four TOML datetime forms and rejects malformed or out-of-range values. It encodes each one in the tagged JSON form defined by `sources/INSTRUCTIONS.md`.

The command reads all of stdin, decodes it with `internal/toml.Decode`, writes the tagged result as JSON to stdout, and exits 0. Any failure writes a diagnostic to stderr, writes nothing to stdout, and exits 1.

`toml.Decode` accepts every valid TOML key form and rejects malformed keys and conflicting key definitions. Key handling is built on the decoder-contract command and extends `internal/toml`.

`internal/toml` decodes booleans, integers, and floats from `sources/toml-v1.0.0.md`, and rejects malformed or out-of-range numbers.

`internal/toml` decodes all four TOML v1.0.0 string forms from `sources/toml-v1.0.0.md`. Decoded strings are tagged with type `string`.

`toml.Decode` builds the table structure of a TOML document from `[table]` headers and `[[array]]` headers. It rejects headers that redefine a table or conflict with an array of tables. It builds on the key rules of FEATURE-Keys.

## Next Steps

- Complete the first-run checks above.
