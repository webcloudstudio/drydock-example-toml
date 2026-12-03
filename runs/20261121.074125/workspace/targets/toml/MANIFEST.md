# MANIFEST: toml
updated:     2026-11-21T07:46:55+00:00
state:       approved
blocks:      6

applied_specs: |
  ARCHITECTURE.md sha256=5fce66f1475d50403362217c68be699a7d2f375870361288a2908f239c92d0a8 commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-2 applied_at=2026-11-21T07:51:18+00:00 build_sha256=56a433080477001255e2e80ee062a282255e6e675b02dc91e51e82c27ec722cf
  ARCHITECTURE_compact.md sha256=1108662faec499bafb228bb8516e0698a9c75ed8fa8e2d579b80b647d66783e0 commit=94a178a41788b426305d03e7e642a35beefb23c5 applied_by=block-6 applied_at=2026-11-21T08:01:44+00:00 build_sha256=1108662faec499bafb228bb8516e0698a9c75ed8fa8e2d579b80b647d66783e0
  FEATURE-Boundaries.md sha256=07bf6c91956c72b29379aa9b7bb14bb57eca30ab577aefa8175c47ab0fad73cc commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-3 applied_at=2026-11-21T07:56:57+00:00 build_sha256=964b3357a82dc6b58292f75ce8a4f7f9d5287520e18750827da613f622fbcffc
  FEATURE-Conformance.md sha256=5696766ed6945fb7bfef044d5e9d6c9a82b9b3093994bd2f59649ec81e3956c6 commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-6 applied_at=2026-11-21T08:01:44+00:00 build_sha256=f958d702bc80f097a27999b7307eddba48197ee4ab24ec345271f0d34f839984
  FEATURE-Containers.md sha256=955b4f09933dec3eaa0aea69bc29179ddeed71fac91493260720fb4a9886567e commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-5 applied_at=2026-11-21T08:01:26+00:00 build_sha256=e6ae263eab1bd752256c229bd817a359f9cb979e9aec9321fc7a1f3919058e35
  FEATURE-Datetimes.md sha256=1c02c5fe6951a653d4fb82efd27850a02ccb259f3a6900642ad60fd5b0a3dcb9 commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-3 applied_at=2026-11-21T07:56:57+00:00 build_sha256=0ca110d12c943c13378ba5665470fc624253b09e385f09c70f09163025a7cecb
  FEATURE-Decoder.md sha256=6513b99b00f1d83897effa39c3de3827b7a447211f9fe943c61ba4bc912aab2a commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-2 applied_at=2026-11-21T07:51:18+00:00 build_sha256=4feb686afffdd460932aed60ef1b35f0ff3987f02e5d84ef8ca5db92ad795710
  FEATURE-Keys.md sha256=b1e3d88957dcc769dfcd393e64785c0ff1eab7f320318db8ff497337da689f6c commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-3 applied_at=2026-11-21T07:56:57+00:00 build_sha256=b6bbe5448ae42fa5f7eccb6b365c5d4d654da8c02e1b2b5a43b092f9fac5904f
  FEATURE-Scalars.md sha256=8142a56f1d960871ff1c58e30d4b61abe6121c62e9180e9890f96e0662d66b24 commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-3 applied_at=2026-11-21T07:56:57+00:00 build_sha256=bbd1ed216639aa52f54fbe8e0c0eb7522fd940653bfd2116999bde9029a4d402
  FEATURE-Strings.md sha256=b944e66296f248bd8e97f65a1d7d85c9bde698d9d778df9345fab60951c1a526 commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-3 applied_at=2026-11-21T07:56:57+00:00 build_sha256=966f966b553cb4893d2bdb30cf459da6d588d4d8335d7238240dea23cef092cb
  FEATURE-Tables.md sha256=674fa70bd9961b2cbff7e69c276c19543b518fa4e02342b695729d87714ac3ab commit=19ad88be0539661d8ec6348263c251891caf992d applied_by=block-4 applied_at=2026-11-21T07:59:39+00:00 build_sha256=653fce4a71dcbb4a5a4a64b3010a0cc6c9c3bf3bdf4587e8721692b22c867b37
