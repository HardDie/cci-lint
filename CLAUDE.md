# cci-lint: notes for agents and contributors

1. Purpose
   1. Linters runner for C and C++, written in Go.
   2. Modeled on golangci-lint v2: layout, registry, config, outputs.
   3. Shipped as one binary per OS and arch.

2. Current phase
   1. Stage 1 (skeleton) done; see `docs/ROADMAP.md`.
   2. Stage 2 (tree-sitter spike) done.
   3. cgo CI on 3 OS is green on GitHub.
   4. Stages 3 to 9 done.
   5. Stage 10 done; first release is `v0.1.0`.
   6. Stage 11 done: plugins, `google` preset.
   7. Stage 12 done: result cache, scheduling, tool timeouts.
   8. Stage 14 done: MISRA C, CERT C and Linux kernel presets.
   9. Stage 15 done: C style linters.
   10. Next work: Stage 13, which is optional.
   11. Stage 16 done: more linters from golangci-lint.
   12. Stage 17 started: named linters for checks of clang-tidy.
   13. Stage 18 done: cross compilers; a config key waits for a need.
   14. Stage 19 done: the formatter `layout`.

3. Docs map
   1. `docs/ROADMAP.md`: stages and checkboxes.
   2. `docs/architecture/`: ADRs; index in `INDEX.md`.
   3. `docs/use-cases/`: user scenarios; index in `INDEX.md`.
   4. `docs/wiki/`: package notes for developers.
   5. `docs/spikes/`: spike reports, e.g. the Stage 2 tree-sitter report.
   6. `docs/site/`: the user guide on GitHub Pages: ADR 014.

4. Key decisions
   1. Layout mirrors golangci-lint: ADR 001.
   2. Native linters: tree-sitter syntax, Go lexer tokens: ADR 002.
   3. Flags: `compile_commands.json`, fallback config, `compdb` generators: ADR 003.
   4. Tools: pinned static binaries via `doctor`: ADR 004.
   5. One `Linter` interface; registry in `builder_linter.go`: ADR 005.
   6. Config `.cci-lint.yml`, golangci-lint v2 shape: ADR 006.
   7. Presets `idtech` (ADR 010); MISRA C, CERT C, Linux kernel (ADR 011).
   8. Order of issue processing: ADR 013.
   9. Install script, Homebrew, Scoop, Docker, docs site: ADR 014.
   10. Preset `google`: ADR 015.
   11. Plugins, Go modules and programs: ADR 005 items 26 to 28.
   12. Result cache, scheduling, tool timeouts: ADR 016.
   13. Skill for coding agents in `skills/cci-lint`: ADR 017.
   14. Named linters for checks of clang-tidy: ADR 018.
   15. Named linters for messages of cppcheck: ADR 019.
   16. The config names rules, not tools: ADR 020.
   17. Headers of cross compilers, `toolrun.Cross`: ADR 003 item 19.
   18. Formatter `layout`, our keys for clang-format: ADR 021.
   19. `--keep-old-code`, no edits of old code in a cleanup: ADR 022.

5. Rules
   1. All tasks run through mise (`mise run <task>`).
   2. A change that contradicts an ADR updates the ADR in the same change.
   3. New user-visible behavior adds a use case.
   4. Tick a roadmap box only when code, tests and docs are merged.
   5. A changed command, flag or exit code: also update `skills/cci-lint`.

6. Adding a linter
   1. Follow ADR 005, section "Steps to add a linter".
   2. Keep `builder_linter.go` entries alphabetical; `nolintlint` last.
   3. Add the name to `$defs.linterName` in `jsonschema/cci-lint.jsonschema.json`.
   4. Add its settings to the schema and `.cci-lint.reference.yml`.
   5. Wrapped tools: use `pkg/toolrun` and the `linter.Context` helpers.
   6. Native linters: use `pkg/ccanalysis`; test with `analysistest`.
   7. Tools run through `Context.RunTool`: name all that they read, for the cache.
   8. A native linter that reads other files names them in `Analyzer.Inputs`.
   9. A new check for a coding standard: add it to `pkg/standards/<name>/rules.yaml`.
   10. Titles there are our own words, never those of the standard.
   11. To ask if a file exists, use `Pass.FileExists`: the cache tracks it.
   12. A check of clang-tidy: add it to `clangtidy.NamedChecks`, not to `builder_linter.go`.
   13. A message of cppcheck: the same with `cppcheck.NamedChecks`.
   14. A check without a linter needs a reason in `withoutLinter`.
   15. A clang tool that reads entries passes them through `Context.Cross`.

7. Commands
   1. `mise run ci`: everything CI runs.
   2. `mise run test`: unit tests.
   3. `mise run test:e2e`: builds the binary, runs `test/` fixtures.
   4. `mise run test:e2e:update`: rewrites golden files after an intended output change.
   5. `mise run lint`, `mise run fmt`: golangci-lint on this repo.
   6. `mise run spike:corpus`: fetch the Stage 2 parse corpus into `.cache/spike/`.
   7. `mise run spike:parse`: parse it with hidden `cci-lint debug parse`.
   8. `mise run generate:tools`: pin the newest tool releases; needs network.
   9. `mise run test:integration`: linters with the real tools; may download them.
   10. `mise run release:snapshot`: a release archive in `dist/`; Linux needs Docker.
   11. `mise run docs:serve`: the docs site on localhost.

8. Config rules
   1. The JSON Schema is strict: unknown keys fail.
   2. A new config key needs the struct field, schema entry and reference entry together.
   3. `TestReferenceConfigIsValid` and `TestBuiltinLintersMatchSchema` catch drift.
   4. Presets are config files in `pkg/config/presets/`: ADR 006 item 14.

9. cgo
   1. `pkg/ccsyntax` links tree-sitter through cgo.
   2. `mise.toml` sets `CGO_ENABLED=1`.
   3. A C compiler must be on `PATH`.
   4. Windows CI gets gcc from MSYS2 UCRT64.
   5. Analyzers import `pkg/ccsyntax`, never tree-sitter: ADR 002.

10. Releases
   1. How to: `docs/wiki/Releasing.md`.
   2. A new Go version: change `mise.toml`, `go.mod` and `linuxImage` in `scripts/release/build.go`.
   3. Never edit `Formula/` and `bucket/`; the release writes them.
   4. License: GPL-3.0-only; new dependencies must be compatible.
