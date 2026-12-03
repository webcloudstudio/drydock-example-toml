---
drydock_blueprint_id: f1ed0046-21c8-4b0f-954d-6f2a7a75d2b4
drydock_core_id: f1ed0046-21c8-4b0f-954d-6f2a7a75d2b4
---
# FEATURE: Containers

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Arrays of any value type, and single-line inline tables with closure rules, for the `toml.Decode` parser. |

## Purpose

`toml.Decode` parses TOML arrays and inline tables. Inline tables are closed to later extension, so the decoder rejects any later statement that adds to or redefines them. This story depends on the table rules of FEATURE-Tables.

## Behavior

### Arrays

- An array holds values of any TOML type. Mixed types and nested arrays are valid.
- Whitespace inside the brackets is ignored.
- An array may span lines. Newlines and comments may appear before values, before commas, and before the closing bracket.
- One trailing comma is permitted after the last value.
- An empty array is valid.

### Inline tables

- An inline table is written on a single line between `{` and `}`.
- It holds zero or more comma-separated key/value pairs. Each pair uses the key rules of FEATURE-Keys, and dotted keys are valid inside it.
- A trailing comma after the last pair is invalid.
- A newline between the braces is invalid unless it appears within a value.
- A value of any type may appear inside an inline table, including another inline table.

### Closure

- Inline tables are fully self-contained. A later statement may not add keys or sub-tables to an inline table. `type = { name = "Nail" }` followed by `type.edible = false` is invalid.
- An inline table may not be used to add keys to a table that is already defined. `type.name = "Nail"` followed by `type = { edible = false }` is invalid.
- A `[table]` header may not redefine a table that an inline table assigned. `[product]` with `type = { name = "Nail" }`, followed by `[product.type]`, is invalid.

## Programmatic Acceptance

=== AC parser-arrays-inline-gate ===
Intent: The decoder accepts the valid array, inline-table, and comment-placement forms and rejects the invalid array and inline-table forms in the container conformance groups this story owns.
Suite: scoped

import subprocess

PATTERN = "valid/array/**,valid/inline-table/**,valid/comment/everywhere,valid/comment/tricky,valid/key/start,invalid/array/**,invalid/inline-table/**"
result = subprocess.run(
    ["sh", "sources/stage_test.sh", PATTERN],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC parser-arrays-inline-gate ===

## User Acceptance

- None.

## Guardrails

- The decoder uses the Go standard library only. No third-party TOML or other module is imported.
- The parser is written from `sources/toml-v1.0.0.md`, not from an existing TOML library.
- Suite cases are never filtered, skipped, or reinterpreted. This story runs only its own patterns.
- Invalid input writes nothing to stdout.