## story 1: Compilable standard-library-only Go module and decoder command boundary.
id:           architecture
evidence: evidence/block-1.md
summary:      Compilable standard-library-only Go module and decoder command boundary.
type:         foundational
kind:         capability
phase:        1
block:        1
implements:   ARCHITECTURE.md
instructions: |
  Initialize the root go.mod with a module path and a go directive of 1.22 or newer. Declare no require directives. The module uses the standard library only.
  Create cmd/toml-decoder/main.go as package main and an internal/toml package that compiles. main must not import any module other than the standard library.
  Record the module layout, the package boundary between cmd and internal/toml, and the toolchain floor in ARCHITECTURE.md.
  Gate: sh sources/stage_contract.sh architecture.
stack:        go.md, common.md
stack_mode:   builder
size:         13092
provides:     cmd/toml-decoder, internal/toml
acceptance:   yes
state: closed/verified

## story 2: Stdin, tagged JSON, diagnostic-stream, and exit-status contract for the decoder command.
id: decoder-contract
evidence: evidence/block-2.md
summary: Stdin, tagged JSON, diagnostic-stream, and exit-status contract for the decoder command.
type: service
kind: capability
phase: 1
block: 2
implements: FEATURE-Decoder.md
covers: decoder-contract
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7742
provides: toml.Decode, tagged JSON encoder
consumes: cmd/toml-decoder
instructions: |
  Implement cmd/toml-decoder/main.go to read all of stdin, call internal/toml.Decode, and encode the tagged result as JSON to stdout with exit status 0.
  On read, decode, or encode failure, write the diagnostic to stderr, write nothing to stdout, and exit 1. Use exit 1 as the conventional narrowest non-zero status.
  The program takes no arguments, reads no configuration, and has no side effects.
  Implement internal/toml.Decode with the minimal scope that the gate needs: an empty document decodes to an empty object, and a single bare-key decimal integer assignment such as answer = 42 decodes to a tagged integer. Invalid input such as answer = [ returns an error.
  Implement the tagged encoder for tables, arrays, booleans, strings, floats, and datetimes, and test it directly with the encoder's own Go test. Do not assert rejection of valid TOML that later parser stories must accept.
  Gate: sh sources/stage_contract.sh decoder.
acceptance: yes
depends: architecture
state: closed/verified

## story 3: TOML string forms: basic, multi-line basic, literal, and multi-line literal, with escape and control-character rules.
id: parser-strings
evidence: evidence/block-3.md
summary: TOML string forms: basic, multi-line basic, literal, and multi-line literal, with escape and control-character rules.
type: service
kind: capability
phase: 1
block: 3
implements: FEATURE-Strings.md
covers: parser-strings
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7893
consumes: toml.Decode
instructions: |
  Extend internal/toml to decode all four string forms from the TOML v1.0.0 specification in sources/toml-v1.0.0.md.
  Basic strings reject unescaped quotation marks, backslashes, and the disallowed control characters. Accept only the listed compact escapes and \uXXXX and \UXXXXXXXX escapes whose values are Unicode scalar values. Reject every other escape sequence.
  Multi-line basic strings trim a newline immediately after the opening delimiter and process line-ending backslashes. Multi-line literal strings trim the same leading newline and perform no escaping. Literal strings are single-line.
  Gate: sh sources/stage_test.sh 'valid/string/**,invalid/string/**'.
acceptance: yes
depends: decoder-contract
state: closed/verified

## story 4: Offset date-time, local date-time, local date, and local time forms, with millisecond precision and truncation.
id: parser-datetimes
evidence: evidence/block-3.md
summary: Offset date-time, local date-time, local date, and local time forms, with millisecond precision and truncation.
type: service
kind: capability
phase: 1
block: 3
implements: FEATURE-Datetimes.md
covers: parser-datetimes
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7396
consumes: toml.Decode
instructions: |
  Extend internal/toml to parse RFC 3339 offset date-times, local date-times, local dates, and local times. Accept a space in place of the T delimiter.
  Keep fractional seconds to millisecond precision and truncate further digits. Do not round.
  Encode offset date-times as RFC 3339 and local forms without an offset, as the tagged encoding in ARCHITECTURE.md specifies.
  Reject out-of-range components and malformed forms.
  Gate: sh sources/stage_test.sh 'valid/datetime/**,invalid/datetime/**,invalid/local-date/**,invalid/local-datetime/**,invalid/local-time/**'.
acceptance: yes
depends: decoder-contract
state: closed/verified

## story 5: Bare, quoted, and dotted key forms and key-definition redefinition rules.
id: parser-keys
evidence: evidence/block-3.md
summary: Bare, quoted, and dotted key forms and key-definition redefinition rules.
type: service
kind: capability
phase: 1
block: 3
implements: FEATURE-Keys.md
covers: parser-keys
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7535
consumes: toml.Decode
instructions: |
  Extend internal/toml to parse bare keys (A-Za-z0-9_-), quoted keys that follow basic or literal string rules including the empty quoted key, and dotted keys with optional whitespace around the dots.
  Bare keys that are all digits are strings. Keys are case-sensitive and bare and quoted keys with equal content are the same key.
  A key defined directly may not be defined again. A dotted key creates intermediate tables and may extend a table that was created implicitly, but may not turn an integer or other value into a table.
  Reject an empty bare key and a key/value pair not followed by a newline or end of file.
  Gate: sh sources/stage_test.sh 'valid/key/dotted-01,valid/key/dotted-02,valid/key/empty-01,valid/key/empty-02,valid/key/empty-03,valid/key/equals-nospace,valid/key/numeric-01,valid/key/numeric-02,valid/key/numeric-03,valid/key/numeric-04,valid/key/numeric-05,valid/key/numeric-06,valid/key/numeric-07,valid/key/numeric-08,valid/key/quoted-unicode,valid/key/special-chars,valid/key/special-word,valid/key/zero,invalid/key/**'.
acceptance: yes
depends: decoder-contract
state: closed/verified

## story 6: Comments, disallowed control characters, and UTF-8 encoding validation.
id: parser-lexical-boundaries
evidence: evidence/block-3.md
summary: Comments, disallowed control characters, and UTF-8 encoding validation.
type: service
kind: capability
phase: 1
block: 3
implements: FEATURE-Boundaries.md
covers: parser-lexical-boundaries
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7867
consumes: toml.Decode
instructions: |
  Extend internal/toml to treat a hash outside a string as the start of a comment that runs to end of line, and to accept comments at end of file with or without a trailing newline.
  Reject control characters other than tab in comments and literal strings. Reject the disallowed control characters in every context the specification names.
  Require the input to be valid UTF-8 and reject invalid byte sequences as a parse error.
  Gate: sh sources/stage_test.sh 'valid/comment/after-literal-no-ws,valid/comment/at-eof,valid/comment/at-eof2,valid/comment/noeol,valid/comment/nonascii,invalid/control/**,invalid/encoding/**'.
acceptance: yes
depends: decoder-contract
state: closed/verified

## story 7: Booleans, integers, and floats, including 64-bit range enforcement and special float values.
id: parser-lexical-scalars
evidence: evidence/block-3.md
summary: Booleans, integers, and floats, including 64-bit range enforcement and special float values.
type: service
kind: capability
phase: 1
block: 3
implements: FEATURE-Scalars.md
covers: parser-lexical-scalars
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 8361
consumes: toml.Decode
instructions: |
  Extend internal/toml to decode booleans, decimal, hexadecimal, octal, and binary integers, and floats including exponent forms and the special values inf and nan.
  Underscores are valid only between digits. Leading zeros and a leading plus on prefixed integers are invalid.
  Integers must fit the signed 64-bit range. An out-of-range integer is a parse error and never a lossy value.
  Floats are IEEE 754 binary64. Require digits on both sides of the decimal point and reject bare .7, 7., and 3.e+20.
  Gate: sh sources/stage_test.sh 'valid/bool/**,valid/integer/**,valid/float/**,invalid/bool/**,invalid/integer/**,invalid/float/**'.
acceptance: yes
depends: decoder-contract
state: closed/verified

## story 8: Standard tables, implicit table creation, redefinition errors, and arrays of tables.
id: parser-tables
evidence: evidence/block-4.md
summary: Standard tables, implicit table creation, redefinition errors, and arrays of tables.
type: service
kind: capability
phase: 1
block: 4
implements: FEATURE-Tables.md
covers: parser-tables
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7558
consumes: toml.Decode
instructions: |
  Extend internal/toml to parse [table] headers with the same key rules as parser-keys, including dotted and quoted header names with optional whitespace.
  Super-tables are created implicitly. A table may be defined by its header once. A later header may define a super-table of an earlier table. Dotted keys may not redefine a table defined with a header, but a header may define a sub-table of a table created by dotted keys.
  Parse [[array]] headers. Each occurrence appends a new table element, and references point to the most recent element. A parent that is an array element must already exist.
  Reject redefining a table as an array, an array as a table, a static array (including an empty one) as an array of tables, and a table that conflicts with an earlier array of tables.
  Gate: sh sources/stage_test.sh 'valid/table/**,valid/key/dotted-03,valid/key/space,valid/key/escapes,valid/key/dotted-empty,valid/key/dotted-04,valid/key/alphanum,valid/key/case-sensitive,valid/key/like-date,valid/key/quoted-dots,invalid/table/**'.
acceptance: yes
depends: decoder-contract, parser-keys
state: closed/verified

## story 9: Arrays, inline tables, and inline-table closure.
id: parser-arrays-inline
evidence: evidence/block-5.md
summary: Arrays, inline tables, and inline-table closure.
type: service
kind: capability
phase: 1
block: 5
implements: FEATURE-Containers.md
covers: parser-arrays-inline
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md
stack_mode: consumer
size: 7308
consumes: toml.Decode
instructions: |
  Extend internal/toml to parse arrays of any value type, including mixed types and nested arrays. Permit newlines, comments, and one trailing comma inside a multi-line array.
  Parse inline tables on a single line with comma-separated key/value pairs, no trailing comma, and dotted keys inside. Inline tables are closed: a later statement may not add keys to or redefine an inline table, and a header may not redefine a table that an inline table assigned.
  Reject an inline table that spans lines unless the newlines appear within a value.
  Gate: sh sources/stage_test.sh 'valid/array/**,valid/inline-table/**,valid/comment/everywhere,valid/comment/tricky,valid/key/start,invalid/array/**,invalid/inline-table/**'.
acceptance: yes
depends: decoder-contract, parser-tables
state: closed/verified

## story 10: Complete unfiltered toml-test conformance suite, the terminal verification of the decoder.
id: conformance
evidence: evidence/block-6.md
summary: Complete unfiltered toml-test conformance suite, the terminal verification of the decoder.
type: feature
kind: test harness
phase: 1
block: 6
implements: FEATURE-Conformance.md
covers: conformance
accepts: st-001
context: ARCHITECTURE_compact.md
stack: go.md, common.md
stack_mode: consumer
size: 8344
consumes: cmd/toml-decoder, toml.Decode
instructions: |
  This is the terminal story. It is the last story in the build order and every implementation story precedes it.
  Its Programmatic Acceptance runs sh sources/full_test.sh unfiltered and declares Suite: full. It requires exit status 0 and nothing else.
  Do not assert a suite case count or the text of the summary line. Do not filter, skip, or reinterpret suite cases.
  This story owns no parsing behavior. It verifies the assembled command against the whole suite after every implementation story closes.
acceptance: yes
depends: decoder-contract, parser-strings, parser-lexical-scalars, parser-lexical-boundaries, parser-keys, parser-tables, parser-arrays-inline, parser-datetimes
state: closed/verified
