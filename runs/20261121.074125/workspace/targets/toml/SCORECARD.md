# Scorecard: toml

## Specification

> **NOT YET RUN**
> drydock score spec toml

## Acceptance

> **PASSED**
> drydock score ac toml · 2026-11-21T08:01:53.475+00:00

PASS 23   FAIL 0   UNVERIFIED 0   PREPASSED 6   (29 AC total)

## Build

> **RECORDED**
> drydock score build toml

Blocks: 6   Repaired: 0   Failed: 0
Tokens: 4,310,946 (cached 4,170,645, output 140,143)   Cache hit rate: 100.0%

## Release

> **RELEASED**
> drydock score release toml · 2026-11-21T08:01:59.740+00:00

- Verdict: PASSED

toml: PASSED — 1 of 1

  st-001  MET       governed_gate full: argv [sh, sources/full_test.sh], return_code 0, outcome PASS, timed_out false; stdout: valid tests 205 passed, 0 failed; invalid tests 474 passed, 0 failed; encoder tests not run (no encoder command given), which the criterion does not require
  reported: Build directory has uncommitted changes

## Project acceptance

| ID | Type | Criterion | Verdict | Observed |
|---|---|---|---|---|
| st-001 | technical | The completed parser shall make sh sources/full_test.sh exit zero; that script's exit status is the sole acceptance verdict. | MET | governed_gate full: argv [sh, sources/full_test.sh], return_code 0, outcome PASS, timed_out false; stdout: valid tests 205 passed, 0 failed; invalid tests 474 passed, 0 failed; encoder tests not run (no encoder command given), which the criterion does not require |

**Advisory warnings:**
- Build directory has uncommitted changes

**Ranked improvements:**
1. Commit the uncommitted changes in the build directory (reported as dirty, with the toml-decoder entry modified) so the graded artifact matches a recorded commit and the verdict is reproducible from identity alone.
2. Add observable criteria beyond the single exit-status gate, such as the decoder rejecting malformed TOML with a non-zero exit, or decoding a sample document to JSON with expected values. The current criterion is satisfied by any binary that passes the external suite and says nothing about behavior the suite does not cover.
3. If encoding is in scope, supply an encoder command so the encoder tests run; the gate currently reports 'no encoder' and that part of the conformance surface is unexercised.
