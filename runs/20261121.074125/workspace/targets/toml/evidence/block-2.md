# Evidence: Block 2 · Service (block-2)

- block type: block
- date: 2026-11-21
- resulting state: closed/verified
- story points (combined assembled cost): 7836
- execution id: 20261121.074948.573Z-2d46706e

## Stories built
- Stdin, tagged JSON, diagnostic-stream, and exit-status contract for the decoder command. (decoder-contract) [story]

## Acceptance tooling authorization
- FEATURE-Decoder.md#5aeb3185-f25a-58b9-a665-a0b82effb81c: executable=python; scope=test; authorization=existing Target environment

## Reusable compacts
- ARCHITECTURE_compact.md

## Stacked context
- stack: go_compact.md (SP 3479)
- compass: COMPASS.md (SP 970)
- implements: FEATURE-Decoder.md (SP 1569)
- context: ARCHITECTURE.md (SP 1462)

## Build directory changes
- cmd/toml-decoder/main.go
- cmd/toml-decoder/main_test.go
- internal/toml/toml.go
- internal/toml/toml_test.go
- toml-decoder

## Pre-build acceptance observation
- RED: 9f16c460-3c59-5525-9e4f-b9127b299e2e (FEATURE-Decoder.md)
  intent: An empty TOML document decodes to an empty JSON object with success.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: decoder not implemented\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "9f16c460-3c59-5525-9e4f-b9127b299e2e.py", line 5, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: decoder not implemented\n')
- RED: 620c4ff8-e007-59d3-bf5d-39e26f552e46 (FEATURE-Decoder.md)
  intent: A single bare-key decimal integer assignment decodes to a tagged integer whose value is the same text.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      code = 1
      out = ''
      err = 'toml-decoder: toml: decoder not implemented\n'
    --- drydock: end values ---
    Traceback (most recent call last):
      File "620c4ff8-e007-59d3-bf5d-39e26f552e46.py", line 8, in <module>
        assert code == 0, (code, out, err)
               ^^^^^^^^^
    AssertionError: (1, '', 'toml-decoder: toml: decoder not implemented\n')
- GREEN (prepassed): 46b182c4-a625-558f-a04b-82eec492ddde (FEATURE-Decoder.md)
  intent: Malformed TOML produces a diagnostic on stderr, nothing on stdout, and failure status.
  return code: 0
- UNVERIFIED: 1ca5b35a-e00c-5f77-9bae-ee5d2903d0d1 (FEATURE-Decoder.md)
  intent: The tagged encoder renders tables, arrays, booleans, strings, floats, and datetimes as specified.
  return code: 1
  error: unverified acceptance: not-run
  stdout:
    {"Time":"2026-11-21T02:49:42.180579629-05:00","Action":"start","Package":"github.com/owner/toml-decoder/internal/toml"}
    {"Time":"2026-11-21T02:49:42.180612907-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Output":"?   \tgithub.com/owner/toml-decoder/internal/toml\t[no test files]\n"}
    {"Time":"2026-11-21T02:49:42.180616492-05:00","Action":"skip","Package":"github.com/owner/toml-decoder/internal/toml","Elapsed":0}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "not-run"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='not-run', return_code=0, stdout='{"Time":"2026-11-21T02:49:42.180579629-05:00","Action":"start","Package":"github.com/owner/toml-decoder/internal/toml"}\n{"Time":"2026-11-21T02:49:42.180612907-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Output":"?   \\tgithub.com/owner/toml-decoder/internal/toml\\t[no test files]\\n"}\n{"Time":"2… (+145 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "1ca5b35a-e00c-5f77-9bae-ee5d2903d0d1.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('not-run', '{"Time":"2026-11-21T02:49:42.180579629-05:00","Action":"start","Package":"github.com/owner/toml-decoder/internal/toml"}\n{"Time":"2026-11-21T02:49:42.180612907-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Output":"?   \\tgithub.com/owner/toml-decoder/internal/toml\\t[no test files]\\n"}\n{"Time":"2026-11-21T02:49:42.180616492-05:00","Action":"skip","Package":"github.com/owner/toml-decoder/internal/toml","Elapsed":0}\n', '')
