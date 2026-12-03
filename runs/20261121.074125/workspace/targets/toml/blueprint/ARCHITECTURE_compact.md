<!-- Compacted from ARCHITECTURE.md sha256=5fce66f1475d50403362217c68be699a7d2f375870361288a2908f239c92d0a8 on 2026-11-21 by drydock build agent -->

Module: github.com/owner/toml-decoder; go 1.22; no require directive; stdlib only.
Packages: cmd/toml-decoder (stdin, stdout, stderr, exit status); internal/toml (syntax, typing, tagged JSON via json.Marshaler). internal/toml is not importable outside the module.
Exit contract: success exits 0; invalid input, read failure, or encode failure writes a diagnostic to stderr, nothing to stdout, and exits 1.
Gates: sources/stage_contract.sh architecture; sources/stage_contract.sh decoder.
