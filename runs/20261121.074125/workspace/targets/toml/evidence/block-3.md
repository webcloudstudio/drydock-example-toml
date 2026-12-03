# Evidence: Block 3 · Service (block-3)

- block type: block
- date: 2026-11-21
- resulting state: closed/verified
- story points (combined assembled cost): 14059
- execution id: 20261121.075151.281Z-71abe6fd

## Stories built
- TOML string forms: basic, multi-line basic, literal, and multi-line literal, with escape and control-character rules. (parser-strings) [story]
- Offset date-time, local date-time, local date, and local time forms, with millisecond precision and truncation. (parser-datetimes) [story]
- Bare, quoted, and dotted key forms and key-definition redefinition rules. (parser-keys) [story]
- Comments, disallowed control characters, and UTF-8 encoding validation. (parser-lexical-boundaries) [story]
- Booleans, integers, and floats, including 64-bit range enforcement and special float values. (parser-lexical-scalars) [story]

## Stacked context
- stack: go_compact.md (SP 3479)
- compass: COMPASS.md (SP 970)
- implements: FEATURE-Strings.md (SP 1709)
- context: ARCHITECTURE_compact.md (SP 245)
- implements: FEATURE-Datetimes.md (SP 1195)
- implements: FEATURE-Keys.md (SP 1222)
- implements: FEATURE-Boundaries.md (SP 1701)
- implements: FEATURE-Scalars.md (SP 2191)

## Build directory changes
- internal/toml/datetime.go
- internal/toml/datetime_test.go
- internal/toml/decode_test.go
- internal/toml/keys_test.go
- internal/toml/lexical_test.go
- internal/toml/scalars.go
- internal/toml/scalars_test.go
- internal/toml/strings.go
- internal/toml/strings_test.go
- internal/toml/toml.go
- internal/toml/toml_test.go
- toml-decoder

## Pre-build acceptance observation
- RED: 1d886801-ed56-5638-a179-3f50c4c79897 (FEATURE-Boundaries.md)
  intent: Comments at end of file, with or without a trailing newline, and comments containing a tab or non-ASCII text leave the document value unchanged.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      source = 'a = 1 # note'
      out = ''
      err = 'toml-decoder: toml: invalid integer "1 # note"\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "1d886801-ed56-5638-a179-3f50c4c79897.py", line 13, in <module>
        assert code == 0, (source, code, out, err)
               ^^^^^^^^^
    AssertionError: ('a = 1 # note', 1, '', 'toml-decoder: toml: invalid integer "1 # note"\n')
- RED: 3e02fbe2-6b25-500f-b1bf-b6ee0af722d6 (FEATURE-Boundaries.md)
  intent: A comment written directly after a basic string with no whitespace is accepted.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: invalid integer "\\"x\\"# note"\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "3e02fbe2-6b25-500f-b1bf-b6ee0af722d6.py", line 7, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: invalid integer "\\"x\\"# note"\n')
- GREEN (prepassed): b33fc030-1e02-51f5-a1ef-25ad957e0380 (FEATURE-Boundaries.md)
  intent: Disallowed control characters in a comment, a literal string, and a basic string are each rejected with failure status and empty stdout.
  return code: 0
- GREEN (prepassed): 71957baa-6b70-5a8c-ac8f-e6684d89e9dd (FEATURE-Boundaries.md)
  intent: Input bytes that are not valid UTF-8 are rejected, whether they appear in a value or in a comment.
  return code: 0
  stdout:
    b'toml-decoder: toml: invalid integer "\\"\\xff\\""\n'
    b'toml-decoder: toml: invalid integer "1 # \\xff"\n'
