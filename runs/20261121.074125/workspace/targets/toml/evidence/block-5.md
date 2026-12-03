# Evidence: Block 5 · Service (block-5)

- block type: block
- date: 2026-11-21
- resulting state: closed/verified
- story points (combined assembled cost): 6105
- execution id: 20261121.075941.149Z-92f015e1

## Stories built
- Arrays, inline tables, and inline-table closure. (parser-arrays-inline) [story]

## Stacked context
- stack: go_compact.md (SP 3479)
- compass: COMPASS.md (SP 970)
- implements: FEATURE-Containers.md (SP 1138)
- context: ARCHITECTURE_compact.md (SP 245)

## Build directory changes
- internal/toml/containers.go
- internal/toml/containers_test.go
- internal/toml/scalars.go
- internal/toml/toml.go
- toml-decoder

## Pre-build acceptance observation
- RED: 888cad6f-8c04-5230-b7a7-1107a0ce4419 (FEATURE-Containers.md)
  intent: The decoder accepts the valid array, inline-table, and comment-placement forms and rejects the invalid array and inline-table forms in the container conformance groups this story owns.
  return code: 1
  stdout:
    FAIL valid/array/array
         toml-decoder: toml: line 1: invalid value "[1,"
     
         Exit 1
    
         input sent to parser-cmd (PID 747699):
            1 │[0m ints = [1, 2, 3, ]
            2 │[0m floats = [1.1, 2.1, 3.1]
            3 │[0m strings = ["a", "b", "c"]
            4 │[0m dates = [
            5 │[0m 	1987-07-05T17:45:00Z,
            6 │[0m 	1979-05-27T07:32:00,
            7 │[0m 	2006-06-01,
            8 │[0m 	11:00:00,
            9 │[0m ]
           10 │[0m comments = [
           11 │[0m          1,
           12 │[0m          2, #this is ok
           13 │[0m ]
    
         output from parser-cmd (PID 747699) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[1,"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/bool
         toml-decoder: toml: line 1: invalid value "[true,"
     
         Exit 1
    
         input sent to parser-cmd (PID 747704):
            1 │[0m a = [true, false]
    
         output from parser-cmd (PID 747704) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[true,"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/empty
         toml-decoder: toml: line 1: invalid value "[[[[[]]]]]"
     
         Exit 1
    
         input sent to parser-cmd (PID 747707):
            1 │[0m thevoid = [[[[[]]]]]
    
         output from parser-cmd (PID 747707) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[[[[[]]]]]"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/hetergeneous
         toml-decoder: toml: line 1: invalid value "[[1,"
     
         Exit 1
    
         input sent to parser-cmd (PID 747702):
            1 │[0m mixed = [[1, 2], ["a", "b"], [1.1, 2.1]]
    
         output from parser-cmd (PID 747702) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[[1,"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/mixed-int-array
         toml-decoder: toml: line 1: invalid value "[1,"
     
         Exit 1
    
         input sent to parser-cmd (PID 747700):
            1 │[0m arrays-and-ints =  [1, ["Arrays are not integers."]]
    
         output from parser-cmd (PID 747700) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[1,"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/mixed-int-float
         toml-decoder: toml: line 1: invalid value "[1,"
     
         Exit 1
    
         input sent to parser-cmd (PID 747884):
            1 │[0m ints-and-floats = [1, 1.1]
    
         output from parser-cmd (PID 747884) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[1,"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/mixed-int-string
         toml-decoder: toml: line 1: invalid value "[\"hi\","
     
         Exit 1
    
         input sent to parser-cmd (PID 747698):
            1 │[0m strings-and-ints = ["hi", 42]
    
         output from parser-cmd (PID 747698) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[\"hi\","
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/mixed-string-table
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747734):
            1 │[0m contributors = [
            2 │[0m   "Foo Bar <foo@example.com>",
            3 │[0m   { name = "Baz Qux", email = "bazqux@example.com", url = "https://example.com/bazqux" }
            4 │[0m ]
            5 │[0m
            6 │[0m # Start with a table as the first element. This tests a case that some libraries
            7 │[0m # might have where they will check if the first entry is a table/map/hash/assoc
            8 │[0m # array and then encode it as a table array. This was a reasonable thing to do
            9 │[0m # before TOML 1.0 since arrays could only contain one type, but now it's no
           10 │[0m # longer.
           11 │[0m mixed = [{k="a"}, "b", 1]
    
         output from parser-cmd (PID 747734) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/nested
         toml-decoder: toml: line 1: invalid value "[[\"a\"],"
     
         Exit 1
    
         input sent to parser-cmd (PID 747737):
            1 │[0m nest = [["a"], ["b"]]
    
         output from parser-cmd (PID 747737) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[[\"a\"],"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/nested-double
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747735):
            1 │[0m nest = [
            2 │[0m 	[
            3 │[0m 		["a"],
            4 │[0m 		[1, 2, [3]]
            5 │[0m 	]
            6 │[0m ]
    
         output from parser-cmd (PID 747735) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/nested-inline-table
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747736):
            1 │[0m a = [ { b = {} } ]
    
         output from parser-cmd (PID 747736) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/nospaces
         toml-decoder: toml: line 1: invalid value "[1,2,3]"
     
         Exit 1
    
         input sent to parser-cmd (PID 747756):
            1 │[0m ints = [1,2,3]
    
         output from parser-cmd (PID 747756) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[1,2,3]"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/string-quote-comma-01
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747759):
            1 │[0m title = [
            2 │[0m "Client: \"XXXX\", Job: XXXX",
            3 │[0m "Code: XXXX"
            4 │[0m ]
    
         output from parser-cmd (PID 747759) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/string-quote-comma-02
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747760):
            1 │[0m title = [ " \", ",]
    
         output from parser-cmd (PID 747760) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/string-with-comma-01
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747765):
            1 │[0m title = [
            2 │[0m "Client: XXXX, Job: XXXX",
            3 │[0m "Code: XXXX"
            4 │[0m ]
    
         output from parser-cmd (PID 747765) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/string-with-comma-02
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747769):
            1 │[0m title = [
            2 │[0m """Client: XXXX,
            3 │[0m Job: XXXX""",
            4 │[0m "Code: XXXX"
            5 │[0m ]
    
         output from parser-cmd (PID 747769) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/strings
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747777):
            1 │[0m string_array = [ "all", 'strings', """are the same""", '''type''']
    
         output from parser-cmd (PID 747777) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/table-array-string-backslash
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747788):
            1 │[0m foo = [ { bar="\"{{baz}}\""} ]
    
         output from parser-cmd (PID 747788) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/array/trailing-comma
         toml-decoder: toml: line 1: invalid value "[1,]"
     
         Exit 1
    
         input sent to parser-cmd (PID 747789):
            1 │[0m arr-1 = [1,]
            2 │[0m
            3 │[0m arr-2 = [2,3,]
            4 │[0m
            5 │[0m arr-3 = [4,
            6 │[0m ]
            7 │[0m
            8 │[0m arr-4 = [
            9 │[0m 	5,
           10 │[0m 	6,
           11 │[0m ]
    
         output from parser-cmd (PID 747789) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[1,]"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/comment/everywhere
         toml-decoder: toml: line 11: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747792):
            1 │[0m # Top comment.
            2 │[0m   # Top comment.
            3 │[0m # Top comment.
            4 │[0m
            5 │[0m # [no-extraneous-groups-please]
            6 │[0m
            7 │[0m [group] # Comment
            8 │[0m answer = 42 # Comment
            9 │[0m # no-extraneous-keys-please = 999
           10 │[0m # Inbetween comment.
           11 │[0m more = [ # Comment
           12 │[0m   # What about multiple # comments?
           13 │[0m   # Can you handle it?
           14 │[0m   #
           15 │[0m           # Evil.
           16 │[0m # Evil.
           17 │[0m   42, 42, # Comments within arrays are fun.
           18 │[0m   # What about multiple # comments?
           19 │[0m   # Can you handle it?
           20 │[0m   #
           21 │[0m           # Evil.
           22 │[0m # Evil.
           23 │[0m # ] Did I fool you?
           24 │[0m ] # Hopefully not.
           25 │[0m
           26 │[0m # Make sure the space between the datetime and "#" isn't lexed.
           27 │[0m dt = 1979-05-27T07:32:12-07:00  # c
           28 │[0m d = 1979-05-27 # Comment
           29 │[0m
           30 │[0m [[aot]] # Comment
           31 │[0m k = 98 # Comment
           32 │[0m [[aot]]# Comment
           33 │[0m k = 99# Comment
    
         output from parser-cmd (PID 747792) (stderr):
            1 │[0m toml-decoder: toml: line 11: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/comment/tricky
         toml-decoder: toml: line 20: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747793):
            1 │[0m [section]#attached comment
            2 │[0m #[notsection]
            3 │[0m one = "11"#cmt
            4 │[0m two = "22#"
            5 │[0m three = '#'
            6 │[0m
            7 │[0m four = """# no comment
            8 │[0m # nor this
            9 │[0m #also not comment"""#is_comment
           10 │[0m
           11 │[0m five = 5.5#66
           12 │[0m six = 6#7
           13 │[0m 8 = "eight"
           14 │[0m #nine = 99
           15 │[0m ten = 10e2#1
           16 │[0m eleven = 1.11e1#23
           17 │[0m
           18 │[0m ["hash#tag"]
           19 │[0m "#!" = "hash bang"
           20 │[0m arr3 = [ "#", '#', """###""" ]
           21 │[0m arr4 = [ 1,# 9, 9,
           22 │[0m 2#,9
           23 │[0m ,#9
           24 │[0m 3#]
           25 │[0m ,4]
           26 │[0m arr5 = [[[[#["#"],
           27 │[0m ["#"]]]]#]
           28 │[0m ]
           29 │[0m tbl1 = { "#" = '}#'}#}}
    
         output from parser-cmd (PID 747793) (stderr):
            1 │[0m toml-decoder: toml: line 20: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/array-01
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747794):
            1 │[0m arr = [ {'a'= 1}, {'a'= 2} ]
            2 │[0m
            3 │[0m people = [{first_name = "Bruce", last_name = "Springsteen"},
            4 │[0m           {first_name = "Eric", last_name = "Clapton"},
            5 │[0m           {first_name = "Bob", last_name = "Seger"}]
    
         output from parser-cmd (PID 747794) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/array-02
         toml-decoder: toml: line 4: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747805):
            1 │[0m # "No newlines are allowed between the curly braces unless they are valid within
            2 │[0m # a value"
            3 │[0m
            4 │[0m a = { a = [
            5 │[0m ]}
    
         output from parser-cmd (PID 747805) (stderr):
            1 │[0m toml-decoder: toml: line 4: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/array-03
         toml-decoder: toml: line 1: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747815):
            1 │[0m b = { a = [
            2 │[0m 		1,
            3 │[0m 		2,
            4 │[0m 	], b = [
            5 │[0m 		3,
            6 │[0m 		4,
            7 │[0m 	]}
    
         output from parser-cmd (PID 747815) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/bool
         toml-decoder: toml: line 1: invalid value "{a"
     
         Exit 1
    
         input sent to parser-cmd (PID 747821):
            1 │[0m a = {a = true, b = false}
    
         output from parser-cmd (PID 747821) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{a"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/empty
         toml-decoder: toml: line 1: invalid value "{}"
     
         Exit 1
    
         input sent to parser-cmd (PID 747822):
            1 │[0m empty1 = {}
            2 │[0m empty2 = { }
            3 │[0m empty_in_array = [ { not_empty = 1 }, {} ]
            4 │[0m empty_in_array2 = [{},{not_empty=1}]
            5 │[0m many_empty = [{},{},{}]
            6 │[0m nested_empty = {"empty"={}}
            7 │[0m with_cmt ={            }#nothing here
    
         output from parser-cmd (PID 747822) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{}"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/end-in-bool
         toml-decoder: toml: line 1: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747824):
            1 │[0m black = { python=">3.6", version=">=18.9b0", allow_prereleases=true }
    
         output from parser-cmd (PID 747824) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/inline-table
         toml-decoder: toml: line 1: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747827):
            1 │[0m name        = { first = "Tom", last = "Preston-Werner" }
            2 │[0m point       = { x = 1, y = 2 }
            3 │[0m simple      = { a = 1 }
            4 │[0m str-key     = { "a" = 1 }
            5 │[0m table-array = [{ "a" = 1 }, { "b" = 2 }]
    
         output from parser-cmd (PID 747827) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-01
         toml-decoder: toml: line 1: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747832):
            1 │[0m a = {   a.b  =  1   }
            2 │[0m b = {   "a"."b"  =  1   }
            3 │[0m c = {   a   .   b  =  1   }
            4 │[0m d = {   'a'   .   "b"  =  1   }
            5 │[0m e = {a.b=1}
    
         output from parser-cmd (PID 747832) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-02
         toml-decoder: toml: line 1: invalid value "{a.b.c"
     
         Exit 1
    
         input sent to parser-cmd (PID 747841):
            1 │[0m many.dots.here.dot.dot.dot = {a.b.c = 1, a.b.d = 2}
    
         output from parser-cmd (PID 747841) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{a.b.c"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-03
         toml-decoder: toml: line 2: invalid value "{d.e=1}"
     
         Exit 1
    
         input sent to parser-cmd (PID 747850):
            1 │[0m [tbl]
            2 │[0m a.b.c = {d.e=1}
            3 │[0m
            4 │[0m [tbl.x]
            5 │[0m a.b.c = {d.e=1}
    
         output from parser-cmd (PID 747850) (stderr):
            1 │[0m toml-decoder: toml: line 2: invalid value "{d.e=1}"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-04
         toml-decoder: toml: line 2: invalid value "{a.b=1}"
     
         Exit 1
    
         input sent to parser-cmd (PID 747851):
            1 │[0m [[arr]]
            2 │[0m t = {a.b=1}
            3 │[0m T = {a.b=1}
            4 │[0m
            5 │[0m [[arr]]
            6 │[0m t = {a.b=2}
            7 │[0m T = {a.b=2}
    
         output from parser-cmd (PID 747851) (stderr):
            1 │[0m toml-decoder: toml: line 2: invalid value "{a.b=1}"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-05
         toml-decoder: toml: line 1: invalid value "[{a.b"
     
         Exit 1
    
         input sent to parser-cmd (PID 747855):
            1 │[0m arr-1 = [{a.b = 1}]
            2 │[0m arr-2 = ["str", {a.b = 1}]
            3 │[0m
            4 │[0m arr-3 = [{a.b = 1}, {a.b = 2}]
            5 │[0m arr-4 = ["str", {a.b = 1}, {a.b = 2}]
    
         output from parser-cmd (PID 747855) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "[{a.b"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-06
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747857):
            1 │[0m top.dot.dot = [
            2 │[0m 	{dot.dot.dot = 1},
            3 │[0m 	{dot.dot.dot = 2},
            4 │[0m ]
    
         output from parser-cmd (PID 747857) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/key-dotted-07
         toml-decoder: toml: line 1: invalid value "["
     
         Exit 1
    
         input sent to parser-cmd (PID 747861):
            1 │[0m arr = [
            2 │[0m 	{a.b = [{c.d = 1}]}
            3 │[0m ]
    
         output from parser-cmd (PID 747861) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "["
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/multiline
         toml-decoder: toml: line 1: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747871):
            1 │[0m tbl_multiline = { a = 1, b = """
            2 │[0m multiline
            3 │[0m """, c = """and yet
            4 │[0m another line""", d = 4 }
    
         output from parser-cmd (PID 747871) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/nest
         toml-decoder: toml: line 1: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747885):
            1 │[0m tbl_tbl_empty = { tbl_0 = {} }
            2 │[0m tbl_tbl_val   = { tbl_1 = { one = 1 } }
            3 │[0m tbl_arr_tbl   = { arr_tbl = [ { one = 1 } ] }
            4 │[0m arr_tbl_tbl   = [ { tbl = { one = 1 } } ]
            5 │[0m
            6 │[0m # Array-of-array-of-table is interesting because it can only
            7 │[0m # be represented in inline form.
            8 │[0m arr_arr_tbl_empty = [ [ {} ] ]
            9 │[0m arr_arr_tbl_val = [ [ { one = 1 } ] ]
           10 │[0m arr_arr_tbls  = [ [ { one = 1 }, { two = 2 } ] ]
    
         output from parser-cmd (PID 747885) (stderr):
            1 │[0m toml-decoder: toml: line 1: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/inline-table/spaces
         toml-decoder: toml: line 2: invalid value "{"
     
         Exit 1
    
         input sent to parser-cmd (PID 747901):
            1 │[0m # https://github.com/toml-lang/toml-test/issues/146
            2 │[0m clap-1 = { version = "4"  , features = ["derive", "cargo"] }
            3 │[0m
            4 │[0m # Contains some literal tabs!
            5 │[0m clap-2 = { version = "4"	   	,	  	features = [   "derive" 	  ,  	  "cargo"   ]   , nest   =   {  	  "a"   =   'x'  , 	  'b'   = [ 1.5    ,   9.0  ]  }  }
    
         output from parser-cmd (PID 747901) (stderr):
            1 │[0m toml-decoder: toml: line 2: invalid value "{"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    FAIL valid/key/start
         toml-decoder: toml: line 32: invalid value "{---"
     
         Exit 1
    
         input sent to parser-cmd (PID 747897):
            1 │[0m # Table and keys can start with any character; there is no requirement for it to
            2 │[0m # start with a letter.
            3 │[0m
            4 │[0m [-key]
            5 │[0m -key = 1
            6 │[0m
            7 │[0m [_key]
            8 │[0m _key = 2
            9 │[0m
           10 │[0m [1key]
           11 │[0m 1key = 3
           12 │[0m
           13 │[0m [-]
           14 │[0m - = 4
           15 │[0m
           16 │[0m [_]
           17 │[0m _ = 5
           18 │[0m
           19 │[0m [1]
           20 │[0m 1 = 6
           21 │[0m
           22 │[0m [---]
           23 │[0m --- = 7
           24 │[0m
           25 │[0m [___]
           26 │[0m ___ = 8
           27 │[0m
           28 │[0m [111]
           29 │[0m 111 = 9
           30 │[0m
           31 │[0m [inline]
           32 │[0m --- = {--- = 10, ___ = 11, 111 = 12}
    
         output from parser-cmd (PID 747897) (stderr):
            1 │[0m toml-decoder: toml: line 32: invalid value "{---"
            2 │[0m
            3 │[0m Exit 1
    
         want:
              <empty>
    
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 789
      valid tests:   2 passed, 39 failed
    encoder tests: no encoder command given
    invalid tests:  54 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_test.sh', 'valid/array/**,valid/inline-table/**,valid/comment/everywhere,valid/comment/tricky,valid/key/start,invalid/array/**,invalid/inline-table/**'], returncode=1, stdout='FAIL valid/array/array\n     toml-decoder: toml: line 1: invalid value "[1,"\n \n     Exit 1\n\n     input sent to parser-cmd (PID 747699):\n        1 │\x1b[0m ints = [1, 2, 3, ]\n… (+23679 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "888cad6f-8c04-5230-b7a7-1107a0ce4419.py", line 10, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1

## Post-build programmatic acceptance
- PASS: 888cad6f-8c04-5230-b7a7-1107a0ce4419 (FEATURE-Containers.md)
  intent: The decoder accepts the valid array, inline-table, and comment-placement forms and rejects the invalid array and inline-table forms in the container conformance groups this story owns.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
    skipped tests: 789
      valid tests:  41 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests:  54 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true

## Build summary
I'll start by inspecting the build directory and the existing decoder source.The decoder currently rejects inline arrays. Next I'll read the scalar parser, the CLI, and check whether the harness is installed.Harness is installed at `~/.local/bin/toml-test`. I'll get a baseline of the existing tests and the gate before editing.Baseline: unit tests pass, and the gate shows 39 valid-case failures and 54 invalid passes. Before designing the change I need the datetime and string entry points, since array and inline-table values call into them.The design is clear now. Before writing code I'll check two things: whether `isValueTerminator` is used elsewhere, and whether any existing unit test asserts that arrays or inline tables are rejected (those would become wrong once the feature lands).Neither existing test depends on arrays or inline tables being rejected; the two "unterminated array" cases stay invalid under the new parser. Now I'll make the changes: a new `containers.go` for arrays and inline tables, a dispatch in `parseValue`, and comma/bracket terminators for bare tokens.Next, wire the dispatch into `parseValue` and update the stale `Decode` doc comment.Inline tables are stored as leaf values, so the existing header and dotted-key checks already reject extending them. Only the bare-token terminators need to change so `,`, `]`, and `}` end a value inside a container.Now I'll run the declared gate and the existing unit tests.The declared gate now passes (exit 0: 41 valid passed, 54 invalid passed, up from 2 and 54). Next I'll add deterministic unit tests beside the code, covering the boundaries and closure rules, using the same act-and-read-back helpers as the rest of the suite.I'll fix one awkwardly named case, then run the full package tests with verbose output for the new tests.All 93 new subtests pass with no failures, and `gofmt`/`vet` are clean. I'll re-run the declared gate on the final tree and check the changed-file list.Arrays, inline tables, and inline-table closure are implemented. The declared gate passes with exit 0: valid tests went from 2 to 41 passing, and invalid tests stayed at 54 passing.

- **Arrays:** any value type, mixed and nested. Newlines and comments are allowed before values, commas, and the closing bracket, and one trailing comma is accepted. Leading, doubled, or missing commas are rejected.
- **Inline tables:** single-line, comma-separated pairs with dotted keys and nested values. A trailing comma and a newline between the braces are rejected.
- **Closure:** inline tables are stored as closed leaf values, so later dotted keys, `[table]` headers, and `[[array]]` headers that try to extend them are rejected.

Verification:
- `gofmt -l .` and `go vet ./...` are clean.
- `go test -count=1 ./...` passes, including 93 new subtests in `containers_test.go`.
- I ran only the scoped gate, not the full suite, as the story declares `Suite: scoped`.

FILES CHANGED:
- internal/toml/containers.go (new: array and inline-table parsing)
- internal/toml/containers_test.go (new: deterministic tests for the forms and the closure rules)
- internal/toml/toml.go (`parseValue` dispatches `[` and `{`; `Decode` doc comment updated)
- internal/toml/scalars.go (`,`, `]`, `}` end a bare value token)
- toml-decoder (rebuilt binary; the staged gate script rebuilds it, and it was already modified before I started)

SUMMARY:
Inline tables are stored as closed leaf values rather than as open tables. That makes the closure rules fall out of the existing checks: any later dotted key or header that walks into a leaf is already rejected. The `sources/` directory is unchanged.

<blueprint-decisions>
[{"spec":"FEATURE-Containers.md","severity":"Low","subject":"Representation of inline tables in the parser tree","decision":"Options were an open table node flagged as inline, or a closed leaf value. I stored each inline table as a leaf value holding a converted Table. This makes the closure rules follow from existing header and dotted-key checks without a new origin kind. Acceptable?"}]
</blueprint-decisions>

RESULT: SUCCESS

FILES CHANGED:
- internal/toml/containers.go
- internal/toml/containers_test.go
- internal/toml/toml.go
- internal/toml/scalars.go
- toml-decoder

SUMMARY:
Implemented arrays of any value type (mixed, nested, multi-line with comments and one trailing comma), single-line inline tables (comma-separated pairs, dotted keys, no trailing comma, no newline between braces), and inline-table closure. Declared gate `sh sources/stage_test.sh 'valid/array/**,valid/inline-table/**,valid/comment/everywhere,valid/comment/tricky,valid/key/start,invalid/array/**,invalid/inline-table/**'` exits 0 (valid 41/41, invalid 54/54). Unit tests: `go test -count=1 ./...` passes; `gofmt -l .` and `go vet ./...` are clean. Full conformance suite was not run because this story is scoped.

BLOCKERS:
- None.
