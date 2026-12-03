# Blueprint Analysis: TOML

## Commander Expectations

- assert the product runs as a stdin-to-tagged-JSON filter that exits zero on valid TOML
- assert the product rejects invalid TOML with a diagnostic on stderr and a non-zero exit
- assert the product passes the complete unfiltered toml-test conformance suite through `sh sources/full_test.sh`
- assert the product uses no third-party TOML or other module

## Crew

| Crew | Charge |
|---|---|
| Commander | Defines intent and decides what done means. |
| Team Lead | Confirms epic completeness and stakeholder expectations. |
| Planning Crew | Authors atomic specifications and the ordered Manifest. |
| Shipyard Crew | Builds the tickets without synchronous Commander access. |

## Story List

### Feature: Foundation

| ID | Story | High-level AC |
|---|---|---|
| architecture | Compilable standard-library-only Go module and decoder command boundary | `go.mod` declares no require directive; `./cmd/toml-decoder` builds |
| decoder-contract | Stdin, tagged JSON, diagnostic-stream, and exit-status contract | Empty input yields `{}`; `answer = 42` yields a tagged integer; invalid input writes stderr and exits non-zero with no stdout |

### Feature: Strings and Lexical Scalars

| ID | Story | High-level AC |
|---|---|---|
| parser-strings | TOML string forms: basic, multi-line basic, literal, multi-line literal | Every supplied string case in the valid and invalid string groups passes |
| parser-lexical-scalars | Booleans, integers, and floats | Every supplied scalar case passes |
| parser-lexical-boundaries | Comments, control characters, and encoding | Every supplied comment, control, and encoding case passes |

### Feature: Keys and Tables

| ID | Story | High-level AC |
|---|---|---|
| parser-keys | Key forms and key-definition semantics | Every supplied key case passes |
| parser-tables | Standard tables, redefinition, arrays of tables, and ordering | Every supplied table case passes |

### Feature: Containers

| ID | Story | High-level AC |
|---|---|---|
| parser-arrays-inline | Arrays, inline tables, and inline-table closure | Every supplied array and inline-table case passes |

### Feature: Datetimes

| ID | Story | High-level AC |
|---|---|---|
| parser-datetimes | Offset and local date/time forms | Every supplied datetime, local-date, local-datetime, and local-time case passes |

### Feature: Conformance

| ID | Story | High-level AC |
|---|---|---|
| conformance | Complete unfiltered suite after every implementation stage | `sh sources/full_test.sh` exits zero |

## Story Guidance

Named stories planning must produce. Authoritative record: `STORY_GUIDANCE.json`.

| Story ID | Provenance | Gate | Note |
|---|---|---|---|
| architecture | commander | `sh sources/stage_contract.sh architecture` | — |
| decoder-contract | commander | `sh sources/stage_contract.sh decoder` | — |
| parser-lexical-scalars | commander | `sh sources/stage_test.sh valid/bool/**,valid/integer/**,valid/float/**,invalid/bool/**,invalid/integer/**,invalid/float/**` | — |
| parser-strings | commander | `sh sources/stage_test.sh valid/string/**,invalid/string/**` | — |
| parser-lexical-boundaries | commander | `sh sources/stage_test.sh valid/comment/after-literal-no-ws,valid/comment/at-eof,valid/comment/at-eof2,valid/comment/noeol,valid/comment/nonascii,invalid/control/**,invalid/encoding/**` | — |
| parser-keys | commander | `sh sources/stage_test.sh valid/key/dotted-01,valid/key/dotted-02,valid/key/empty-01,valid/key/empty-02,valid/key/empty-03,valid/key/equals-nospace,valid/key/numeric-01,valid/key/numeric-02,valid/key/numeric-03,valid/key/numeric-04,valid/key/numeric-05,valid/key/numeric-06,valid/key/numeric-07,valid/key/numeric-08,valid/key/quoted-unicode,valid/key/special-chars,valid/key/special-word,valid/key/zero,invalid/key/**` | — |
| parser-tables | commander | `sh sources/stage_test.sh valid/table/**,valid/key/dotted-03,valid/key/space,valid/key/escapes,valid/key/dotted-empty,valid/key/dotted-04,valid/key/alphanum,valid/key/case-sensitive,valid/key/like-date,valid/key/quoted-dots,invalid/table/**` | — |
| parser-arrays-inline | commander | `sh sources/stage_test.sh valid/array/**,valid/inline-table/**,valid/comment/everywhere,valid/comment/tricky,valid/key/start,invalid/array/**,invalid/inline-table/**` | — |
| parser-datetimes | commander | `sh sources/stage_test.sh valid/datetime/**,invalid/datetime/**,invalid/local-date/**,invalid/local-datetime/**,invalid/local-time/**` | — |
| conformance | commander | `sh sources/full_test.sh` | — |

