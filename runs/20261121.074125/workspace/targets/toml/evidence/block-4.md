# Evidence: Block 4 · Service (block-4)

- block type: block
- date: 2026-11-21
- resulting state: closed/verified
- story points (combined assembled cost): 6355
- execution id: 20261121.075658.492Z-3a93f2c3

## Stories built
- Standard tables, implicit table creation, redefinition errors, and arrays of tables. (parser-tables) [story]

## Stacked context
- stack: go_compact.md (SP 3479)
- compass: COMPASS.md (SP 970)
- implements: FEATURE-Tables.md (SP 1266)
- context: ARCHITECTURE_compact.md (SP 245)

## Build directory changes
- internal/toml/tables.go
- internal/toml/tables_test.go
- internal/toml/toml.go
- toml-decoder

## Pre-build acceptance observation
- RED: 4c2feb9d-8b86-5e7c-964d-8b82d95da843 (FEATURE-Tables.md)
  intent: The decoder accepts the valid table forms and rejects the invalid table and array-of-tables redefinitions in the table conformance groups this story owns.
  return code: 1
  stdout:
    FAIL valid/key/alphanum
         toml-decoder: toml: line 10: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741749):
            1 │[0m alpha = "a"
            2 │[0m 123 = "num"
            3 │[0m 000111 = "leading"
            4 │[0m 10e3 = "false float"
            5 │[0m one1two2 = "mixed"
            6 │[0m with-dash = "dashed"
            7 │[0m under_score = "___"
            8 │[0m 34-11 = 23
            9 │[0m
           10 │[0m [2018_10]
           11 │[0m 001 = 1
           12 │[0m
           13 │[0m [a-a-a]
           14 │[0m _ = false
    
         output from parser-cmd (PID 741749) (stderr):
            1 │[0m toml-decoder: toml: line 10: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/case-sensitive
         toml-decoder: toml: line 3: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741741):
            1 │[0m sectioN = "NN"
            2 │[0m
            3 │[0m [section]
            4 │[0m name = "lower"
            5 │[0m NAME = "upper"
            6 │[0m Name = "capitalized"
            7 │[0m
            8 │[0m [Section]
            9 │[0m name = "different section!!"
           10 │[0m "μ" = "greek small letter mu"
           11 │[0m "Μ" = "greek capital letter MU"
           12 │[0m M = "latin letter M"
    
         output from parser-cmd (PID 741741) (stderr):
            1 │[0m toml-decoder: toml: line 3: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/dotted-03
         toml-decoder: toml: line 3: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741727):
            1 │[0m top.key = 1
            2 │[0m
            3 │[0m [tbl]
            4 │[0m a.b.c = 42.666
            5 │[0m
            6 │[0m [a.few.dots]
            7 │[0m polka.dot = "again?"
            8 │[0m polka.dance-with = "Dot"
    
         output from parser-cmd (PID 741727) (stderr):
            1 │[0m toml-decoder: toml: line 3: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/dotted-04
         toml-decoder: toml: line 3: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741726):
            1 │[0m top.key = 1
            2 │[0m
            3 │[0m [[arr]]
            4 │[0m a.b.c=1
            5 │[0m a.b.d=2
            6 │[0m
            7 │[0m [[arr]]
            8 │[0m a.b.c=3
            9 │[0m a.b.d=4
    
         output from parser-cmd (PID 741726) (stderr):
            1 │[0m toml-decoder: toml: line 3: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/dotted-empty
         toml-decoder: toml: line 3: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741760):
            1 │[0m ''.x = "empty.x"
            2 │[0m x."" = "x.empty"
            3 │[0m [a]
            4 │[0m "".'' = "empty.empty"
    
         output from parser-cmd (PID 741760) (stderr):
            1 │[0m toml-decoder: toml: line 3: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/escapes
         toml-decoder: toml: line 6: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741769):
            1 │[0m "\n" = "newline"
            2 │[0m "\b" = "bell"
            3 │[0m "\u00c0" = "latin capital letter A with grave"
            4 │[0m "\"" = "just a quote"
            5 │[0m
            6 │[0m ["backsp\b\b"]
            7 │[0m
            8 │[0m ["\"quoted\""]
            9 │[0m quote = true
           10 │[0m
           11 │[0m ["a.b"."\u00c0"]
    
         output from parser-cmd (PID 741769) (stderr):
            1 │[0m toml-decoder: toml: line 6: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/like-date
         toml-decoder: toml: line 18: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741798):
            1 │[0m # '-' is a valid character in keys: make a key that looks like a date.
            2 │[0m 2001-02-03   = 1
            3 │[0m "2001-02-04" = 2
            4 │[0m '2001-02-05' = 3
            5 │[0m
            6 │[0m # Also include datetime and time for good measure; these need to be quoted as
            7 │[0m # ':' isn't a valid bare key.
            8 │[0m "2001-02-06T15:16:17+01:00" = 4
            9 │[0m "2001-02-07T15:16:17"       = 5
           10 │[0m "15:16:17"                  = 6
           11 │[0m
           12 │[0m # Dotted keys
           13 │[0m a.2001-02-08 = 7
           14 │[0m a.2001-02-09.2001-02-10 = 8
           15 │[0m 2001-02-11.a.2001-02-12 = 9
           16 │[0m
           17 │[0m # Table names
           18 │[0m [2002-01-02]
           19 │[0m k = 10
           20 │[0m
           21 │[0m [2002-01-02.2024-01-03]
           22 │[0m k = 11
           23 │[0m
           24 │[0m [[2002-01-04]]
           25 │[0m k = 12
    
         output from parser-cmd (PID 741798) (stderr):
            1 │[0m toml-decoder: toml: line 18: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/quoted-dots
         toml-decoder: toml: line 4: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741725):
            1 │[0m plain = 1
            2 │[0m "with.dot" = 2
            3 │[0m
            4 │[0m [plain_table]
            5 │[0m plain = 3
            6 │[0m "with.dot" = 4
            7 │[0m
            8 │[0m [table.withdot]
            9 │[0m plain = 5
           10 │[0m "key.with.dots" = 6
           11 │[0m "escaped\u002edot" = 7
    
         output from parser-cmd (PID 741725) (stderr):
            1 │[0m toml-decoder: toml: line 4: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/space
         toml-decoder: toml: line 6: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741744):
            1 │[0m # Keep whitespace inside quotes keys at all positions.
            2 │[0m "a b"   = 1
            3 │[0m " c d " = 2
            4 │[0m "  much 		  whitespace  	\n  \r\n  " = 3
            5 │[0m
            6 │[0m [ " tbl " ]
            7 │[0m "\ttab\ttab\t" = "tab"
    
         output from parser-cmd (PID 741744) (stderr):
            1 │[0m toml-decoder: toml: line 6: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-empty
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741746):
            1 │[0m [[a]]
    
         output from parser-cmd (PID 741746) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-empty-name
         toml-decoder: toml: line 3: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741745):
            1 │[0m # Silly thing to do, but valid.
            2 │[0m
            3 │[0m [['']]
            4 │[0m a = 1
            5 │[0m [['']]
            6 │[0m a = 2
    
         output from parser-cmd (PID 741745) (stderr):
            1 │[0m toml-decoder: toml: line 3: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-implicit
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741776):
            1 │[0m [[albums.songs]]
            2 │[0m name = "Glory Days"
    
         output from parser-cmd (PID 741776) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-implicit-and-explicit-after
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741775):
            1 │[0m [[a.b]]
            2 │[0m x = 1
            3 │[0m
            4 │[0m [a]
            5 │[0m y = 2
    
         output from parser-cmd (PID 741775) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-many
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741781):
            1 │[0m [[people]]
            2 │[0m first_name = "Bruce"
            3 │[0m last_name = "Springsteen"
            4 │[0m
            5 │[0m [[people]]
            6 │[0m first_name = "Eric"
            7 │[0m last_name = "Clapton"
            8 │[0m
            9 │[0m [[people]]
           10 │[0m first_name = "Bob"
           11 │[0m last_name = "Seger"
    
         output from parser-cmd (PID 741781) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-nest
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741783):
            1 │[0m [[albums]]
            2 │[0m name = "Born to Run"
            3 │[0m
            4 │[0m   [[albums.songs]]
            5 │[0m   name = "Jungleland"
            6 │[0m
            7 │[0m   [[albums.songs]]
            8 │[0m   name = "Meeting Across the River"
            9 │[0m
           10 │[0m [[albums]]
           11 │[0m name = "Born in the USA"
           12 │[0m
           13 │[0m   [[albums.songs]]
           14 │[0m   name = "Glory Days"
           15 │[0m
           16 │[0m   [[albums.songs]]
           17 │[0m   name = "Dancing in the Dark"
    
         output from parser-cmd (PID 741783) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-one
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741786):
            1 │[0m [[people]]
            2 │[0m first_name = "Bruce"
            3 │[0m last_name = "Springsteen"
    
         output from parser-cmd (PID 741786) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-table-array
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741800):
            1 │[0m [[a]]
            2 │[0m     [[a.b]]
            3 │[0m         [a.b.c]
            4 │[0m             d = "val0"
            5 │[0m     [[a.b]]
            6 │[0m         [a.b.c]
            7 │[0m             d = "val1"
    
         output from parser-cmd (PID 741800) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/array-within-dotted
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741801):
            1 │[0m [fruit]
            2 │[0m apple.color = "red"
            3 │[0m
            4 │[0m [[fruit.apple.seeds]]
            5 │[0m size = 2
    
         output from parser-cmd (PID 741801) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/empty
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741823):
            1 │[0m [a]
    
         output from parser-cmd (PID 741823) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/empty-name
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741822):
            1 │[0m ['']
            2 │[0m x = 1
            3 │[0m
            4 │[0m ["".a]
            5 │[0m x = 2
            6 │[0m
            7 │[0m [a.'']
            8 │[0m x = 3
    
         output from parser-cmd (PID 741822) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/keyword
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741825):
            1 │[0m [true]
            2 │[0m
            3 │[0m [false]
            4 │[0m
            5 │[0m [inf]
            6 │[0m
            7 │[0m [nan]
    
         output from parser-cmd (PID 741825) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/keyword-with-values
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741824):
            1 │[0m [true]
            2 │[0m k = 1
            3 │[0m
            4 │[0m [false]
            5 │[0m k = 2
            6 │[0m
            7 │[0m [inf]
            8 │[0m k = 3
            9 │[0m
           10 │[0m [nan]
           11 │[0m k = 4
    
         output from parser-cmd (PID 741824) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/names
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741827):
            1 │[0m [a.b.c]
            2 │[0m [a."b.c"]
            3 │[0m [a.'d.e']
            4 │[0m [a.' x ']
            5 │[0m [ d.e.f ]
            6 │[0m [ g . h . i ]
            7 │[0m [ j . "ʞ" . 'l' ]
            8 │[0m
            9 │[0m [x.1.2]
    
         output from parser-cmd (PID 741827) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/names-with-values
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741826):
            1 │[0m [a.b.c]
            2 │[0m key = 1
            3 │[0m
            4 │[0m [a."b.c"]
            5 │[0m key = 2
            6 │[0m
            7 │[0m [a.'d.e']
            8 │[0m key = 3
            9 │[0m
           10 │[0m [a.' x ']
           11 │[0m key = 4
           12 │[0m
           13 │[0m [ d.e.f ]
           14 │[0m key = 5
           15 │[0m
           16 │[0m [ g . h . i ]
           17 │[0m key = 6
           18 │[0m
           19 │[0m [ j . "ʞ" . 'l' ]
           20 │[0m key = 7
           21 │[0m
           22 │[0m [x.1.2]
           23 │[0m key = 8
    
         output from parser-cmd (PID 741826) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/no-eol
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741841):
            1 │[0m [table]
    
         output from parser-cmd (PID 741841) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/sub
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741853):
            1 │[0m [a]
            2 │[0m key = 1
            3 │[0m
            4 │[0m # a.extend is a key inside the "a" table.
            5 │[0m [a.extend]
            6 │[0m key = 2
            7 │[0m
            8 │[0m [a.extend.more]
            9 │[0m key = 3
    
         output from parser-cmd (PID 741853) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/sub-empty
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741843):
            1 │[0m [a]
            2 │[0m [a.b]
    
         output from parser-cmd (PID 741843) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/whitespace
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741857):
            1 │[0m ["valid key"]
    
         output from parser-cmd (PID 741857) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/with-literal-string
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741860):
            1 │[0m ['a']
            2 │[0m [a.'"b"']
            3 │[0m [a.'"b"'.c]
            4 │[0m answer = 42
    
         output from parser-cmd (PID 741860) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/with-pound
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741863):
            1 │[0m ["key#group"]
            2 │[0m answer = 42
    
         output from parser-cmd (PID 741863) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/with-single-quotes
         toml-decoder: toml: line 1: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741864):
            1 │[0m ['a']
            2 │[0m [a.'b']
            3 │[0m [a.'b'.c]
            4 │[0m answer = 42
    
         output from parser-cmd (PID 741864) (stderr):
            1 │[0m toml-decoder: toml: line 1: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/without-super
         toml-decoder: toml: line 4: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741885):
            1 │[0m # [x] you
            2 │[0m # [x.y] don't
            3 │[0m # [x.y.z] need these
            4 │[0m [x.y.z.w] # for this to work
            5 │[0m [x] # defining a super-table afterwards is ok
    
         output from parser-cmd (PID 741885) (stderr):
            1 │[0m toml-decoder: toml: line 4: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/table/without-super-with-values
         toml-decoder: toml: line 4: expected a key
     
         Exit 1
    
         input sent to parser-cmd (PID 741870):
            1 │[0m # [x] you
            2 │[0m # [x.y] don't
            3 │[0m # [x.y.z] need these
            4 │[0m [x.y.z.w] # for this to work
            5 │[0m a = 1
            6 │[0m b = 2
            7 │[0m [x] # defining a super-table afterwards is ok
            8 │[0m c = 3
            9 │[0m d = 4
    
         output from parser-cmd (PID 741870) (stderr):
            1 │[0m toml-decoder: toml: line 4: expected a key
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 789
      valid tests:   0 passed, 33 failed
    encoder tests: no encoder command given
    invalid tests:  62 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/table/**,valid/key/dotted-03,valid/key/space,valid/key/escapes,valid/key/dotted-empty,valid/key/dotted-04,valid/key/alphanum,valid/key/case-sensitive,valid/key/like-date,valid/key/quoted-dots,invalid/table/**'], returncode=1, stdout='FAIL valid/key/alphanum\n     toml-decoder: toml: line 10: expected a key\n \n     Exit 1\n\n     input s… (+19934 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "4c2feb9d-8b86-5e7c-964d-8b82d95da843.py", line 10, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1

## Post-build programmatic acceptance
- PASS: 4c2feb9d-8b86-5e7c-964d-8b82d95da843 (FEATURE-Tables.md)
  intent: The decoder accepts the valid table forms and rejects the invalid table and array-of-tables redefinitions in the table conformance groups this story owns.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 789
      valid tests:  33 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  62 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true

## Build summary
I'll start by inspecting the build directory and the staged sources.The sources are in place. Next I'll read the existing parser code to see what's already built.The decoder currently rejects table headers and handles only key/value pairs at the root. I need to see how values and arrays are parsed before extending it.The parser handles key/value pairs and dotted keys but has no table headers, arrays, or inline arrays. Before designing changes, I'll run the gate to get a baseline and check the harness version.Baseline: all 33 valid cases fail and all 62 invalid cases pass. Let me look at a few failure details to see what the valid cases need.The valid key cases fail because they contain table headers, so the main work is header parsing plus the table/array-of-tables rules. Before editing, I'll check which existing tests touch the parser internals I'm about to change.Existing tests don't reach `insert`, so I can change its internals safely. My plan:

- Keep `Table`/`Array`/`Scalar` as the public tagged model.
- Build an internal node tree during parsing that records how each table came to exist: by header, implicitly as a super-table, or by dotted keys. That is what the redefinition rules need.
- Add header parsing (`[table]` and `[[array]]`) and convert the node tree to the public model at the end.

I'll start with the new node model and table logic in `tables.go`.Next I'll update `Decode` and `parseKeyValue` in `toml.go`, add header parsing, and remove the old `insert`, which now lives in `tables.go`.Now I'll build, vet, and run the Go tests plus the table gate.The gate passes (33/33 valid, 62/62 invalid) and `go vet`, `gofmt`, and the existing Go tests are clean. Next I'll add Go tests beside the code for the behaviors the story covers, including the rejection cases.I'll fix one mislabeled test name, then run the new tests along with the full package.All green on the first run. To make sure the new tests actually executed rather than passing vacuously, I'll count their results and confirm the gate still passes with the final code.The gate is green and the Go suite passes, so I'm reporting success. Nothing was committed.

Table headers and arrays of tables are now parsed in `internal/toml`. The table gate passes: 33/33 valid and 62/62 invalid. Before this change, all 33 valid cases failed.

**What changed**
- `internal/toml/tables.go` (new): an internal node tree that records how each table came to exist: by header, as an implicit super-table, or by dotted keys. The redefinition rules depend on that origin. The tree is converted to the public `Table`/`Array`/`Scalar` model at the end, so the JSON encoding is unchanged.
- `internal/toml/toml.go`: `Decode` now tracks the current table and handles `[table]` and `[[array]]` headers, with whitespace and quoted parts. `insert` moved into `tables.go` and works on the node tree.
- `internal/toml/tables_test.go` (new): 61 subtests covering valid table and array forms and their rejections. Each one decodes, reads the JSON back, and compares the structure.

**Decisions I made**
- Dotted keys may not extend an implicit super-table created by an earlier header. For example, `[a.b.c]` then `[a]` then `b.x = 1` is rejected. This follows the TOML 1.0 wording that dotted keys only extend tables "not previously created". The spec only named header-defined tables, so this is a stricter reading.
- Static-array rejection is not exercised. Inline arrays are still unparsed, so `a = []` fails earlier as an error. The rule's cases pass vacuously in the gate and will need real tests once inline arrays land.

**Checks run**
- `sh sources/stage_test.sh '<parser-tables pattern>'`: exit 0, 33 valid passed, 62 invalid passed.
- `gofmt -l .`: no output. `go vet ./...`: clean.
- `go test -count=1 -race ./...`: both packages ok. 61 of the new subtests reported PASS and none FAIL.
- I did not run `full_test.sh` or other suite slices, since this story's scope is scoped.

`toml-decoder` shows as modified because the gate rebuilds the binary. That was already the case at the start of the session.

<blueprint-decisions>
[{"spec":"FEATURE-Tables.md","severity":"Low","subject":"Dotted keys extending an implicit super-table","decision":"The spec says dotted keys may not redefine a header-defined table. I also reject dotted keys that extend a table created implicitly by an earlier header, e.g. [a.b.c] then [a] then b.x = 1. This follows TOML 1.0's rule that dotted keys only define tables not previously created. Is that acceptable, or should implicit super-tables stay extendable?"}]
</blueprint-decisions>

RESULT: SUCCESS

FILES CHANGED:
- internal/toml/toml.go
- internal/toml/tables.go
- internal/toml/tables_test.go

SUMMARY:
Implemented standard `[table]` headers, implicit super-table creation, redefinition errors, and `[[array]]` headers in `internal/toml`. The parser builds an internal node tree that tracks each table's origin (header, implicit, or dotted), then converts it to the public tagged model. Gate `sh sources/stage_test.sh` on the parser-tables pattern exits 0 (33/33 valid, 62/62 invalid). `go vet`, `gofmt`, and `go test -race ./...` pass. Static-array rejection is untested because inline arrays are not yet parsed.

BLOCKERS:
- None for this story. Inline array values are not yet supported, so the static-array rejection rule cannot be exercised until that story lands.
