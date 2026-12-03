---
drydock_blueprint_id: 555b77f5-7d4f-4466-a844-07ef6a6a89dd
drydock_core_id: 555b77f5-7d4f-4466-a844-07ef6a6a89dd
---
# FEATURE: Datetimes

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Offset date-time, local date-time, local date, and local time forms, with millisecond precision and truncation, for the `toml.Decode` parser. |

## Purpose

`toml.Decode` recognizes the four TOML datetime forms and rejects malformed or out-of-range values. It encodes each one in the tagged JSON form defined by `sources/INSTRUCTIONS.md`.

## Behavior

### Forms

- An offset date-time is an RFC 3339 date and time with a UTC `Z` or a `+HH:MM` / `-HH:MM` offset. Example: `1979-05-27T07:32:00Z`.
- A space may replace the `T` delimiter between date and time in an offset date-time.
- A local date-time is an RFC 3339 date and time with no offset. Example: `1979-05-27T07:32:00`.
- A local date is the date part alone. Example: `1979-05-27`.
- A local time is the time part alone. Example: `07:32:00`.
- Each time form may carry fractional seconds.

### Precision

- Millisecond precision is required. Fractional seconds keep at most three digits.
- Digits beyond the third are truncated, not rounded. For example, `00:32:00.999999` keeps `.999` and never becomes `.000` or `01`.

### Encoding

- An offset date-time is encoded as RFC 3339 with its offset. Its type is `datetime`.
- A local date-time is encoded as RFC 3339 without an offset. Its type is `datetime-local`.
- A local date is encoded as its date part. Its type is `date-local`.
- A local time is encoded as its time part. Its type is `time-local`.
- Every encoded datetime value is a JSON string in the tagged form `{"type": "<TYPE>", "value": "<VALUE>"}`.

### Rejection

- Out-of-range components, such as a month or day outside the calendar range, or an hour or minute outside its range, are invalid.
- Malformed forms, such as missing components, wrong separators, or a missing offset sign, are invalid.

## Programmatic Acceptance

=== AC parser-datetimes-gate ===
Intent: The decoder accepts the valid offset, local, and time datetime forms and rejects the invalid datetime forms in the datetime conformance groups this story owns.
Suite: scoped

import subprocess

PATTERN = "valid/datetime/**,invalid/datetime/**,invalid/local-date/**,invalid/local-datetime/**,invalid/local-time/**"
result = subprocess.run(
    ["sh", "sources/stage_test.sh", PATTERN],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC parser-datetimes-gate ===

## User Acceptance

- None.

## Guardrails

- The decoder uses the Go standard library only. The `time` package is permitted. No third-party TOML or other module is imported.
- The parser is written from `sources/toml-v1.0.0.md`, not from an existing TOML library.
- Fractional seconds are truncated to millisecond precision and never rounded.
- Suite cases are never filtered, skipped, or reinterpreted. This story runs only its own patterns.
- Invalid input writes nothing to stdout.
