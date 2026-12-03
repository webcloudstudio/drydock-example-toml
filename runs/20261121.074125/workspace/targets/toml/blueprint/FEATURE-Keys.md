---
drydock_blueprint_id: 3bbdd23a-d72f-458d-a14d-ef0c8565a474
drydock_core_id: 3bbdd23a-d72f-458d-a14d-ef0c8565a474
---
# FEATURE: Keys

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Bare, quoted, and dotted key forms, and the key-definition rules that govern redefinition, for the `toml.Decode` parser. |

## Purpose

`toml.Decode` accepts every valid TOML key form and rejects malformed keys and conflicting key definitions. Key handling is built on the decoder-contract command and extends `internal/toml`.

## Behavior

### Key forms

- A bare key contains only ASCII letters, ASCII digits, underscores, and dashes. A bare key made only of digits, such as `1234`, is a string key.
- A bare key must be non-empty. An empty bare key is invalid.
- A quoted key follows the basic string rules of FEATURE-Strings (double-quoted, with escapes) or the literal string rules (single-quoted, with no escapes). An empty quoted key is valid and names the empty key.
- A dotted key joins bare and quoted keys with `.`. Whitespace around each dot-separated part is ignored. Indentation is whitespace.
- Keys are case-sensitive. A bare key and a quoted key with identical content name the same key.

### Key definition

- A key defined directly by a key/value pair may not be defined again in the same table.
- A dotted key creates each intermediate table that does not already exist. It may extend a table that an earlier dotted key created implicitly.
- A dotted key may not turn an integer or other non-table value into a table. `fruit.apple = 1` followed by `fruit.apple.smooth = true` is invalid.
- A key/value pair must be followed by a newline or end of file.
- A dotted key whose parts are digit-only bare keys, such as `3.14159 = "pi"`, is a two-part dotted key with string parts `3` and `14159`. It is not a float.
- Redefinition of tables that are defined by `[table]` headers is governed by FEATURE-Tables.

## Programmatic Acceptance

=== AC parser-keys-gate ===
Intent: The decoder accepts the valid key forms and rejects the invalid key forms in the key conformance groups this story owns.
Suite: scoped

import subprocess

PATTERN = "valid/key/dotted-01,valid/key/dotted-02,valid/key/empty-01,valid/key/empty-02,valid/key/empty-03,valid/key/equals-nospace,valid/key/numeric-01,valid/key/numeric-02,valid/key/numeric-03,valid/key/numeric-04,valid/key/numeric-05,valid/key/numeric-06,valid/key/numeric-07,valid/key/numeric-08,valid/key/quoted-unicode,valid/key/special-chars,valid/key/special-word,valid/key/zero,invalid/key/**"
result = subprocess.run(
    ["sh", "sources/stage_test.sh", PATTERN],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC parser-keys-gate ===

## User Acceptance

- None.

## Guardrails

- The decoder uses the Go standard library only. No third-party TOML or other module is imported.
- The parser is written from `sources/toml-v1.0.0.md`, not from an existing TOML library.
- Suite cases are never filtered, skipped, or reinterpreted. This story runs only its own pattern.
- Invalid input writes nothing to stdout.
