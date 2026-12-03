---
drydock_blueprint_id: 7b4451cd-3f1f-4812-aaf6-98cd3febafd4
drydock_core_id: 7b4451cd-3f1f-4812-aaf6-98cd3febafd4
---
# ARCHITECTURE: TOML Decoder Module

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Module layout, package boundary, and toolchain floor for the TOML v1.0.0 decoder command. |
| Depends On  | — |
| Provides    | cmd/toml-decoder, internal/toml |
| Phase       | 1 |

## Purpose

The decoder is one Go module that uses the standard library only. A command package reads TOML from stdin and writes tagged JSON to stdout. A parser package owns all TOML syntax and the tagged value model.

## Module Layout

```
go.mod                       # module github.com/owner/toml-decoder; go directive 1.22; no require directive
cmd/toml-decoder/main.go     # package main: reads stdin, calls toml.Decode, encodes stdout
internal/toml/               # package toml: Decode, the tagged value model, and its JSON encoding
```

## Module Ownership

| Boundary | Owner | Low-level APIs it may use |
|---|---|---|
| stdin, stdout, stderr, exit status | cmd/toml-decoder | io, os, encoding/json |
| TOML syntax, key/table semantics, value typing | internal/toml | strings, strconv, unicode, unicode/utf8, time, math, errors |
| Tagged JSON encoding of values and tables | internal/toml (types implementing json.Marshaler) | encoding/json |

`internal/toml` is not importable outside this module. `cmd/toml-decoder` never parses TOML itself.

## Toolchain Floor

- The `go` directive in `go.mod` is `1.22` or newer.
- `go.mod` contains no `require` directive.
- Only standard-library packages are imported anywhere in the module.

## Decisions Recorded

- Invalid input, read failure, and encode failure write a diagnostic to stderr, write nothing to stdout, and exit 1. Success exits 0 (Q-004).
- The `architecture` story carries `covers: architecture` and has no `accepts:` (Q-001, Q-003).
- The product has no persistent state and no DATABASE.md (Q-005).

## Programmatic Acceptance

=== AC architecture-go-mod ===
Intent: The root module file declares no third-party requirement and names a Go toolchain of 1.22 or newer.

import re

with open("go.mod", encoding="utf-8") as stream:
    gomod = stream.read()

assert re.search(r"^\s*require[\s(]", gomod, re.MULTILINE) is None, gomod
match = re.search(r"^go (\d+)\.(\d+)", gomod, re.MULTILINE)
assert match is not None, gomod
assert (int(match.group(1)), int(match.group(2))) >= (1, 22), gomod
=== END AC architecture-go-mod ===

=== AC architecture-packages-build ===
Intent: The command package and the parser package both compile from this module.

import os
import subprocess

for package in ["./cmd/toml-decoder", "./internal/toml"]:
    build = subprocess.run(
        ["go", "build", "-o", os.devnull, package],
        capture_output=True, text=True,
    )
    print(package, build.stdout, build.stderr)
    assert build.returncode == 0, (package, build.returncode)
=== END AC architecture-packages-build ===

=== AC architecture-stage-gate ===
Intent: The governed architecture gate passes for this module.

import subprocess

result = subprocess.run(
    ["sh", "sources/stage_contract.sh", "architecture"],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC architecture-stage-gate ===

## User Acceptance

- None.

## Guardrails

- Do not import any third-party module, including `github.com/BurntSushi/toml`, `github.com/pelletier/go-toml`, and `github.com/naoina/toml`.
- Do not add a `require` directive to `go.mod`.
- Do not modify `sources/full_test.sh`, `sources/run_conformance.sh`, or `sources/setup_harness.sh`.
- Do not change the stdin, stdout, and exit-status contract through the module layout.