- RED: 5aeb3185-f25a-58b9-a665-a0b82effb81c (FEATURE-Decoder.md)
  intent: The governed decoder gate passes for the command contract.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_contract.sh', 'decoder'], returncode=1, stdout='', stderr='')
    --- drydock: end values ---
    Traceback (most recent call last):
      File "5aeb3185-f25a-58b9-a665-a0b82effb81c.py", line 9, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1

## Post-build programmatic acceptance
- PASS: 9f16c460-3c59-5525-9e4f-b9127b299e2e (FEATURE-Decoder.md)
  intent: An empty TOML document decodes to an empty JSON object with success.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 620c4ff8-e007-59d3-bf5d-39e26f552e46 (FEATURE-Decoder.md)
  intent: A single bare-key decimal integer assignment decodes to a tagged integer whose value is the same text.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 46b182c4-a625-558f-a04b-82eec492ddde (FEATURE-Decoder.md)
  intent: Malformed TOML produces a diagnostic on stderr, nothing on stdout, and failure status.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: 1ca5b35a-e00c-5f77-9bae-ee5d2903d0d1 (FEATURE-Decoder.md)
  intent: The tagged encoder renders tables, arrays, booleans, strings, floats, and datetimes as specified.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-11-21T02:51:18.153377584-05:00","Action":"start","Package":"github.com/owner/toml-decoder/internal/toml"}
    {"Time":"2026-11-21T02:51:18.154488009-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder"}
    {"Time":"2026-11-21T02:51:18.154502578-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder","Output":"=== RUN   TestTaggedEncoder\n"}
    {"Time":"2026-11-21T02:51:18.154516772-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/table"}
    {"Time":"2026-11-21T02:51:18.154518426-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/table","Output":"=== RUN   TestTaggedEncoder/table\n"}
    {"Time":"2026-11-21T02:51:18.154552945-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/table","Output":"--- PASS: TestTaggedEncoder/table (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154555745-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/table","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154627081-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_table"}
    {"Time":"2026-11-21T02:51:18.154651473-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_table","Output":"=== RUN   TestTaggedEncoder/empty_table\n"}
    {"Time":"2026-11-21T02:51:18.154656664-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_table","Output":"--- PASS: TestTaggedEncoder/empty_table (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154658089-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_table","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.15465999-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_table_encodes_as_object"}
    {"Time":"2026-11-21T02:51:18.154660985-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_table_encodes_as_object","Output":"=== RUN   TestTaggedEncoder/nil_table_encodes_as_object\n"}
    {"Time":"2026-11-21T02:51:18.154662568-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_table_encodes_as_object","Output":"--- PASS: TestTaggedEncoder/nil_table_encodes_as_object (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154663632-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_table_encodes_as_object","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154664878-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nested_table"}
    {"Time":"2026-11-21T02:51:18.154665764-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nested_table","Output":"=== RUN   TestTaggedEncoder/nested_table\n"}
    {"Time":"2026-11-21T02:51:18.154666988-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nested_table","Output":"--- PASS: TestTaggedEncoder/nested_table (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154669307-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nested_table","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154670519-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/array"}
    {"Time":"2026-11-21T02:51:18.154672613-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/array","Output":"=== RUN   TestTaggedEncoder/array\n"}
    {"Time":"2026-11-21T02:51:18.154673916-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/array","Output":"--- PASS: TestTaggedEncoder/array (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154675135-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/array","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154676119-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_array"}
    {"Time":"2026-11-21T02:51:18.154676963-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_array","Output":"=== RUN   TestTaggedEncoder/empty_array\n"}
    {"Time":"2026-11-21T02:51:18.154678191-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_array","Output":"--- PASS: TestTaggedEncoder/empty_array (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154683006-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/empty_array","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.15468405-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_array_encodes_as_array"}
    {"Time":"2026-11-21T02:51:18.154685368-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_array_encodes_as_array","Output":"=== RUN   TestTaggedEncoder/nil_array_encodes_as_array\n"}
    {"Time":"2026-11-21T02:51:18.154686595-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_array_encodes_as_array","Output":"--- PASS: TestTaggedEncoder/nil_array_encodes_as_array (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154687599-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/nil_array_encodes_as_array","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154688985-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/boolean"}
    {"Time":"2026-11-21T02:51:18.154689923-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/boolean","Output":"=== RUN   TestTaggedEncoder/boolean\n"}
    {"Time":"2026-11-21T02:51:18.154692002-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/boolean","Output":"--- PASS: TestTaggedEncoder/boolean (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154693148-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/boolean","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154694157-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/string"}
    {"Time":"2026-11-21T02:51:18.154695015-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/string","Output":"=== RUN   TestTaggedEncoder/string\n"}
    {"Time":"2026-11-21T02:51:18.154696207-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/string","Output":"--- PASS: TestTaggedEncoder/string (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154697402-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/string","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154698322-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/float"}
    {"Time":"2026-11-21T02:51:18.154699161-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/float","Output":"=== RUN   TestTaggedEncoder/float\n"}
    {"Time":"2026-11-21T02:51:18.154701486-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/float","Output":"--- PASS: TestTaggedEncoder/float (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154702575-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/float","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154703937-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/datetime"}
    {"Time":"2026-11-21T02:51:18.154704882-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/datetime","Output":"=== RUN   TestTaggedEncoder/datetime\n"}
    {"Time":"2026-11-21T02:51:18.154710873-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/datetime","Output":"--- PASS: TestTaggedEncoder/datetime (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154712875-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/datetime","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.15471428-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/integer_uses_base-10_text"}
    {"Time":"2026-11-21T02:51:18.154715206-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/integer_uses_base-10_text","Output":"=== RUN   TestTaggedEncoder/integer_uses_base-10_text\n"}
    {"Time":"2026-11-21T02:51:18.154718347-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/integer_uses_base-10_text","Output":"--- PASS: TestTaggedEncoder/integer_uses_base-10_text (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154720032-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/integer_uses_base-10_text","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.15472156-05:00","Action":"run","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/mixed_table_with_array_and_scalars"}
    {"Time":"2026-11-21T02:51:18.154722551-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/mixed_table_with_array_and_scalars","Output":"=== RUN   TestTaggedEncoder/mixed_table_with_array_and_scalars\n"}
    {"Time":"2026-11-21T02:51:18.154757809-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/mixed_table_with_array_and_scalars","Output":"--- PASS: TestTaggedEncoder/mixed_table_with_array_and_scalars (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154768258-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder/mixed_table_with_array_and_scalars","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154770559-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder","Output":"--- PASS: TestTaggedEncoder (0.00s)\n"}
    {"Time":"2026-11-21T02:51:18.154771931-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Test":"TestTaggedEncoder","Elapsed":0}
    {"Time":"2026-11-21T02:51:18.154773731-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Output":"PASS\n"}
    {"Time":"2026-11-21T02:51:18.154968913-05:00","Action":"output","Package":"github.com/owner/toml-decoder/internal/toml","Output":"ok  \tgithub.com/owner/toml-decoder/internal/toml\t0.001s\n"}
    {"Time":"2026-11-21T02:51:18.154982361-05:00","Action":"pass","Package":"github.com/owner/toml-decoder/internal/toml","Elapsed":0.002}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 5aeb3185-f25a-58b9-a665-a0b82effb81c (FEATURE-Decoder.md)
  intent: The governed decoder gate passes for the command contract.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0

