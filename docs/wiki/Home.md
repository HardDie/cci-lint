# cci-lint developer wiki

Notes on the current code. Decisions live in the ADRs (`docs/architecture/`); these pages explain how the code implements them.

* [Packages](Packages) — what each package does and how a run flows through them.
* [Adding a Linter](Adding-a-Linter) — the step-by-step recipe.
* [Module Plugins](Module-Plugins) — linters in Go modules and `cci-lint custom`.
* [Process Plugins](Process-Plugins) — linters in any language: the JSON protocol.
* [Script Checks](Script-Checks) — which checks of `misra.py` and `checkpatch.pl` have a native linter already.
* [Testing](Testing) — unit tests, e2e tests and golden files.
* [Releasing](Releasing) — how a release is made, and what to set up once.
* [Parse Spike](Parse-Spike) — the Stage 2 tree-sitter corpus run and `cci-lint debug parse`.
