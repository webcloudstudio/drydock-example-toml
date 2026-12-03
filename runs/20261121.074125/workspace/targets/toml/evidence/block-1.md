# Evidence: Block 1 · Foundational (block-1)

- block type: block
- date: 2026-11-21
- resulting state: closed/verified
- story points (combined assembled cost): 13139
- execution id: 20261121.074907.349Z-38630cfe

## Stories built
- Compilable standard-library-only Go module and decoder command boundary. (architecture) [story]

## Stacked context
- implements: go.md (SP 7745)
- compass: COMPASS.md (SP 970)
- implements: ARCHITECTURE.md (SP 1462)
- stack: common.md (SP 2776)

## Build directory changes
- cmd/toml-decoder/main.go
- cmd/toml-decoder/main_test.go
- go.mod
- internal/toml/toml.go

## Pre-build acceptance observation
- UNVERIFIED: 28163826-ab1b-5b13-b94d-215ef8cea699 (ARCHITECTURE.md)
  intent: The root module file declares no third-party requirement and names a Go toolchain of 1.22 or newer.
  return code: 1
  error: unverified acceptance: the assertion raised FileNotFoundError ([Errno 2] No such file or directory: 'go.mod') in its own frame, before reaching the code under test. This is a fault in the acceptance kit or its environment, not a defect in the build.
  stderr:
    Traceback (most recent call last):
      File "28163826-ab1b-5b13-b94d-215ef8cea699.py", line 3, in <module>
        with open("go.mod", encoding="utf-8") as stream:
             ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    FileNotFoundError: [Errno 2] No such file or directory: 'go.mod'
- RED: cac4a952-1874-578e-9ec3-eb5f5c9c8c9a (ARCHITECTURE.md)
  intent: The command package and the parser package both compile from this module.
  return code: 1
  stdout:
    ./cmd/toml-decoder  go: cannot find main module, but found .git/config in /home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application
    	to create a module there, run:
    	go mod init
  stderr:
    --- drydock: values at failure ---
      package = './cmd/toml-decoder'
      build = CompletedProcess(args=['go', 'build', '-o', '/dev/null', './cmd/toml-decoder'], returncode=1, stdout='', stderr='go: cannot find main module, but found .git/config in /home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application\n\tto create a module there, run:\n\tgo mod init\n')
    --- drydock: end values ---
    Traceback (most recent call last):
      File "cac4a952-1874-578e-9ec3-eb5f5c9c8c9a.py", line 10, in <module>
        assert build.returncode == 0, (package, build.returncode)
               ^^^^^^^^^^^^^^^^^^^^^
    AssertionError: ('./cmd/toml-decoder', 1)
- RED: 05040ad3-78d5-5412-b43b-b5ecef9cb854 (ARCHITECTURE.md)
  intent: The governed architecture gate passes for this module.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      result = CompletedProcess(args=['sh', 'sources/stage_contract.sh', 'architecture'], returncode=1, stdout='', stderr='')
    --- drydock: end values ---
    Traceback (most recent call last):
      File "05040ad3-78d5-5412-b43b-b5ecef9cb854.py", line 9, in <module>
        assert result.returncode == 0, result.returncode
               ^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: 1

## Post-build programmatic acceptance
- PASS: 28163826-ab1b-5b13-b94d-215ef8cea699 (ARCHITECTURE.md)
  intent: The root module file declares no third-party requirement and names a Go toolchain of 1.22 or newer.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
- PASS: cac4a952-1874-578e-9ec3-eb5f5c9c8c9a (ARCHITECTURE.md)
  intent: The command package and the parser package both compile from this module.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    ./cmd/toml-decoder  
    ./internal/toml
- PASS: 05040ad3-78d5-5412-b43b-b5ecef9cb854 (ARCHITECTURE.md)
  intent: The governed architecture gate passes for this module.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0

## Build summary
The build directory has only the staged `sources/` and an empty git repo. Go 1.24.6 meets the 1.22 floor. I'll create the module, the command, and the parser package.Now a test beside the command, asserting the read-back contract (exit status and empty stdout on failure), then the gates.Everything passes. The gate leaves a `toml-decoder` binary in the root, which is a build artifact, so I'll remove it and confirm the tree is clean.RESULT: SUCCESS

FILES CHANGED:
- go.mod
- cmd/toml-decoder/main.go
- cmd/toml-decoder/main_test.go
- internal/toml/toml.go

SUMMARY:
- `go.mod` declares module `github.com/owner/toml-decoder` with `go 1.22` and no `require` directive. The toolchain is go1.24.6, which meets the floor.
- `cmd/toml-decoder/main.go` is `package main`. It imports only the standard library and the module's own `internal/toml`. Its `run(stdin, stdout, stderr) int` returns 1 with a stderr diagnostic and nothing on stdout when decoding fails.
- `internal/toml/toml.go` exposes `Decode(io.Reader) (Table, error)`, `Table`, and `ErrNotImplemented`. It is a stub that always fails, because the parser belongs to a later block.
- `cmd/toml-decoder/main_test.go` checks the failure contract: exit code 1, empty stdout, and non-empty stderr. It reads the values back rather than matching message text.

Checks run, all in the build directory:
- `gofmt -l .`: no output.
- `go vet ./...`: clean.
- `go build ./...`: clean.
- `go test -race -cover ./...`: `cmd/toml-decoder` passes (60.0% coverage). `internal/toml` has no tests yet and reports 0.0%.
- `sh sources/stage_contract.sh architecture`: exit 0.
- `go mod verify`: all modules verified.
- `sources/` is unchanged.

Notes:
- The architecture gate writes a `toml-decoder` binary into the module root. I deleted it afterward, so the tree holds only the source files.
- I did not write `ARCHITECTURE.md` into the build directory. The blueprint copy at `workspace/targets/toml/blueprint/ARCHITECTURE.md` is a protected Drydock artifact, and it already records the module layout, the package boundary, and the 1.22 floor. The build step's instruction to record these there is therefore not carried out in this directory.
- The `decoder` stage gate is not expected to pass yet. The stub makes every input fail, so valid TOML is rejected. That belongs to a later block.
- I made no git commits.
