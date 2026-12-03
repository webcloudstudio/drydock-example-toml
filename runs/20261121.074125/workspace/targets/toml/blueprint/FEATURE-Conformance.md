---
drydock_blueprint_id: d0c248c3-94f9-427f-836a-707c42fe25b2
drydock_core_id: d0c248c3-94f9-427f-836a-707c42fe25b2
---
# FEATURE: Conformance

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | The complete unfiltered toml-test conformance suite, run as the terminal verification of the assembled decoder command. |

## Purpose

This is the terminal story. It is the last story in the build order, and every implementation story precedes it. It verifies the assembled `./cmd/toml-decoder` command against the whole supplied suite. It owns no parsing behavior.

## Behavior

- The scoring entry point `sources/full_test.sh` builds `./cmd/toml-decoder` and then runs the complete suite unfiltered.
- The suite's exit status is the verdict. The story passes when that status is zero.
- Case totals belong to the installed suite. This story asserts neither a case count nor the text of any summary line.
- No case is filtered, skipped, or reinterpreted.

## Programmatic Acceptance

=== AC conformance-full-suite ===
Intent: The assembled decoder command passes the complete unfiltered conformance suite.
Suite: full

import subprocess

result = subprocess.run(
    ["sh", "sources/full_test.sh"],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC conformance-full-suite ===

## User Acceptance

- None.

## Guardrails

- Never modify `sources/full_test.sh`, `sources/run_conformance.sh`, or `sources/setup_harness.sh`. They are hash-verified and read-only.
- Never filter, skip, or reinterpret suite cases.
- Never assert a suite case count or the text of the summary line.
- The decoder uses the Go standard library only.
