# TOML

- Short description: A TOML v1.0.0 parser in Go that decodes TOML from stdin into tagged JSON and is verified by the toml-test conformance suite.
- Status: PROJECT COMPLETE

4 of 4 receipt claims proven. Open `index.html` for the linked proof kit; verify it with `sha256sum -c SHA256SUMS`.

## Receipt

| Claim | Verdict | Recorded outcome | Proof |
|---|---|---|---|
| Lifecycle completed | PASS | 19 lifecycle commands executed; the run ended at 19-score-release. | [result.json](result.json) |
| External conformance suite passed | PASS | sh sources/full_test.sh exited 0. | [evidence/commands/16-test.stdout.log](evidence/commands/16-test.stdout.log) |
| Release score passed | PASS | drydock score release exited 0. | [evidence/commands/19-score-release.stdout.log](evidence/commands/19-score-release.stdout.log) |
| Integrity verification passed | PASS | 505 files digested; verify with sha256sum -c SHA256SUMS. | [SHA256SUMS](SHA256SUMS) |

## Run facts

- Drydock: `0.9.0` (commit `662bad68a2275bdf14026f1e894d52e7d431dc07`)
- Provider and model: `claude` / `claude-haiku-5-5`
- Platform: `Linux-6.6.87.2-microsoft-standard-WSL2-x86_64-with-glibc2.35` on Python `3.12.13`
- Run: `20261121.074125`
- Elapsed: 1234.5s
- LLM calls: 18
- Tokens: cached 4,202,669; uncached 182; output 251,665
- LLM elapsed: 1164.4s
- Build passes: 1; repairs: 6 attempts allowed
- Conformance: passed
- Advisory scores: acceptance=exit 0, build-report=exit 0, release=exit 0

## RUN SUMMARY

- Input specification: [`sources/toml-v1.0.0.md`](sources/toml-v1.0.0.md)
- Delivered Code: [`build/toml/`](build/toml)
- Test Results: [`evidence/commands/16-test.stdout.log`](evidence/commands/16-test.stdout.log)

## Commands

| # | Command | Exit | Elapsed | Output |
|---|---|---|---|---|
| 01-init | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock init toml` | 0 | 0.1s | [stdout](evidence/commands/01-init.stdout.log) · [stderr](evidence/commands/01-init.stderr.log) |
| 02-import-sources | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock import toml sources --format markdown` | 0 | 0.1s | [stdout](evidence/commands/02-import-sources.stdout.log) · [stderr](evidence/commands/02-import-sources.stderr.log) |
| 03-analyze | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock analyze toml` | 0 | 66.4s | [stdout](evidence/commands/03-analyze.stdout.log) · [stderr](evidence/commands/03-analyze.stderr.log) · [llm](evidence/commands/03-analyze.llm.log) |
| 04-plan | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock plan toml --override` | 0 | 393.1s | [stdout](evidence/commands/04-plan.stdout.log) · [stderr](evidence/commands/04-plan.stderr.log) · [llm](evidence/commands/04-plan.llm.log) |
| 05-plan-verify | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock plan verify toml` | 0 | 0.3s | [stdout](evidence/commands/05-plan-verify.stdout.log) · [stderr](evidence/commands/05-plan-verify.stderr.log) |
| 06-after-plan-build-status — Status snapshot for the report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock build status toml` | 0 | 0.1s | [stdout](evidence/commands/06-after-plan-build-status.stdout.log) · [stderr](evidence/commands/06-after-plan-build-status.stderr.log) |
| 07-after-plan-target-status — Status snapshot for the report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status toml` | 0 | 0.1s | [stdout](evidence/commands/07-after-plan-target-status.stdout.log) · [stderr](evidence/commands/07-after-plan-target-status.stderr.log) |
| 08-after-plan-workspace-status — Status snapshot for the report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status` | 0 | 0.1s | [stdout](evidence/commands/08-after-plan-workspace-status.stdout.log) · [stderr](evidence/commands/08-after-plan-workspace-status.stderr.log) |
| 09-initial-ready — Ask whether any story is ready to build (status --ready) | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status toml --ready` | 0 | 0.1s | [stdout](evidence/commands/09-initial-ready.stdout.log) · [stderr](evidence/commands/09-initial-ready.stderr.log) |
| 10-initial-build-1 — Build every story that is ready, with repair calls on failed checks | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock build toml --override --repair-attempts 6` | 0 | 760.0s | [stdout](evidence/commands/10-initial-build-1.stdout.log) · [stderr](evidence/commands/10-initial-build-1.stderr.log) · [llm](evidence/commands/10-initial-build-1.llm.log) |
| 11-initial-ready — Ask whether any story is ready to build (status --ready) | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status toml --ready` | 1 | 0.1s | [stdout](evidence/commands/11-initial-ready.stdout.log) · [stderr](evidence/commands/11-initial-ready.stderr.log) |
| 12-initial-complete — Confirm every story is implemented (status --check) | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status toml --check` | 0 | 0.1s | [stdout](evidence/commands/12-initial-complete.stdout.log) · [stderr](evidence/commands/12-initial-complete.stderr.log) |
| 13-after-initial-build-build-status — Status snapshot for the report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock build status toml` | 0 | 0.1s | [stdout](evidence/commands/13-after-initial-build-build-status.stdout.log) · [stderr](evidence/commands/13-after-initial-build-build-status.stderr.log) |
| 14-after-initial-build-target-status — Status snapshot for the report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status toml` | 0 | 0.1s | [stdout](evidence/commands/14-after-initial-build-target-status.stdout.log) · [stderr](evidence/commands/14-after-initial-build-target-status.stderr.log) |
| 15-after-initial-build-workspace-status — Status snapshot for the report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock status` | 0 | 0.1s | [stdout](evidence/commands/15-after-initial-build-workspace-status.stdout.log) · [stderr](evidence/commands/15-after-initial-build-workspace-status.stderr.log) |
| 16-test | `sh sources/full_test.sh` | 0 | 0.3s | [stdout](evidence/commands/16-test.stdout.log) · [stderr](evidence/commands/16-test.stderr.log) |
| 17-score-acceptance | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock score ac toml` | 0 | 6.9s | [stdout](evidence/commands/17-score-acceptance.stdout.log) · [stderr](evidence/commands/17-score-acceptance.stderr.log) |
| 18-score-build-report | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock score build toml` | 0 | 0.1s | [stdout](evidence/commands/18-score-build-report.stdout.log) · [stderr](evidence/commands/18-score-build-report.stderr.log) |
| 19-score-release | `/home/barlo/.local/share/uv/tools/drydock-sdd/bin/python3 -m drydock score release toml` | 0 | 6.2s | [stdout](evidence/commands/19-score-release.stdout.log) · [stderr](evidence/commands/19-score-release.stderr.log) · [llm](evidence/commands/19-score-release.llm.log) |

## Evidence

- [`evidence/commands/`](evidence/commands) — stdout and stderr of every command
- [`evidence/prompts/`](evidence/prompts) — the assembled prompt for every LLM call
- [`evidence/provider_raw/`](evidence/provider_raw) — unmodified provider transcripts
- [`evidence/llm_logs/`](evidence/llm_logs) — call banners and token accounting
- [`result.json`](result.json) — the machine-readable record of this run
