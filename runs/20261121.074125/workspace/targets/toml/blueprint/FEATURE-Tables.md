---
drydock_blueprint_id: 3ac55507-b2dd-4b8e-a0a2-1af306d40582
drydock_core_id: 3ac55507-b2dd-4b8e-a0a2-1af306d40582
---
# FEATURE: Tables

| Field       | Value |
|-------------|-------|
| Version     | 20261121 V1 |
| Description | Standard `[table]` headers, implicit super-table creation, redefinition rules, and arrays of tables for the `toml.Decode` parser. |

## Purpose

`toml.Decode` builds the table structure of a TOML document from `[table]` headers and `[[array]]` headers. It rejects headers that redefine a table or conflict with an array of tables. It builds on the key rules of FEATURE-Keys.

## Behavior

### Standard tables

- A `[table]` header uses the key rules of FEATURE-Keys. Dotted and quoted header names are valid, and whitespace around each part is ignored, so `[ g .  h  . i ]` names `g.h.i`.
- A table defined by a header may be defined only once. A repeated header is invalid.
- Super-tables are created implicitly. `[x.y.z.w]` alone creates `x`, `x.y`, and `x.y.z`.
- A later header may define a super-table of an earlier table. `[x]` after `[x.y.z.w]` is valid.
- Dotted keys may not redefine a table that a `[table]` header defined.
- A `[table]` header may define a sub-table of a table that dotted keys created.
- Empty tables are valid.
- Key/value pairs within a table are not ordered. The decoded structure does not depend on their order.

### Arrays of tables

- A `[[name]]` header appends a new table element to the array `name`. The first occurrence creates the array.
- A reference to an array of tables, including a later `[name.sub]` header or dotted key, points to the most recently defined element.
- A parent that is an array element must already exist before a child table or array of tables can be defined under it.

### Rejected combinations

- Defining a normal table with the name of an existing array of tables is invalid.
- Defining an array of tables with the name of an existing normal table is invalid.
- Appending an array of tables to a statically defined array, including an empty one, is invalid.
- A table header that conflicts with an earlier array of tables is invalid. A `[[fruits.physical]]` after a `[fruits.physical]` table is also invalid.

## Programmatic Acceptance

=== AC parser-tables-gate ===
Intent: The decoder accepts the valid table forms and rejects the invalid table and array-of-tables redefinitions in the table conformance groups this story owns.
Suite: scoped

import subprocess

PATTERN = "valid/table/**,valid/key/dotted-03,valid/key/space,valid/key/escapes,valid/key/dotted-empty,valid/key/dotted-04,valid/key/alphanum,valid/key/case-sensitive,valid/key/like-date,valid/key/quoted-dots,invalid/table/**"
result = subprocess.run(
    ["sh", "sources/stage_test.sh", PATTERN],
    capture_output=True, text=True,
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0, result.returncode
=== END AC parser-tables-gate ===

## User Acceptance

- None.

## Guardrails

- The decoder uses the Go standard library only. No third-party TOML or other module is imported.
- The parser is written from `sources/toml-v1.0.0.md`, not from an existing TOML library.
- Suite cases are never filtered, skipped, or reinterpreted. This story runs only its own patterns.
- Invalid input writes nothing to stdout.
