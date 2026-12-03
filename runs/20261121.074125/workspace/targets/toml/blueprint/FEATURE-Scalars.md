---
drydock_blueprint_id: a30f7c67-5829-4a17-b711-79dda7add8d5
drydock_core_id: a30f7c67-5829-4a17-b711-79dda7add8d5
---
# FEATURE: TOML Booleans, Integers, and Floats

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Booleans, decimal, hexadecimal, octal, and binary integers, and IEEE 754 floats with special values. |
| Depends On  | FEATURE-Decoder.md |
| Provides    | — |
| Phase       | 3 |

## Purpose

`internal/toml` decodes booleans, integers, and floats from `sources/toml-v1.0.0.md`, and rejects malformed or out-of-range numbers.

## Behavior

- Booleans are the lowercase tokens `true` and `false`, tagged `bool`.
- Integers accept an optional sign on decimal values, underscores between digits, and the `0x`, `0o`, and `0b` prefixes. Leading zeros on decimal values, a leading plus on prefixed values, and underscores adjacent to a prefix or to a non-digit are parse errors.
- Integers must fit the signed 64-bit range. An out-of-range integer is a parse error, never a lossy value.
- The integer `value` is the base-10 text of the number, for example `0xdead_beef` encodes as `3735928559`.
- Floats are IEEE 754 binary64 with an integer part and a fractional and/or exponent part. Digits are required on both sides of a decimal point. Bare `.7`, `7.`, and `3.e+20` are parse errors.
- The special values `inf`, `+inf`, `-inf`, `nan`, `+nan`, and `-nan` are accepted in lowercase only. Float `value` text is the shortest decimal that round-trips to the same binary64 value; the special values are spelled `inf`, `-inf`, and `nan`.

## Interface

- Consumes `toml.Decode`; produces tagged values of types `bool`, `integer`, and `float`.

## Programmatic Acceptance

=== AC scalars-bool ===
Intent: The boolean tokens decode to tagged booleans that keep their written text.

from drydock_go import cli_runner
import json

literals = {"flag": "true", "other": "false"}
source = "".join(f"{key} = {text}\n" for key, text in literals.items())
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
decoded = json.loads(out)
for key, text in literals.items():
    assert decoded[key] == {"type": "bool", "value": text}, (key, decoded[key])
=== END AC scalars-bool ===

=== AC scalars-integer-bases ===
Intent: Decimal, hexadecimal, octal, and binary integers decode to the base-10 value of the number they spell.

from drydock_go import cli_runner
import json

literals = {"dec": "42", "neg": "-17", "hex": "0xdead_beef", "oct": "0o755", "bin": "0b11010110"}
source = "".join(f"{key} = {text}\n" for key, text in literals.items())
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
decoded = json.loads(out)
for key, text in literals.items():
    expected = str(int(text.replace("_", ""), 0))
    assert decoded[key] == {"type": "integer", "value": expected}, (key, decoded[key])
=== END AC scalars-integer-bases ===

=== AC scalars-integer-range ===
Intent: The largest and smallest signed 64-bit integers decode exactly.

from drydock_go import cli_runner
import json

upper = str(2**63 - 1)
lower = str(-(2**63))
source = f"max = {upper}\nmin = {lower}\n"
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
decoded = json.loads(out)
assert decoded["max"] == {"type": "integer", "value": upper}, decoded
assert decoded["min"] == {"type": "integer", "value": lower}, decoded
=== END AC scalars-integer-range ===

=== AC scalars-float-values ===
Intent: Decimal, exponent, underscore-grouped, and special floats decode to the binary64 value their text names.

from drydock_go import cli_runner
import json
import math

literals = {
    "f1": "+1.0",
    "f2": "-0.01",
    "f3": "5e+22",
    "f4": "6.626e-34",
    "f5": "224_617.445_991_228",
    "f6": "-inf",
    "f7": "nan",
}
source = "".join(f"{key} = {text}\n" for key, text in literals.items())
code, out, err = cli_runner(input=source)
assert code == 0, (code, out, err)
decoded = json.loads(out)
for key, text in literals.items():
    assert decoded[key]["type"] == "float", (key, decoded[key])
    observed = float(decoded[key]["value"])
    expected = float(text.replace("_", ""))
    if math.isnan(expected):
        assert math.isnan(observed), (key, decoded[key])
    else:
        assert observed == expected, (key, decoded[key])
=== END AC scalars-float-values ===

=== AC scalars-invalid-literals ===
Intent: Malformed booleans, integers, floats, and out-of-range integers are each rejected with failure status and empty stdout.

from drydock_go import cli_runner

over = str(2**63)
under = str(-(2**63) - 1)
invalid_texts = [".7", "7.", "3.e+20", "1__0", "1_", "+0xff", "01", "True", over, under]
for text in invalid_texts:
    source = f"a = {text}\n"
    code, out, err = cli_runner(input=source)
    assert code == 1, (source, code, out, err)
    assert out == "", (source, out, err)
=== END AC scalars-invalid-literals ===

=== AC scalars-stage-gate ===
Intent: The boolean, integer, and float forms pass their governed slice of the authoritative conformance suite.
Suite: scoped

import subprocess

pattern = "valid/bool/**,valid/integer/**,valid/float/**,invalid/bool/**,invalid/integer/**,invalid/float/**"
result = subprocess.run(
    ["sh", "sources/stage_test.sh", pattern],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC scalars-stage-gate ===

## User Acceptance

- None.

## Guardrails

- Never produce a lossy integer; out-of-range values are parse errors.
- Never accept a bare float without digits on both sides of the decimal point.
- Never filter, skip, or reinterpret suite cases to pass the scalar gate.