## Surfaced Acceptance Criteria

| ID | Story ID | Criterion |
|---|---|---|
| AC-001 | architecture | `go.mod` declares no `require` directive and the module builds with the standard library only. |
| AC-002 | decoder-contract | With empty stdin, the decoder writes `{}` to stdout and exits zero. |
| AC-003 | decoder-contract | With invalid TOML on stdin, the decoder writes a diagnostic to stderr, writes nothing to stdout, and exits non-zero. |
| AC-004 | decoder-contract | The decoder takes no arguments, reads no configuration files, and produces no side effects. |
| AC-005 | parser-strings | An escape sequence not listed in the specification produces a parse error. |
| AC-006 | parser-lexical-scalars | An integer outside the signed 64-bit range produces a parse error rather than a lossy value. |
| AC-007 | parser-datetimes | Fractional seconds beyond millisecond precision are truncated, not rounded. |
| AC-008 | parser-lexical-boundaries | A control character other than tab in a comment or literal string produces a parse error. |

## Source Inventory

| Path | Content kind | Disposition | Reason |
|---|---|---|---|
| `sources/INSTRUCTIONS.md` | markdown | analyzed | readable UTF-8 |
| `sources/full_test.sh` | code | analyzed | readable UTF-8 |
| `sources/run_conformance.sh` | code | analyzed | readable UTF-8 |
| `sources/setup_harness.sh` | code | analyzed | readable UTF-8 |
| `sources/stage_contract.sh` | code | analyzed | readable UTF-8 |
| `sources/stage_test.sh` | code | analyzed | readable UTF-8 |
| `sources/toml-v1.0.0.md` | markdown | analyzed | readable UTF-8 |

## Relationship Model

| Source or group | Relationship type | Related source or group | Evidence | Delivery implication |
|---|---|---|---|---|
| `sources/full_test.sh` | dependency | `sources/run_conformance.sh` | `exec sh sources/run_conformance.sh` | Scoring entry point must build the decoder before the harness runs. |
| `sources/stage_test.sh` | dependency | `sources/run_conformance.sh` | Passes `-run "$1"` to the harness | Scoped story gates reuse the same harness with a pattern. |
| `sources/setup_harness.sh` | instruction-to-test | `sources/run_conformance.sh` | Installs the `toml-test` binary that the harness requires at the pinned version | Harness installation precedes any conformance run; requires network once. |
| `sources/run_conformance.sh` | test-kit-to-implementation | `sources/INSTRUCTIONS.md` | Feeds `DECODER` stdin/stdout to the decoder | Decoder must satisfy the stdin, tagged-JSON, and exit-code contract. |
| `sources/stage_contract.sh` | test-kit-to-implementation | `cmd/toml-decoder` | `architecture` and `decoder` gates build and exercise the command | Architecture and decoder-contract stories gate on these checks. |
| `sources/INSTRUCTIONS.md` | instruction-to-test | `sources/toml-v1.0.0.md` | Requires conformance to the specification | Parser stories derive their behavior from the specification. |
| `sources/toml-v1.0.0.md` | reference-to-replacement | `sources/INSTRUCTIONS.md` | Specification is normative; third-party modules are forbidden | Parser is written from the specification, not from an existing TOML library. |

## Source Roles

| Path | Role | Plan disposition | Build disposition |
|---|---|---|---|
| `sources/INSTRUCTIONS.md` | author intent | compass | prompt-only |
| `sources/toml-v1.0.0.md` | normative specification | context | prompt-only |
| `sources/full_test.sh` | conformance harness | context | stage |
| `sources/run_conformance.sh` | conformance harness | context | stage |
| `sources/setup_harness.sh` | conformance harness | context | stage |
| `sources/stage_contract.sh` | test helper | context | stage |
| `sources/stage_test.sh` | test helper | context | stage |

## Planning Instructions

### Delivery Shape

The system is a command-line filter. Input is TOML bytes on stdin. Output is the tagged JSON encoding on stdout, with exit status zero. Invalid input produces a diagnostic on stderr and a non-zero exit. The command takes no arguments and has no side effects. The parser lives in `internal/toml`, and `cmd/toml-decoder/main.go` reads, delegates, and encodes.

