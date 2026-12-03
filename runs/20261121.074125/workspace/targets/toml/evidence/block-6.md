# Evidence: Block 6 · Feature (block-6)

- block type: block
- date: 2026-11-21
- resulting state: closed/verified
- story points (combined assembled cost): 7212
- execution id: 20261121.080127.895Z-a0573d9c

## Stories built
- Complete unfiltered toml-test conformance suite, the terminal verification of the decoder. (conformance) [story]

## Stacked context
- stack: go_compact.md (SP 3479)
- compass: COMPASS.md (SP 970)
- implements: FEATURE-Conformance.md (SP 673)
- context: ARCHITECTURE_compact.md (SP 245)
- stack: common_compact.md (SP 1653)

## Build directory changes
- toml-decoder

## Pre-build acceptance observation
- GREEN (prepassed): 1b3ee1e3-7133-5dc9-872c-db7f5f44cfc9 (FEATURE-Conformance.md)
  intent: The assembled decoder command passes the complete unfiltered conformance suite.
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
      valid tests: 205 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests: 474 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true

## Post-build programmatic acceptance
- PASS: 1b3ee1e3-7133-5dc9-872c-db7f5f44cfc9 (FEATURE-Conformance.md)
  intent: The assembled decoder command passes the complete unfiltered conformance suite.
  target interpreter: /home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    toml-test v2.2.0 [/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/.drydock-candidates/da6cd5fc-a4b9-484b-83ed-b3064da473a5/68f0e772-e47a-4935-91a7-79d80b3da850/application/toml-decoder] [no encoder]
      valid tests: 205 passed,  0 failed
    encoder tests: no encoder command given
    invalid tests: 474 passed,  0 failed
    
    harness: /home/barlo/.local/bin/toml-test toml-test v2.2.0; go1.24.6 linux/amd64; race=false; cgo=true

## Build summary
The conformance story is a verification step: I need to run the full suite, not change code. First I'll check whether the harness is installed and the Go test suite is green.The harness is installed, and vet, gofmt, and unit tests are clean. Now the full unfiltered suite, using the scoring entry point as-is.Full unfiltered conformance suite passes. No code changes were needed.

Checks run in this directory:
- `CGO_ENABLED=0 sh sources/full_test.sh`: exit 0. Harness is toml-test v2.2.0. Valid: 205 passed, 0 failed. Invalid: 474 passed, 0 failed. The encoder section was skipped by the harness because no encoder was supplied, as the suite is configured.
- `go vet ./...`: clean.
- `gofmt -l .`: no output.
- `go test ./...`: both packages pass.

The entry point rebuilds `toml-decoder` in the application directory. That binary was already shown as modified in git before I started, so the rebuild is the only write.

RESULT: SUCCESS

FILES CHANGED:
- toml-decoder (rebuilt by `sources/full_test.sh`; no source changes)

SUMMARY:
The assembled `./cmd/toml-decoder` passes the complete, unfiltered toml-test v2.2.0 conformance suite via the scoring entry point `sh sources/full_test.sh`, which exits 0. I did not modify any staged sources, filter or skip any cases, or assert any case count or summary text. Static checks (`go vet`, `gofmt -l`) and `go test ./...` also pass.

BLOCKERS:
- None.