## Build summary
I'll start by inspecting the build directory and the staged sources.The directory already has a command and a parser from earlier work. Let me read them before changing anything.The current state is a stub: `Decode` always returns `ErrNotImplemented`, and `main` never writes output. The existing `main_test.go` asserts the stub's failure and will need rewriting. Let me check what tools the gate needs before I write code.Python and gcc are available, so the gate and `-race` can both run. I'll write the parser first. It is scoped to what the spec requires: an empty document, one bare-key decimal integer, and the tagged encoder types.Next, the parser tests. `TestTaggedEncoder` is the test the acceptance assertion names, so it must exist under that exact name.Now the command. `main` reads all of stdin, decodes, and writes the encoded result only on success. I'm also rejecting arguments, since the spec says the command takes none.Now I'll run the verification commands: gofmt, vet, build, the race-enabled tests, and the declared decoder gate.Everything passes. Let me confirm the final file list before I write the summary.The decoder command now reads stdin, emits tagged JSON on success, and on failure writes a diagnostic to stderr with empty stdout and exit 1. The declared decoder and architecture gates both exit 0.

<reusable-compact filename="ARCHITECTURE.md">
Module: github.com/owner/toml-decoder; go 1.22; no require directive; stdlib only.
Packages: cmd/toml-decoder (stdin, stdout, stderr, exit status); internal/toml (syntax, typing, tagged JSON via json.Marshaler). internal/toml is not importable outside the module.
Exit contract: success exits 0; invalid input, read failure, or encode failure writes a diagnostic to stderr, nothing to stdout, and exits 1.
Gates: sources/stage_contract.sh architecture; sources/stage_contract.sh decoder.
</reusable-compact>