- RED: 5ebbb05c-2dd1-5715-8723-45981cf11c94 (FEATURE-Boundaries.md)
  intent: The comment, control-character, and encoding cases pass their governed slice of the authoritative conformance suite.
  return code: 1
  stdout:
    FAIL valid/comment/after-literal-no-ws
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727001):
            1 │[0m inf=inf#infinity
            2 │[0m nan=nan#not a number
            3 │[0m true=true#true
            4 │[0m false=false#false
    
         output from parser-cmd (PID 727001) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/comment/at-eof
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 726999):
            1 │[0m # This is a full-line comment
            2 │[0m key = "value" # This is a comment at the end of a line
    
         output from parser-cmd (PID 726999) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/comment/at-eof2
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727020):
            1 │[0m # This is a full-line comment
            2 │[0m key = "value" # This is a comment at the end of a line
    
         output from parser-cmd (PID 727020) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/comment/noeol
         toml-decoder: toml: expected key = value
     
         Exit 1
    
         input sent to parser-cmd (PID 727021):
            1 │[0m # single comment without any eol characters
    
         output from parser-cmd (PID 727021) (stderr):
            1 │[0m toml-decoder: toml: expected key = value
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/comment/nonascii
         toml-decoder: toml: expected key = value
     
         Exit 1
    
         input sent to parser-cmd (PID 727019):
            1 │[0m # ~  ÿ ퟿  ￿ 𐀀 􏿿
    
         output from parser-cmd (PID 727019) (stderr):
            1 │[0m toml-decoder: toml: expected key = value
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 833
      valid tests:   0 passed,  5 failed
    encoder tests: no encoder command given
    invalid tests:  46 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/comment/after-literal-no-ws,valid/comment/at-eof,valid/comment/at-eof2,valid/comment/noeol,valid/comment/nonascii,invalid/control/**,invalid/encoding/**'], returncode=1, stdout='FAIL valid/comment/after-literal-no-ws\n     toml-decoder: toml: unsupported input: only a single assignment line is accepted\n \n     Exit 1\n\n     input sent … (+2765 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "5ebbb05c-2dd1-5715-8723-45981cf11c94.py", line 13, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1
- RED: b10c36cf-6464-5f50-83b0-4c25ac8c6447 (FEATURE-Keys.md)
  intent: The decoder accepts the valid key forms and rejects the invalid key forms in the key conformance groups this story owns.
  return code: 1
  stdout:
    FAIL valid/key/dotted-01
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727389):
            1 │[0m name.first = "Arthur"
            2 │[0m "name".'last' = "Dent"
            3 │[0m
            4 │[0m many.dots.dot.dot.dot = 42
    
         output from parser-cmd (PID 727389) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/dotted-02
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727377):
            1 │[0m # Note: this file contains literal tab characters.
            2 │[0m
            3 │[0m # Space are ignored, and key parts can be quoted.
            4 │[0m count.a       = 1
            5 │[0m count . b     = 2
            6 │[0m "count"."c"   = 3
            7 │[0m "count" . "d" = 4
            8 │[0m 'count'.'e'   = 5
            9 │[0m 'count' . 'f' = 6
           10 │[0m "count".'g'   = 7
           11 │[0m "count" . 'h' = 8
           12 │[0m count.'i'     = 9
           13 │[0m count 	.	 'j'	   = 10
           14 │[0m "count".k     = 11
           15 │[0m "count" . l   = 12
    
         output from parser-cmd (PID 727377) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/empty-01
         toml-decoder: toml: invalid bare key "\"\""
     
         Exit 1
    
         input sent to parser-cmd (PID 727354):
            1 │[0m "" = "blank"
    
         output from parser-cmd (PID 727354) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "\"\""
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/empty-02
         toml-decoder: toml: invalid bare key "''"
     
         Exit 1
    
         input sent to parser-cmd (PID 727358):
            1 │[0m '' = "blank"
    
         output from parser-cmd (PID 727358) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "''"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/empty-03
         toml-decoder: toml: invalid bare key "''"
     
         Exit 1
    
         input sent to parser-cmd (PID 727356):
            1 │[0m ''=0
    
         output from parser-cmd (PID 727356) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "''"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-01
         toml-decoder: toml: invalid integer "true"
     
         Exit 1
    
         input sent to parser-cmd (PID 727355):
            1 │[0m 1     = true
    
         output from parser-cmd (PID 727355) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "true"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-02
         toml-decoder: toml: invalid bare key "1.2"
     
         Exit 1
    
         input sent to parser-cmd (PID 727353):
            1 │[0m 1.2   = true
    
         output from parser-cmd (PID 727353) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "1.2"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-03
         toml-decoder: toml: invalid integer "true"
     
         Exit 1
    
         input sent to parser-cmd (PID 727401):
            1 │[0m 0123  = true
    
         output from parser-cmd (PID 727401) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "true"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-04
         toml-decoder: toml: invalid bare key "01.23"
     
         Exit 1
    
         input sent to parser-cmd (PID 727402):
            1 │[0m 01.23 = true
    
         output from parser-cmd (PID 727402) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "01.23"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-05
         toml-decoder: toml: invalid bare key "23.01"
     
         Exit 1
    
         input sent to parser-cmd (PID 727403):
            1 │[0m 23.01 = true
    
         output from parser-cmd (PID 727403) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "23.01"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-06
         toml-decoder: toml: invalid integer "true"
     
         Exit 1
    
         input sent to parser-cmd (PID 727404):
            1 │[0m -1    = true
    
         output from parser-cmd (PID 727404) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "true"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-07
         toml-decoder: toml: invalid integer "true"
     
         Exit 1
    
         input sent to parser-cmd (PID 727405):
            1 │[0m -01   = true
    
         output from parser-cmd (PID 727405) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "true"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/numeric-08
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727406):
            1 │[0m 1  = 'one'
            2 │[0m 01 = 'zero one'
    
         output from parser-cmd (PID 727406) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/quoted-unicode
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727407):
            1 │[0m
            2 │[0m "\u0000" = "null"
            3 │[0m '\u0000' = "different key"
            4 │[0m "\u0008 \u000c \U00000041 \u007f \u0080 \u00ff \ud7ff \ue000 \uffff \U00010000 \U0010ffff" = "escaped key"
            5 │[0m
            6 │[0m "~  ÿ ퟿  ￿ 𐀀 􏿿" = "basic key"
            7 │[0m 'l ~  ÿ ퟿  ￿ 𐀀 􏿿' = "literal key"
    
         output from parser-cmd (PID 727407) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/special-chars
         toml-decoder: toml: invalid bare key "\""
     
         Exit 1
    
         input sent to parser-cmd (PID 727427):
            1 │[0m "=~!@$^&*()_+-`1234567890[]|/?><.,;:'=" = 1
    
         output from parser-cmd (PID 727427) (stderr):
            1 │[0m toml-decoder: toml: invalid bare key "\""
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/special-word
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727435):
            1 │[0m false = false
            2 │[0m true = 1
            3 │[0m inf = 100000000
            4 │[0m nan = "ceci n'est pas un nombre"
    
         output from parser-cmd (PID 727435) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 805
      valid tests:   2 passed, 16 failed
    encoder tests: no encoder command given
    invalid tests:  61 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/key/dotted-01,valid/key/dotted-02,valid/key/empty-01,valid/key/empty-02,valid/key/empty-03,valid/key/equals-nospace,valid/key/numeric-01,valid/key/numeric-02,valid/key/numeric-03,valid/key/numeric-04,valid/key/numeric-05,valid/key/numeric-06,valid/key/numeric-07,valid/key/numeric-08,valid/key/quoted-unicode,valid/key/special-chars,valid/… (+8192 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "b10c36cf-6464-5f50-83b0-4c25ac8c6447.py", line 10, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1
- RED: d1422844-bb97-5def-a700-1aaed1ff1245 (FEATURE-Datetimes.md)
  intent: The decoder accepts the valid offset, local, and time datetime forms and rejects the invalid datetime forms in the datetime conformance groups this story owns.
  return code: 1
  stdout:
    FAIL valid/datetime/datetime
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727853):
            1 │[0m space = 1987-07-05 17:45:00Z
            2 │[0m
            3 │[0m # ABNF is case-insensitive, both "Z" and "z" must be supported.
            4 │[0m lower = 1987-07-05t17:45:00z
    
         output from parser-cmd (PID 727853) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/edge
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727852):
            1 │[0m first-offset = 0001-01-01 00:00:00Z
            2 │[0m first-local  = 0001-01-01 00:00:00
            3 │[0m first-date   = 0001-01-01
            4 │[0m
            5 │[0m last-offset = 9999-12-31 23:59:59Z
            6 │[0m last-local  = 9999-12-31 23:59:59
            7 │[0m last-date   = 9999-12-31
    
         output from parser-cmd (PID 727852) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/invalid-date-in-string
         toml-decoder: toml: invalid integer "'2020-01-01x'"
     
         Exit 1
    
         input sent to parser-cmd (PID 727873):
            1 │[0m s = '2020-01-01x'
    
         output from parser-cmd (PID 727873) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "'2020-01-01x'"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/leap-year
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727860):
            1 │[0m 2000-datetime       = 2000-02-29 15:15:15Z
            2 │[0m 2000-datetime-local = 2000-02-29 15:15:15
            3 │[0m 2000-date           = 2000-02-29
            4 │[0m
            5 │[0m 2024-datetime       = 2024-02-29 15:15:15Z
            6 │[0m 2024-datetime-local = 2024-02-29 15:15:15
            7 │[0m 2024-date           = 2024-02-29
    
         output from parser-cmd (PID 727860) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/local
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727886):
            1 │[0m local = 1987-07-05T17:45:00
            2 │[0m milli = 1977-12-21T10:32:00.555
            3 │[0m space = 1987-07-05 17:45:00
    
         output from parser-cmd (PID 727886) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/local-date
         toml-decoder: toml: invalid integer "1987-07-05"
     
         Exit 1
    
         input sent to parser-cmd (PID 727885):
            1 │[0m bestdayever = 1987-07-05
    
         output from parser-cmd (PID 727885) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "1987-07-05"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/local-time
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727856):
            1 │[0m besttimeever = 17:45:00
            2 │[0m milliseconds = 10:32:00.555
    
         output from parser-cmd (PID 727856) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/milliseconds
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727851):
            1 │[0m utc1  = 1987-07-05T17:45:56.123Z
            2 │[0m utc2  = 1987-07-05T17:45:56.6Z
            3 │[0m wita1 = 1987-07-05T17:45:56.123+08:00
            4 │[0m wita2 = 1987-07-05T17:45:56.6+08:00
    
         output from parser-cmd (PID 727851) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/datetime/timezone
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 727904):
            1 │[0m utc  = 1987-07-05T17:45:56Z
            2 │[0m pdt  = 1987-07-05T17:45:56-05:00
            3 │[0m nzst = 1987-07-05T17:45:56+12:00
            4 │[0m nzdt = 1987-07-05T17:45:56+13:00  # DST
    
         output from parser-cmd (PID 727904) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 805
      valid tests:   0 passed,  9 failed
    encoder tests: no encoder command given
    invalid tests:  70 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/datetime/**,invalid/datetime/**,invalid/local-date/**,invalid/local-datetime/**,invalid/local-time/**'], returncode=1, stdout='FAIL valid/datetime/datetime\n     toml-decoder: toml: unsupported input: only a single assignment line is accepted\n \n     Exit 1\n\n     input sent to parser-cmd (PID 727853):\n        1 │\x1b[0m space = 1987-… (+5576 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "d1422844-bb97-5def-a700-1aaed1ff1245.py", line 10, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1
- RED: 8be1d53a-3100-5a5d-8180-a90e21ba4ecd (FEATURE-Scalars.md)
  intent: The boolean tokens decode to tagged booleans that keep their written text.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "8be1d53a-3100-5a5d-8180-a90e21ba4ecd.py", line 7, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n')
- RED: 4cbaa2d5-f2ab-54dc-b529-3c66238be204 (FEATURE-Scalars.md)
  intent: Decimal, hexadecimal, octal, and binary integers decode to the base-10 value of the number they spell.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "4cbaa2d5-f2ab-54dc-b529-3c66238be204.py", line 7, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n')
- RED: e813dad2-f43f-5890-b119-1d849f77a66a (FEATURE-Scalars.md)
  intent: The largest and smallest signed 64-bit integers decode exactly.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "e813dad2-f43f-5890-b119-1d849f77a66a.py", line 8, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n')
- RED: 2128c665-d9b0-5124-a6c5-f01ee1218b02 (FEATURE-Scalars.md)
  intent: Decimal, exponent, underscore-grouped, and special floats decode to the binary64 value their text names.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "2128c665-d9b0-5124-a6c5-f01ee1218b02.py", line 16, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n')
- GREEN (prepassed): 4a6582f6-6ceb-54c5-9b9d-a7d77e67e941 (FEATURE-Scalars.md)
  intent: Malformed booleans, integers, floats, and out-of-range integers are each rejected with failure status and empty stdout.
  return code: 0
- RED: daa208e2-4ab7-5469-bd9f-2d6d5e1e4298 (FEATURE-Scalars.md)
  intent: The boolean, integer, and float forms pass their governed slice of the authoritative conformance suite.
  return code: 1
  stdout:
    FAIL valid/bool/bool
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728841):
            1 │[0m t = true
            2 │[0m f = false
    
         output from parser-cmd (PID 728841) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/exponent
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728839):
            1 │[0m lower = 3e2
            2 │[0m upper = 3E2
            3 │[0m neg = 3e-2
            4 │[0m pos = 3E+2
            5 │[0m zero = 3e0
            6 │[0m pointlower = 3.1e2
            7 │[0m pointupper = 3.1E2
            8 │[0m minustenth = -1E-1
    
         output from parser-cmd (PID 728839) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/float
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728835):
            1 │[0m pi = 3.14
            2 │[0m pospi = +3.14
            3 │[0m negpi = -3.14
            4 │[0m zero-intpart = 0.123
            5 │[0m leading-zero-fractional = 0.0123
    
         output from parser-cmd (PID 728835) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/inf-and-nan
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728837):
            1 │[0m # We don't encode +nan and -nan back with the signs; many languages don't
            2 │[0m # support a sign on NaN (it doesn't really make much sense).
            3 │[0m nan = nan
            4 │[0m nan_neg = -nan
            5 │[0m nan_plus = +nan
            6 │[0m infinity = inf
            7 │[0m infinity_neg = -inf
            8 │[0m infinity_plus = +inf
    
         output from parser-cmd (PID 728837) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/long
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728862):
            1 │[0m longpi = 3.141592653589793
            2 │[0m neglongpi = -3.141592653589793
    
         output from parser-cmd (PID 728862) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/max-int
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728846):
            1 │[0m # Maximum and minimum safe natural numbers.
            2 │[0m max_float =  9_007_199_254_740_991.0
            3 │[0m min_float = -9_007_199_254_740_991.0
    
         output from parser-cmd (PID 728846) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/underscore
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729015):
            1 │[0m before = 3_141.5927
            2 │[0m after = 3141.592_7
            3 │[0m exponent = 3e1_4
    
         output from parser-cmd (PID 729015) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/float/zero
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728836):
            1 │[0m zero = 0.0
            2 │[0m signed-pos = +0.0
            3 │[0m signed-neg = -0.0
            4 │[0m exponent = 0e0
            5 │[0m exponent-two-0 = 0e00
            6 │[0m exponent-signed-pos = +0e0
            7 │[0m exponent-signed-neg = -0e0
    
         output from parser-cmd (PID 728836) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/integer/float64-max
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728869):
            1 │[0m # Maximum and minimum safe float64 natural numbers. Mainly here for
            2 │[0m # -int-as-float.
            3 │[0m max_int =  9_007_199_254_740_991
            4 │[0m min_int = -9_007_199_254_740_991
    
         output from parser-cmd (PID 728869) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/integer/integer
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728871):
            1 │[0m answer = 42
            2 │[0m posanswer = +42
            3 │[0m neganswer = -42
            4 │[0m zero = 0
    
         output from parser-cmd (PID 728871) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/integer/literals
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728872):
            1 │[0m bin1 = 0b11010110
            2 │[0m bin2 = 0b1_0_1
            3 │[0m
            4 │[0m oct1 = 0o01234567
            5 │[0m oct2 = 0o755
            6 │[0m oct3 = 0o7_6_5
            7 │[0m
            8 │[0m hex1 = 0xDEADBEEF
            9 │[0m hex2 = 0xdeadbeef
           10 │[0m hex3 = 0xdead_beef
           11 │[0m hex4 = 0x00987
    
         output from parser-cmd (PID 728872) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/integer/long
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728879):
            1 │[0m # int64 "should" be supported, but is not mandatory. It's fine to skip this
            2 │[0m # test.
            3 │[0m int64-max     = 9223372036854775807
            4 │[0m int64-max-neg = -9223372036854775808
    
         output from parser-cmd (PID 728879) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/integer/underscore
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728895):
            1 │[0m kilo = 1_000
            2 │[0m x = 1_1_1_1
    
         output from parser-cmd (PID 728895) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/integer/zero
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 728897):
            1 │[0m d1 = 0
            2 │[0m d2 = +0
            3 │[0m d3 = -0
            4 │[0m
            5 │[0m h1 = 0x0
            6 │[0m h2 = 0x00
            7 │[0m h3 = 0x00000
            8 │[0m
            9 │[0m o1 = 0o0
           10 │[0m a2 = 0o00
           11 │[0m a3 = 0o00000
           12 │[0m
           13 │[0m b1 = 0b0
           14 │[0m b2 = 0b00
           15 │[0m b3 = 0b00000
    
         output from parser-cmd (PID 728897) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 774
      valid tests:   0 passed, 14 failed
    encoder tests: no encoder command given
    invalid tests:  96 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/bool/**,valid/integer/**,valid/float/**,invalid/bool/**,invalid/integer/**,invalid/float/**'], returncode=1, stdout='FAIL valid/bool/bool\n     toml-decoder: toml: unsupported input: only a single assignment line is accepted\n \n     Exit 1\n\n     input sent to parser-cmd (PID 728841):\n        1 │\x1b[0m t = true\n        2 │\x1b[0m f … (+9086 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "daa208e2-4ab7-5469-bd9f-2d6d5e1e4298.py", line 10, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1
- RED: 73915e0f-8ec1-5eb6-a3ae-7dc782c2fc45 (FEATURE-Strings.md)
  intent: A basic string decodes its compact and Unicode escape sequences to the characters they name.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: invalid integer "\\"a\\\\tb\\\\\\"c\\\\\\\\d\\\\u00e9\\""\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "73915e0f-8ec1-5eb6-a3ae-7dc782c2fc45.py", line 7, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: invalid integer "\\"a\\\\tb\\\\\\"c\\\\\\\\d\\\\u00e9\\""\n')
- GREEN (prepassed): bbdf218b-9254-5cb0-a643-675616e5b8bc (FEATURE-Strings.md)
  intent: Unlisted escape sequences, non-scalar Unicode escapes, and newlines inside a literal string are each rejected with failure status and empty stdout.
  return code: 0
- RED: 5a09e003-0a76-5dce-90a7-aa4cfa24d2c0 (FEATURE-Strings.md)
  intent: Multi-line basic strings trim the newline after the opening delimiter and apply line-ending backslashes.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      source = 'text = """\nfirst \\\n\n   second"""\n'
      out = ''
      err = 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "5a09e003-0a76-5dce-90a7-aa4cfa24d2c0.py", line 10, in <module>
        assert code == 0, (source, code, out, err)
               ^^^^^^^^^
    AssertionError: ('text = """\nfirst \\\n\n   second"""\n', 1, '', 'toml-decoder: toml: unsupported input: only a single assignment line is accepted\n')
- RED: b5bf4593-3b10-56b7-97f9-ebab3e7776a7 (FEATURE-Strings.md)
  intent: Literal and multi-line literal strings keep backslashes exactly as written.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      source = "text = 'C:\\Users\\nodejs'\n"
      out = ''
      err = 'toml-decoder: toml: invalid integer "\'C:\\\\Users\\\\nodejs\'"\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "b5bf4593-3b10-56b7-97f9-ebab3e7776a7.py", line 11, in <module>
        assert code == 0, (source, code, out, err)
               ^^^^^^^^^
    AssertionError: ("text = 'C:\\Users\\nodejs'\n", 1, '', 'toml-decoder: toml: invalid integer "\'C:\\\\Users\\\\nodejs\'"\n')
- RED: e40720f2-467a-55c4-917e-3867c5d0270f (FEATURE-Strings.md)
  intent: The string forms pass their governed slice of the authoritative conformance suite.
  return code: 1
  stdout:
    FAIL valid/string/basic-escape-01
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729958):
            1 │[0m # Escape "
            2 │[0m test = "\"one\""
    
         output from parser-cmd (PID 729958) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/basic-escape-02
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729939):
            1 │[0m # Escape \ and then "
            2 │[0m test = "\\\"one"
    
         output from parser-cmd (PID 729939) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/basic-escape-03
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729973):
            1 │[0m # Escape \ four times and then "
            2 │[0m test = "\\\\\\\\\"one"
    
         output from parser-cmd (PID 729973) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/empty
         toml-decoder: toml: invalid integer "\"\""
     
         Exit 1
    
         input sent to parser-cmd (PID 729919):
            1 │[0m answer = ""
    
         output from parser-cmd (PID 729919) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "\"\""
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/ends-in-whitespace-escape
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729941):
            1 │[0m beee = """
            2 │[0m heeee
            3 │[0m geeee\
            4 │[0m
            5 │[0m
            6 │[0m       """
    
         output from parser-cmd (PID 729941) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/escape-tricky
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729921):
            1 │[0m end_esc = "String does not end here\" but ends here\\"
            2 │[0m lit_end_esc = 'String ends here\'
            3 │[0m
            4 │[0m multiline_unicode = """
            5 │[0m \u00a0"""
            6 │[0m
            7 │[0m multiline_not_unicode = """
            8 │[0m \\u0041"""
            9 │[0m
           10 │[0m multiline_end_esc = """When will it end? \"""...""\" should be here\""""
           11 │[0m
           12 │[0m lit_multiline_not_unicode = '''
           13 │[0m \u007f'''
           14 │[0m
           15 │[0m lit_multiline_end = '''There is no escape\'''
    
         output from parser-cmd (PID 729921) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/escaped-escape
         toml-decoder: toml: invalid integer "\"\\\\x64\""
     
         Exit 1
    
         input sent to parser-cmd (PID 729920):
            1 │[0m answer = "\\x64"
    
         output from parser-cmd (PID 729920) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "\"\\\\x64\""
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/escapes
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729918):
            1 │[0m backspace     = "|\b."
            2 │[0m tab           = "|\t."
            3 │[0m newline       = "|\n."
            4 │[0m formfeed      = "|\f."
            5 │[0m carriage      = "|\r."
            6 │[0m quote         = "|\"."
            7 │[0m backslash     = "|\\."
            8 │[0m delete        = "|\u007F."
            9 │[0m unitseparator = "|\u001F."
           10 │[0m
           11 │[0m # \u is escaped, so should NOT be interperted as a \u escape.
           12 │[0m notunicode1   = "|\\u."
           13 │[0m notunicode2   = "|\u005Cu."
           14 │[0m notunicode3   = "|\\u0075."
           15 │[0m notunicode4   = "|\\\u0075."
    
         output from parser-cmd (PID 729918) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/multibyte
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729959):
            1 │[0m # Test each multibyte length: 2, 3, and 4 bytes:
            2 │[0m # ɑ € 𐫱
            3 │[0m
            4 │[0m basic    = "ɑ € 𐫱 ɑ€𐫱"
            5 │[0m raw      = 'ɑ € 𐫱 ɑ€𐫱'
            6 │[0m ml-basic = """ɑ € 𐫱 ɑ€𐫱"""
            7 │[0m ml-raw   = '''ɑ € 𐫱 ɑ€𐫱'''
    
         output from parser-cmd (PID 729959) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/multibyte-escape
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729942):
            1 │[0m # Test each multibyte length: 2, 3, and 4 bytes:
            2 │[0m # ɑ € 𐫱
            3 │[0m
            4 │[0m basic-1    = "\u0251 \u20ac \U00010AF1 \u0251\u20ac\U00010AF1"
            5 │[0m ml-basic-1 = """\u0251 \u20ac \U00010AF1 \u0251\u20ac\U00010AF1"""
            6 │[0m
            7 │[0m # Again, but only using \U
            8 │[0m basic-2    = "\U00000251 \U000020ac \U00010AF1 \U00000251\U000020ac\U00010AF1"
            9 │[0m ml-basic-2 = """\U00000251 \U000020ac \U00010AF1 \U00000251\U000020ac\U00010AF1"""
    
         output from parser-cmd (PID 729942) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/multiline
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729978):
            1 │[0m # NOTE: this file includes some literal tab characters.
            2 │[0m
            3 │[0m equivalent_one = "The quick brown fox jumps over the lazy dog."
            4 │[0m equivalent_two = """
            5 │[0m The quick brown \
            6 │[0m
            7 │[0m
            8 │[0m   fox jumps over \
            9 │[0m     the lazy dog."""
           10 │[0m
           11 │[0m equivalent_three = """\
           12 │[0m        The quick brown \
           13 │[0m        fox jumps over \
           14 │[0m        the lazy dog.\
           15 │[0m        """
           16 │[0m
           17 │[0m whitespace-after-bs = """\
           18 │[0m        The quick brown \
           19 │[0m        fox jumps over \
           20 │[0m        the lazy dog.\
           21 │[0m        """
           22 │[0m
           23 │[0m no-space = """a\
           24 │[0m     b"""
           25 │[0m
           26 │[0m # Has tab character.
           27 │[0m keep-ws-before = """a   	\
           28 │[0m    b"""
           29 │[0m
           30 │[0m escape-bs-1 = """a \\
           31 │[0m b"""
           32 │[0m
           33 │[0m escape-bs-2 = """a \\\
           34 │[0m b"""
           35 │[0m
           36 │[0m escape-bs-3 = """a \\\\
           37 │[0m   b"""
    
         output from parser-cmd (PID 729978) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/multiline-empty
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729960):
            1 │[0m empty-1 = """"""
            2 │[0m
            3 │[0m # A newline immediately following the opening delimiter will be trimmed.
            4 │[0m empty-2 = """
            5 │[0m """
            6 │[0m
            7 │[0m # \ at the end of line trims newlines as well; note that last \ is followed by
            8 │[0m # two spaces, which are ignored.
            9 │[0m empty-3 = """\
           10 │[0m     """
           11 │[0m empty-4 = """\
           12 │[0m    \
           13 │[0m    \
           14 │[0m    """
    
         output from parser-cmd (PID 729960) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/multiline-escaped-crlf
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729961):
            1 │[0m # The following line should be an unescaped backslash followed by a Windows
            2 │[0m # newline sequence ("\r\n")
            3 │[0m 0="""\
            4 │[0m """
    
         output from parser-cmd (PID 729961) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/multiline-quotes
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729975):
            1 │[0m # Make sure that quotes inside multiline strings are allowed, including right
            2 │[0m # after the opening '''/""" and before the closing '''/"""
            3 │[0m
            4 │[0m lit_one = ''''one quote''''
            5 │[0m lit_two = '''''two quotes'''''
            6 │[0m lit_one_space = ''' 'one quote' '''
            7 │[0m lit_two_space = ''' ''two quotes'' '''
            8 │[0m
            9 │[0m one = """"one quote""""
           10 │[0m two = """""two quotes"""""
           11 │[0m one_space = """ "one quote" """
           12 │[0m two_space = """ ""two quotes"" """
           13 │[0m
           14 │[0m mismatch1 = """aaa'''bbb"""
           15 │[0m mismatch2 = '''aaa"""bbb'''
           16 │[0m
           17 │[0m # Three opening """, then one escaped ", then two "" (allowed), and then three
           18 │[0m # closing """
           19 │[0m escaped = """lol\""""""
           20 │[0m
           21 │[0m five-quotes = """
           22 │[0m Closing with five quotes
           23 │[0m """""
           24 │[0m four-quotes = """
           25 │[0m Closing with four quotes
           26 │[0m """"
    
         output from parser-cmd (PID 729975) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/nl
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729979):
            1 │[0m nl_mid = "val\nue"
            2 │[0m nl_end = """value\n"""
            3 │[0m
            4 │[0m lit_nl_end = '''value\n'''
            5 │[0m lit_nl_mid = 'val\nue'
            6 │[0m lit_nl_uni = 'val\ue'
    
         output from parser-cmd (PID 729979) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/quoted-unicode
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729981):
            1 │[0m
            2 │[0m escaped_string = "\u0000 \u0008 \u000c \U00000041 \u007f \u0080 \u00ff \ud7ff \ue000 \uffff \U00010000 \U0010ffff"
            3 │[0m not_escaped_string = '\u0000 \u0008 \u000c \U00000041 \u007f \u0080 \u00ff \ud7ff \ue000 \uffff \U00010000 \U0010ffff'
            4 │[0m
            5 │[0m basic_string = "~  ÿ ퟿  ￿ 𐀀 􏿿"
            6 │[0m literal_string = '~  ÿ ퟿  ￿ 𐀀 􏿿'
    
         output from parser-cmd (PID 729981) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/raw
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 730012):
            1 │[0m backspace = 'This string has a \b backspace character.'
            2 │[0m tab = 'This string has a \t tab character.'
            3 │[0m unescaped_tab = 'This string has an 	 unescaped tab character.'
            4 │[0m newline = 'This string has a \n new line character.'
            5 │[0m formfeed = 'This string has a \f form feed character.'
            6 │[0m carriage = 'This string has a \r carriage return character.'
            7 │[0m slash = 'This string has a \/ slash character.'
            8 │[0m backslash = 'This string has a \\ backslash character.'
    
         output from parser-cmd (PID 730012) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/raw-empty
         toml-decoder: toml: invalid integer "''"
     
         Exit 1
    
         input sent to parser-cmd (PID 729987):
            1 │[0m empty = ''
    
         output from parser-cmd (PID 729987) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "''"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/raw-multiline
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 729991):
            1 │[0m # Single ' should be allowed.
            2 │[0m oneline = '''This string has a ' quote character.'''
            3 │[0m
            4 │[0m # A newline immediately following the opening delimiter will be trimmed.
            5 │[0m firstnl = '''
            6 │[0m This string has a ' quote character.'''
            7 │[0m
            8 │[0m # All other whitespace and newline characters remain intact.
            9 │[0m multiline = '''
           10 │[0m This string
           11 │[0m has ' a quote character
           12 │[0m and more than
           13 │[0m one newline
           14 │[0m in it.'''
           15 │[0m
           16 │[0m # Tab character in literal string does not need to be escaped
           17 │[0m multiline_with_tab = '''First line
           18 │[0m 	 Followed by a tab'''
           19 │[0m
           20 │[0m this-str-has-apostrophes='''' there's one already
           21 │[0m '' two more
           22 │[0m '''''
    
         output from parser-cmd (PID 729991) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/simple
         toml-decoder: toml: invalid integer "\"You are not drinking enough whisky.\""
     
         Exit 1
    
         input sent to parser-cmd (PID 730014):
            1 │[0m answer = "You are not drinking enough whisky."
    
         output from parser-cmd (PID 730014) (stderr):
            1 │[0m toml-decoder: toml: invalid integer "\"You are not drinking enough whisky.\""
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/start-mb
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 730016):
            1 │[0m # Start first line with a multibyte character.
            2 │[0m #
            3 │[0m # https://github.com/marzer/tomlplusplus/issues/190
            4 │[0m s1 = "§"
            5 │[0m s2 = '§'
            6 │[0m s3 = """\
            7 │[0m §"""
            8 │[0m s4 = """
            9 │[0m §"""
           10 │[0m s5 = """§"""
           11 │[0m s6 = '''
           12 │[0m §'''
           13 │[0m s7 = '''§'''
    
         output from parser-cmd (PID 730016) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/unicode-escape
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 730015):
            1 │[0m delta-1 = "\u03B4"
            2 │[0m delta-2 = "\U000003B4"
            3 │[0m a       = "\u0061"
            4 │[0m b       = "\u0062"
            5 │[0m c       = "\U00000063"
            6 │[0m null-1  = "\u0000"
            7 │[0m null-2  = "\U00000000"
            8 │[0m
            9 │[0m ml-delta-1 = """\u03B4"""
           10 │[0m ml-delta-2 = """\U000003B4"""
           11 │[0m ml-a       = """\u0061"""
           12 │[0m ml-b       = """\u0062"""
           13 │[0m ml-c       = """\U00000063"""
           14 │[0m ml-null-1  = """\u0000"""
           15 │[0m ml-null-2  = """\U00000000"""
    
         output from parser-cmd (PID 730015) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/string/with-pound
         toml-decoder: toml: unsupported input: only a single assignment line is accepted
     
         Exit 1
    
         input sent to parser-cmd (PID 730022):
            1 │[0m pound = "We see no # comments here."
            2 │[0m poundcomment = "But there are # some comments here." # Did I # mess you up?
    
         output from parser-cmd (PID 730022) (stderr):
            1 │[0m toml-decoder: toml: unsupported input: only a single assignment line is accepted
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 784
      valid tests:   0 passed, 23 failed
    encoder tests: no encoder command given
    invalid tests:  77 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/string/**,invalid/string/**'], returncode=1, stdout='FAIL valid/string/basic-escape-01\n     toml-decoder: toml: unsupported input: only a single assignment line is accepted\n \n     Exit 1\n\n     input sent to parser-cmd (PID 729958):\n        1 │\x1b[0m # Escape "\n        2 │\x1b[0m test = "\\"one\\""\n\n     output from parser-cmd (… (+19453 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "e40720f2-467a-55c4-917e-3867c5d0270f.py", line 9, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1

## Post-build programmatic acceptance
- PASS: 1d886801-ed56-5638-a179-3f50c4c79897 (FEATURE-Boundaries.md)
  intent: Comments at end of file, with or without a trailing newline, and comments containing a tab or non-ASCII text leave the document value unchanged.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 3e02fbe2-6b25-500f-b1bf-b6ee0af722d6 (FEATURE-Boundaries.md)
  intent: A comment written directly after a basic string with no whitespace is accepted.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: b33fc030-1e02-51f5-a1ef-25ad957e0380 (FEATURE-Boundaries.md)
  intent: Disallowed control characters in a comment, a literal string, and a basic string are each rejected with failure status and empty stdout.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 71957baa-6b70-5a8c-ac8f-e6684d89e9dd (FEATURE-Boundaries.md)
  intent: Input bytes that are not valid UTF-8 are rejected, whether they appear in a value or in a comment.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    b'toml-decoder: toml: input is not valid UTF-8\n'
    b'toml-decoder: toml: input is not valid UTF-8\n'
- PASS: 5ebbb05c-2dd1-5715-8723-45981cf11c94 (FEATURE-Boundaries.md)
  intent: The comment, control-character, and encoding cases pass their governed slice of the authoritative conformance suite.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 833
      valid tests:   5 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  46 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
- PASS: b10c36cf-6464-5f50-83b0-4c25ac8c6447 (FEATURE-Keys.md)
  intent: The decoder accepts the valid key forms and rejects the invalid key forms in the key conformance groups this story owns.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 805
      valid tests:  18 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  61 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
- PASS: d1422844-bb97-5def-a700-1aaed1ff1245 (FEATURE-Datetimes.md)
  intent: The decoder accepts the valid offset, local, and time datetime forms and rejects the invalid datetime forms in the datetime conformance groups this story owns.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 805
      valid tests:   9 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  70 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
- PASS: 8be1d53a-3100-5a5d-8180-a90e21ba4ecd (FEATURE-Scalars.md)
  intent: The boolean tokens decode to tagged booleans that keep their written text.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 4cbaa2d5-f2ab-54dc-b529-3c66238be204 (FEATURE-Scalars.md)
  intent: Decimal, hexadecimal, octal, and binary integers decode to the base-10 value of the number they spell.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: e813dad2-f43f-5890-b119-1d849f77a66a (FEATURE-Scalars.md)
  intent: The largest and smallest signed 64-bit integers decode exactly.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 2128c665-d9b0-5124-a6c5-f01ee1218b02 (FEATURE-Scalars.md)
  intent: Decimal, exponent, underscore-grouped, and special floats decode to the binary64 value their text names.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 4a6582f6-6ceb-54c5-9b9d-a7d77e67e941 (FEATURE-Scalars.md)
  intent: Malformed booleans, integers, floats, and out-of-range integers are each rejected with failure status and empty stdout.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: daa208e2-4ab7-5469-bd9f-2d6d5e1e4298 (FEATURE-Scalars.md)
  intent: The boolean, integer, and float forms pass their governed slice of the authoritative conformance suite.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 774
      valid tests:  14 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  96 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
- PASS: 73915e0f-8ec1-5eb6-a3ae-7dc782c2fc45 (FEATURE-Strings.md)
  intent: A basic string decodes its compact and Unicode escape sequences to the characters they name.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: bbdf218b-9254-5cb0-a643-675616e5b8bc (FEATURE-Strings.md)
  intent: Unlisted escape sequences, non-scalar Unicode escapes, and newlines inside a literal string are each rejected with failure status and empty stdout.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 5a09e003-0a76-5dce-90a7-aa4cfa24d2c0 (FEATURE-Strings.md)
  intent: Multi-line basic strings trim the newline after the opening delimiter and apply line-ending backslashes.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: b5bf4593-3b10-56b7-97f9-ebab3e7776a7 (FEATURE-Strings.md)
  intent: Literal and multi-line literal strings keep backslashes exactly as written.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: e40720f2-467a-55c4-917e-3867c5d0270f (FEATURE-Strings.md)
  intent: The string forms pass their governed slice of the authoritative conformance suite.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 784
      valid tests:  23 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  77 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true

## Build summary
I'll start by inspecting the build directory and the staged sources.The existing decoder is a single-assignment stub. This block needs a real parser. Next I'll check the existing tests and whether the toml-test harness is installed.toml-test is installed. Before designing the parser, I'll check the harness version and the Decoder spec this block builds on.The existing parser is a stub that accepts one integer line. This block needs the full scalar, string, datetime, and key grammar, plus the comment and UTF-8 rules. I'll replace `internal/toml` with a real parser and keep the tagged types, `Decode` signature, and `TestTaggedEncoder` intact. First I'll read the files I'm about to change.I'll write the document-level parser in `toml.go`, keeping the tagged types unchanged.Next, the string forms, including escapes and multi-line trimming, in `strings.go`.Now the bare values: booleans, integers, and floats in `scalars.go`, and datetimes in `datetime.go`.The custom error type at the bottom of `datetime.go` is unnecessary, so I'll replace it with `errors.New`. Then I'll build and vet.All five scoped gates exit 0. The gofmt run rewrote two doc comments that contained quote pairs, so I'll reword those comments to avoid the mangled text.Next I'll update the stale rejection list in `toml_test.go`. Several inputs there were stub limits that this block now accepts, so they're no longer invalid. I'll remove only those cases and keep the rest.Now I'll add the behavior tests. They share two helpers that decode, read the tagged JSON back, and compare the parsed value. Rejections are checked through the returned error and nil table.One reject case I just wrote is wrong. A backslash followed by spaces and then a newline is a valid line-ending backslash under the TOML grammar, so that case belongs in the accept list. I'll replace it with a true invalid case, a backslash followed by a space and a letter.I made a mistake in that file. The "same text" case sits in the accept list with an empty expected value, and it belongs only in the reject list, where it already appears. I'll remove the accept entry and its stray comment.Now I'll run the full package test suite, the cmd tests, vet, and gofmt together.Everything passes on the first run. I'll confirm the tests actually executed, rather than trusting the summary line alone.All 208 tests ran and passed, and the package and cmd tests are green. Last, I'll run the two governed contract gates and confirm the decoder still honors the exit contract.The parser for this block is implemented, and every scoped conformance gate and the Go test suite pass.

**Gate results** (run with `sh sources/stage_test.sh '<pattern>'`, exit 0 each):
- strings: 23 valid and 77 invalid passed
- datetimes: 9 valid and 70 invalid passed
- keys: 18 valid and 61 invalid passed
- comments, control characters, and encoding: 5 valid and 46 invalid passed
- scalars: 14 valid and 96 invalid passed

**Other checks:** `go vet`, `gofmt -l`, and `go test -count=1 ./...` are clean, with 208 test cases run and passing. `stage_contract.sh architecture` and `stage_contract.sh decoder` both exit 0. I did not run the unscoped `full_test.sh`, because this block is scoped. I also did not run the Python acceptance criteria (`cli_runner`, `run_test`) directly. Their checks are covered by the equivalent gates and Go tests above.

**What changed**
- `internal/toml/toml.go`: replaced the single-integer stub with a document parser for key/value lines, dotted keys, comments, and UTF-8 validation. The tagged types and `Decode` signature are unchanged.
- `internal/toml/strings.go`: basic, multi-line basic, literal, and multi-line literal strings, with escapes, line-ending backslashes, and quote runs.
- `internal/toml/scalars.go`: booleans, integers in four bases with 64-bit range checks, and floats including `inf` and `nan`.
- `internal/toml/datetime.go`: the four datetime forms, millisecond truncation, and calendar and range validation.
- `internal/toml/toml_test.go`: removed 8 rejection cases that asserted stub limits, such as `a.b = 42`, `3.14`, and `# note`. The new grammar accepts them. `TestTaggedEncoder` is unchanged.
- New test files: `decode_test.go`, `strings_test.go`, `datetime_test.go`, `keys_test.go`, `lexical_test.go`, `scalars_test.go`.

**Choices I made** (for you to redirect if needed)
- **Whitespace before a line-ending backslash** is kept. Only whitespace after the backslash is trimmed. This matches the acceptance case `"first " + "second"`.
- **Lowercase `t` and `z`** are accepted in datetimes, following the TOML ABNF's case-insensitive strings. The suite passes, but no test asserts this directly.
- **Datetime output** normalizes the separator to `T` and the offset `z` to `Z`. Fractional digits are kept as written, truncated to three.
- **Float overflow**, such as `1e400`, is rejected as out of range. The suite does not appear to exercise this.
- **Scope limit:** table headers, arrays, and inline tables are still rejected. Those belong to the Tables story. When that story lands, the dotted-key code will need to track which tables were defined by headers, so that dotted keys cannot extend them.

**Side effect:** the tracked `toml-decoder` binary was rebuilt by the gate scripts, which is why it shows as modified.

RESULT: SUCCESS

FILES CHANGED:
- internal/toml/toml.go
- internal/toml/toml_test.go
- internal/toml/strings.go
- internal/toml/scalars.go
- internal/toml/datetime.go
- internal/toml/decode_test.go
- internal/toml/strings_test.go
- internal/toml/datetime_test.go
- internal/toml/keys_test.go
- internal/toml/lexical_test.go
- internal/toml/scalars_test.go

SUMMARY:
Implemented the TOML v1.0.0 key/value grammar in `internal/toml` for this block's five stories: string forms, datetimes, keys, comments and control characters with UTF-8 validation, and scalars. Five scoped conformance gates pass with exit 0, the Go tests pass (208 cases), and vet, gofmt, and both contract gates are clean. Tables, arrays, and inline tables remain unsupported and are rejected.

<blueprint-decisions>
[{"spec":"FEATURE-Strings.md","severity":"Low","subject":"Whitespace before a line-ending backslash","decision":"Only whitespace after the backslash, up to the newline, is trimmed. The whitespace before the backslash is kept, which matches the acceptance case expecting 'first second'. Is that acceptable?"},{"spec":"FEATURE-Datetimes.md","severity":"Low","subject":"Datetime separator and offset case","decision":"Lowercase t and z are accepted as the T separator and Z offset, following the TOML ABNF's case-insensitive strings, and are normalized to T and Z in the output. Is that acceptable?"},{"spec":"FEATURE-Scalars.md","severity":"Low","subject":"Float overflow","decision":"Floats whose magnitude exceeds binary64 range (for example 1e400) are rejected as out of range rather than encoded as inf. Is that acceptable?"}]
</blueprint-decisions>
