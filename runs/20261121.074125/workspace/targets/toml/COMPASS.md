# COMPASS: TOML

## Compass
This product is a TOML v1.0.0 decoder written in Go. It reads a TOML document from stdin and writes its tagged JSON encoding to stdout. Its correctness is judged entirely by the upstream toml-test conformance suite, run through `sh sources/full_test.sh`. Rejecting invalid input is scored as heavily as accepting valid input, so the parser must be strict and must not be merely permissive.

## Constraints
- Go module that uses the standard library only. `go.mod` declares no `require` directives.
- Command entry point at `./cmd/toml-decoder`. Parser lives in `internal/toml`.
- Stdin in, tagged JSON out on stdout with exit 0. Invalid input writes a diagnostic to stderr and exits non-zero.
- Takes no arguments, reads no configuration files, and has no side effects.
- The harness is installed once with network access. No network access at test time after that.
- `sources/full_test.sh`, `sources/run_conformance.sh`, and `sources/setup_harness.sh` are hash-verified and read-only.

## Guardrails
- Never import a third-party TOML module or any third-party module.
- Never modify `sources/full_test.sh`, `sources/run_conformance.sh`, or `sources/setup_harness.sh`. Change the decoder, not the entry point.
- Never filter, skip, or reinterpret suite cases.
- Never write non-JSON to stdout for invalid input.
- Reject invalid TOML as strictly as valid TOML is accepted.
- Never assert a suite case count or the text of the summary line.

<!-- drydock:build-write-guardrail:start -->
## Build Write Guardrail

- Authorized build directory: `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/build/toml`
- Authorized Target directory: `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml`
- Build agents have permission to create, modify, and remove files required by the active build block inside these authorized directories.
- No path outside these authorized directories may be modified.
- Protected Drydock artifacts:
  - `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml/blueprint/`
  - `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml/MANIFEST.md`
  - `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml/COMPASS.md`
  - `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml/QuarterDeck/`
  - `/home/barlo/projects/drydock/uat/Toml/runs/20261121.074125/workspace/targets/toml/evidence/`
<!-- drydock:build-write-guardrail:end -->