**Changes**
- `internal/toml/toml.go`: `Decode(string) (Table, error)` accepts only an empty or whitespace-only document (returns `{}`) and a single bare-key decimal integer line. Everything else is an error. Also adds the tagged model: `Table`, `Array`, and `Scalar`, each implementing `json.Marshaler`, plus an `Integer` constructor.
- `internal/toml/toml_test.go` (new): `TestTaggedEncoder` with subtests for tables, arrays, booleans, strings, floats, and datetimes. Plus tests for accepted and rejected `Decode` inputs.
- `cmd/toml-decoder/main.go`: `run(args, stdin, stdout, stderr)` reads all of stdin, decodes, and writes one JSON line on success.
- `cmd/toml-decoder/main_test.go`: replaced the stale test that asserted the stub's failure. New tests cover success, invalid input, arguments, read failure, and write failure.

**Verification run**
- `gofmt -l .`: no output.
- `go vet ./...`: clean.
- `go build ./...`: ok.
- `go test -race -cover ./...`: both packages pass. `internal/toml` 100.0% coverage, `cmd/toml-decoder` 85.7%.
- `sh sources/stage_contract.sh decoder`: exit 0.
- `sh sources/stage_contract.sh architecture`: exit 0.
- I did not run `sources/full_test.sh` or `stage_test.sh`. This block does not declare a conformance suite.

**Decisions**
- Low: `Decode` takes a `string` to match the FEATURE's stated Go surface. The stub took an `io.Reader`.
- Low: The command rejects any arguments with exit 1, since the spec says it takes none.
- Low: A whitespace-only document is treated as empty.

**Note**
- The gate rebuilds the tracked `toml-decoder` binary in the working tree. It was already shown as modified before I started.

RESULT: SUCCESS

FILES CHANGED:
- cmd/toml-decoder/main.go
- cmd/toml-decoder/main_test.go
- internal/toml/toml.go
- internal/toml/toml_test.go
- toml-decoder (rebuilt by the decoder gate)

SUMMARY:
Implemented the decoder-contract step. The command reads stdin, calls `toml.Decode`, and writes tagged JSON plus a newline with exit 0. Failures write a diagnostic to stderr, nothing to stdout, and exit 1. The parser accepts only an empty document and a single bare-key decimal integer. The tagged encoder covers tables, arrays, booleans, strings, floats, and datetimes, and `TestTaggedEncoder` exercises them. gofmt, vet, build, race tests, and both stage gates pass.

<blueprint-decisions>
[{"spec":"FEATURE-Decoder.md","severity":"Low","subject":"Decode signature and input type","decision":"The FEATURE specifies Go surface toml.Decode(string) (<tagged value>, error), while the existing stub took io.Reader. I used string and return Table, the top-level tagged object. Accept if this is the intended surface."},{"spec":"FEATURE-Decoder.md","severity":"Low","subject":"Command arguments","decision":"The spec says the command takes no arguments and guardrails say never accept arguments. I made any argument a failure with a stderr diagnostic and exit 1. Accept, or replan if an argument-ignoring behavior was intended."},{"spec":"FEATURE-Decoder.md","severity":"Low","subject":"Whitespace-only input","decision":"A document containing only spaces, tabs, or newlines is treated as empty and yields {}, matching TOML's definition of an empty document. Accept or change on replan."}]
</blueprint-decisions>