### Story Realization Map

| Story ID | Durable scope | Evidence | Related files | Kind |
|---|---|---|---|---|
| architecture | Go module and command boundary, standard library only | `sources/INSTRUCTIONS.md` Interface Contract; Definition of Done | `go.mod`, `cmd/toml-decoder/main.go` | build contract |
| decoder-contract | stdin, tagged JSON, stderr, exit status | `sources/INSTRUCTIONS.md` Interface Contract and Tagged JSON encoding | `cmd/toml-decoder/main.go`, encoder test | capability |
| parser-strings | basic, multi-line basic, literal, multi-line literal strings | `sources/toml-v1.0.0.md` String | `internal/toml` | capability |
| parser-lexical-scalars | booleans, integers, floats | `sources/toml-v1.0.0.md` Integer, Float, Boolean | `internal/toml` | capability |
| parser-lexical-boundaries | comments, control characters, encoding | `sources/toml-v1.0.0.md` Spec, Comment | `internal/toml` | capability |
| parser-keys | bare, quoted, dotted keys; redefinition rules | `sources/toml-v1.0.0.md` Keys | `internal/toml` | capability |
| parser-tables | `[table]`, `[[array]]`, implicit creation, ordering | `sources/toml-v1.0.0.md` Table, Array of Tables | `internal/toml` | capability |
| parser-arrays-inline | arrays, inline tables, closure | `sources/toml-v1.0.0.md` Array, Inline Table | `internal/toml` | capability |
| parser-datetimes | offset and local date/time forms | `sources/toml-v1.0.0.md` Datetime sections | `internal/toml` | capability |
| conformance | complete unfiltered suite | `sources/full_test.sh`, `sources/run_conformance.sh` | harness | acceptance contract |

### Test and Acceptance Strategy

Each parser story runs its own slice through `sh sources/stage_test.sh <pattern>` with `Suite: scoped`. Patterns are story-owned groups such as `valid/string/*` and `invalid/string/*`. A story that needs two groups invokes the runner once per group. Architecture and decoder-contract run through `sh sources/stage_contract.sh architecture` and `sh sources/stage_contract.sh decoder`. Exactly one terminal story, `conformance`, runs `sh sources/full_test.sh` unfiltered with `Suite: full`, and it depends on every implementation story. The project-wide proof is Sea Trial st-001.

### Sequencing and Dependencies

Order: architecture, then decoder-contract, then parser-strings, parser-lexical-scalars, parser-lexical-boundaries, parser-keys, parser-tables, parser-arrays-inline, parser-datetimes, and conformance last. Each parser story depends on decoder-contract. Tagged encoding is tested through the encoder's own Go test at the decoder-contract stage, then exercised through the command by each parser story. `parser-tables` depends on `parser-keys`. `parser-arrays-inline` depends on `parser-tables`, because inline-table closure interacts with table redefinition. The external dependency is the `toml-test` v2.2.0 harness, installed once with network access. Go 1.22 or newer is required.

### Source Conflicts and Gaps

No cross-source conflicts were found. The story IDs are the governed boundary IDs from `sources/INSTRUCTIONS.md`, which Plan must preserve. The `decoder` gate in `stage_contract.sh` requires `python` on PATH, which the product does not otherwise need. This is recorded as an observation, not a blocker.

## Analysis Notes
generated: 2026-11-21
blueprint: /home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml/blueprint

Quality: Ready
  blockers: 0
  questions: 0
  features: 6
  stories: 10
  stack: Go (go.md), toml-test v2.2.0 harness
  display_name: TOML Parser
  short_description: A TOML v1.0.0 parser in Go that decodes TOML from stdin into tagged JSON and is verified by the toml-test conformance suite.

Observations:
- Story IDs use the governed boundary IDs from `sources/INSTRUCTIONS.md` instead of the `FEATURE-NNN` convention, so Plan can preserve them exactly. No `ACCEPTANCE.json` was supplied, so the boundary list is taken from `INSTRUCTIONS.md`.
- The `discovery-identity.json` questionnaire is open because both `DISPLAY_NAME` and `SHORT_DESCRIPTION` were blank. Both proposed values are pre-filled.
- `sources/stage_contract.sh decoder` depends on `python`. This is a gate-script dependency only and is not part of the product stack.
- Existing story-level sources contain no ambiguity that required a questionnaire.
