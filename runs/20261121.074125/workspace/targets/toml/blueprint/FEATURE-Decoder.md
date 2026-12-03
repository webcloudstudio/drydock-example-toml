---
drydock_blueprint_id: 3990a017-7551-43e5-8a80-46cda82ea0c1
drydock_core_id: 3990a017-7551-43e5-8a80-46cda82ea0c1
---
# FEATURE: Decoder Contract

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Stdin, tagged JSON, stderr, and exit-status contract of the decoder command. |
| Depends On  | ARCHITECTURE.md |
| Provides    | toml.Decode, tagged JSON encoder |
| Phase       | 2 |

## Purpose

The command reads all of stdin, decodes it with `internal/toml.Decode`, writes the tagged result as JSON to stdout, and exits 0. Any failure writes a diagnostic to stderr, writes nothing to stdout, and exits 1.

## Behavior

- The command takes no arguments, reads no configuration, and has no side effects beyond stdout and stderr.
- A successful run writes one JSON document followed by a newline to stdout and exits 0.
- A read, decode, or encode failure writes a non-empty diagnostic to stderr, writes nothing to stdout, and exits 1.
- At this stage `toml.Decode` decodes only two inputs: an empty document, which yields `{}`, and a bare-key decimal integer assignment such as `answer = 42`. Any other input that is invalid TOML, such as `answer = [`, returns an error. Later parser stories extend the decoder.
- The tagged encoding follows the interface contract: tables become objects, arrays become arrays, and every value becomes `{"type": ..., "value": ...}` with `value` always a JSON string. Integers use base-10 text.
- The tagged encoder lives in `internal/toml` as types implementing `json.Marshaler`. Its own Go test, `TestTaggedEncoder`, covers tables, arrays, booleans, strings, floats, and datetimes directly.

## Interface

- Input: TOML bytes on stdin.
- Output: tagged JSON on stdout, exit 0; or a diagnostic on stderr, empty stdout, exit 1.
- Go surface: `toml.Decode(string) (<tagged value>, error)`.

## Programmatic Acceptance

=== AC decoder-empty-document ===
Intent: An empty TOML document decodes to an empty JSON object with success.

from drydock_go import cli_runner
import json

code, out, err = cli_runner(input="")
assert code == 0, (code, out, err)
assert json.loads(out) == {}
=== END AC decoder-empty-document ===

=== AC decoder-bare-integer ===
Intent: A single bare-key decimal integer assignment decodes to a tagged integer whose value is the same text.

from drydock_go import cli_runner
import json

key = "answer"
value = "42"
source = f"{key} = {value}\n"
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
assert json.loads(out) == {key: {"type": "integer", "value": value}}
=== END AC decoder-bare-integer ===

=== AC decoder-invalid-input ===
Intent: Malformed TOML produces a diagnostic on stderr, nothing on stdout, and failure status.

from drydock_go import cli_runner

code, out, err = cli_runner(input="answer = [\n")
assert code == 1, (code, out, err)
assert out == "", (code, out, err)
assert err.strip() != "", (code, out, err)
=== END AC decoder-invalid-input ===

=== AC decoder-encoder-test ===
Intent: The tagged encoder renders tables, arrays, booleans, strings, floats, and datetimes as specified.

from drydock_go import run_test

result = run_test("./internal/toml", "TestTaggedEncoder")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC decoder-encoder-test ===

=== AC decoder-stage-gate ===
Intent: The governed decoder gate passes for the command contract.
Requires: executable=python; scope=test

import subprocess

result = subprocess.run(
    ["sh", "sources/stage_contract.sh", "decoder"],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC decoder-stage-gate ===

## User Acceptance

- None.

## Guardrails

- Never write non-JSON to stdout for invalid input.
- Never accept arguments or read configuration files.
- Do not assert rejection of valid TOML at this stage; later parser stories must accept it.
- Do not change the exit status for failure from 1 without recording a new decision.
