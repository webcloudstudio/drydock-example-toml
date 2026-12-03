---
drydock_blueprint_id: fb0fc4ce-a94e-4869-b78e-6d0c47011e1c
drydock_core_id: fb0fc4ce-a94e-4869-b78e-6d0c47011e1c
---
# FEATURE: TOML String Forms

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Basic, multi-line basic, literal, and multi-line literal strings with escape and control-character rules. |
| Depends On  | FEATURE-Decoder.md |
| Provides    | — |
| Phase       | 3 |

## Purpose

`internal/toml` decodes all four TOML v1.0.0 string forms from `sources/toml-v1.0.0.md`. Decoded strings are tagged with type `string`.

## Behavior

- Basic strings (`"..."`) reject an unescaped quotation mark, an unescaped backslash, and the disallowed control characters. The compact escapes `\b \t \n \f \r \" \\`, plus `\uXXXX` and `\UXXXXXXXX` whose values are Unicode scalar values, are accepted. Every other escape sequence is a parse error, including surrogate code points.
- Multi-line basic strings (`"""..."""`) trim one newline immediately after the opening delimiter. A line-ending backslash trims the backslash, the whitespace before it, and all following whitespace and newlines up to the next non-whitespace character or the closing delimiter. Control characters other than tab, LF, and CR are rejected.
- Literal strings (`'...'`) perform no escaping and must stay on one line.
- Multi-line literal strings (`'''...'''`) trim one newline immediately after the opening delimiter and perform no escaping. Sequences of three or more single quotes inside them are a parse error.

## Interface

- Consumes `toml.Decode`; produces tagged values of type `string`.

## Programmatic Acceptance

=== AC strings-basic-escapes ===
Intent: A basic string decodes its compact and Unicode escape sequences to the characters they name.

from drydock_go import cli_runner
import json

expected = "a\tb\"c\\d\u00e9"
source = 'text = "a\\tb\\"c\\\\d\\u00e9"\n'
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
assert json.loads(out)["text"] == {"type": "string", "value": expected}, (source, out)
=== END AC strings-basic-escapes ===

=== AC strings-invalid-escape ===
Intent: Unlisted escape sequences, non-scalar Unicode escapes, and newlines inside a literal string are each rejected with failure status and empty stdout.

from drydock_go import cli_runner

invalid_sources = [
    'text = "bad\\q"\n',
    'text = "surrogate\\uD800"\n',
    "text = 'one\ntwo'\n",
]
for source in invalid_sources:
    code, out, err = cli_runner(input=source)
    assert code == 1, (source, code, out, err)
    assert out == "", (source, out, err)
=== END AC strings-invalid-escape ===

=== AC strings-multiline-basic ===
Intent: Multi-line basic strings trim the newline after the opening delimiter and apply line-ending backslashes.

from drydock_go import cli_runner
import json

cases = [
    ('text = """\nfirst \\\n\n   second"""\n', "first second"),
    ('text = """\nline1\nline2"""\n', "line1\nline2"),
]
for source, expected in cases:
    code, out, err = cli_runner(input=source)
    assert code == 0, (source, code, out, err)
    assert json.loads(out)["text"] == {"type": "string", "value": expected}, (source, out)
=== END AC strings-multiline-basic ===

=== AC strings-literal-no-escape ===
Intent: Literal and multi-line literal strings keep backslashes exactly as written.

from drydock_go import cli_runner
import json

literal_value = "C:\\Users\\nodejs"
sources = [
    "text = '" + literal_value + "'\n",
    "text = '''\n" + literal_value + "'''\n",
]
for source in sources:
    code, out, err = cli_runner(input=source)
    assert code == 0, (source, code, out, err)
    assert json.loads(out)["text"] == {"type": "string", "value": literal_value}, (source, out)
=== END AC strings-literal-no-escape ===

=== AC strings-stage-gate ===
Intent: The string forms pass their governed slice of the authoritative conformance suite.
Suite: scoped

import subprocess

result = subprocess.run(
    ["sh", "sources/stage_test.sh", "valid/string/**,invalid/string/**"],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC strings-stage-gate ===

## User Acceptance

- None.

## Guardrails

- Reject invalid TOML strings as strictly as valid ones are accepted.
- Never accept an escape sequence the specification does not list.
- Never filter, skip, or reinterpret suite cases to pass the string gate.
