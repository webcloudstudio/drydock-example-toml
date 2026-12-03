---
drydock_blueprint_id: 32434f99-8e19-4f5a-ac2e-188b143e46a2
drydock_core_id: 32434f99-8e19-4f5a-ac2e-188b143e46a2
---
# FEATURE: TOML Comments, Control Characters, and Encoding

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Comment syntax, disallowed control characters, and UTF-8 validation of the input document. |
| Depends On  | FEATURE-Decoder.md |
| Provides    | — |
| Phase       | 3 |

## Purpose

`internal/toml` treats a hash outside a string as the start of a comment, enforces the control-character rules the specification names, and requires valid UTF-8 input.

## Behavior

- A hash outside a string starts a comment that runs to the end of the line or end of file. A comment may end the document with or without a trailing newline.
- A tab is allowed inside a comment. Other control characters (U+0000 to U+0008, U+000A to U+001F, U+007F) are parse errors in a comment, a literal string, or a basic string.
- Input that is not valid UTF-8 is a parse error, including invalid bytes inside a comment.
- A comment directly after a literal value with no whitespace is valid.

## Interface

- Consumes `toml.Decode`; produces no new tagged types.

## Programmatic Acceptance

=== AC boundaries-comment-valid ===
Intent: Comments at end of file, with or without a trailing newline, and comments containing a tab or non-ASCII text leave the document value unchanged.
Encoding: utf-8

from drydock_go import cli_runner
import json

expected_value = "1"
sources = [
    "a = 1 # note",
    "a = 1 # note\n",
    "a = 1 # tab\tinside\n",
    "a = 1 # caf\u00e9 \u4e2d\n",
]
for source in sources:
    code, out, err = cli_runner(input=source)
    assert code == 0, (source, code, out, err)
    assert json.loads(out) == {"a": {"type": "integer", "value": expected_value}}, (source, out)
=== END AC boundaries-comment-valid ===

=== AC boundaries-comment-after-literal ===
Intent: A comment written directly after a basic string with no whitespace is accepted.

from drydock_go import cli_runner
import json

expected_value = "x"
source = 'a = "x"# note\n'
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
assert json.loads(out) == {"a": {"type": "string", "value": expected_value}}, out
=== END AC boundaries-comment-after-literal ===

=== AC boundaries-control-rejected ===
Intent: Disallowed control characters in a comment, a literal string, and a basic string are each rejected with failure status and empty stdout.

from drydock_go import cli_runner

sources = [
    "a = 1 # bell\x07\n",
    "a = 1 # del\x7f\n",
    "a = 'x\x01'\n",
    'a = "x\x01"\n',
]
for source in sources:
    code, out, err = cli_runner(input=source)
    assert code == 1, (source, code, out, err)
    assert out == "", (source, out, err)
=== END AC boundaries-control-rejected ===

=== AC boundaries-invalid-utf8 ===
Intent: Input bytes that are not valid UTF-8 are rejected, whether they appear in a value or in a comment.

import subprocess

build = subprocess.run(
    ["go", "build", "-o", "toml-decoder", "./cmd/toml-decoder"],
    capture_output=True, text=True,
)
print(build.stdout)
print(build.stderr)
assert build.returncode == 0, build.returncode

payloads = [
    b'a = "\xff"\n',
    b"a = 1 # \xff\n",
]
for payload in payloads:
    result = subprocess.run(["./toml-decoder"], input=payload, capture_output=True)
    print(result.stderr)
    assert result.returncode == 1, (payload, result.returncode)
    assert result.stdout == b"", (payload, result.stdout)
=== END AC boundaries-invalid-utf8 ===

=== AC boundaries-stage-gate ===
Intent: The comment, control-character, and encoding cases pass their governed slice of the authoritative conformance suite.
Suite: scoped

import subprocess

pattern = (
    "valid/comment/after-literal-no-ws,valid/comment/at-eof,valid/comment/at-eof2,"
    "valid/comment/noeol,valid/comment/nonascii,invalid/control/**,invalid/encoding/**"
)
result = subprocess.run(
    ["sh", "sources/stage_test.sh", pattern],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC boundaries-stage-gate ===

## User Acceptance

- None.

## Guardrails

- Reject control characters the specification names in every context it names them.
- Never accept invalid UTF-8 input.
- Never filter, skip, or reinterpret suite cases to pass the boundary gate.
