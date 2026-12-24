# cci-lint: notes for agents and contributors

1. Purpose
   1. Linters runner for C and C++, written in Go.
   2. Modeled on golangci-lint v2: layout, registry, config, outputs.
   3. Shipped as one binary per OS and arch.

2. Current phase
   1. Design only; no Go code yet.
   2. Next work: Stage 1 in `docs/ROADMAP.md`.

3. Docs map
   1. `docs/ROADMAP.md`: stages and checkboxes.
   2. `docs/architecture/`: ADRs; index in `INDEX.md`.
   3. `docs/use-cases/`: user scenarios; index in `INDEX.md`.

4. Key decisions
   1. Layout mirrors golangci-lint: ADR 001.
   2. Native linters: tree-sitter syntax, Go lexer tokens: ADR 002 (Proposed).
   3. Flags: `compile_commands.json`, fallback config, `compdb` generators: ADR 003.
   4. Tools: pinned static binaries via `doctor`: ADR 004.
   5. One `Linter` interface; registry in `builder_linter.go`: ADR 005.
   6. Config `.cci-lint.yml`, golangci-lint v2 shape: ADR 006.
   7. Presets `idtech` (ADR 010); MISRA C, CERT C, Linux kernel (ADR 011).

5. Rules
   1. All tasks run through mise (`mise run <task>`).
   2. A change that contradicts an ADR updates the ADR in the same change.
   3. New user-visible behavior adds a use case.
   4. Tick a roadmap box only when code, tests and docs are merged.

6. Adding a linter
   1. Follow ADR 005, section "Steps to add a linter".
   2. Keep `builder_linter.go` entries alphabetical; `nolintlint` last.
