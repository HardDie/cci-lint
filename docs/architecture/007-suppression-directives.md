# 7. Suppression directives

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Each tool has its own inline suppression.
   1. clang-tidy: `NOLINT(check)`, `NOLINTNEXTLINE`, `NOLINTBEGIN` / `NOLINTEND`.
   2. cppcheck: `// cppcheck-suppress id`.
2. golangci-lint uses `//nolint:name // reason` for all linters.
3. Users need one syntax that works for every linter.

## Considered options

1. **Own directive, and the native tool directives still honored**
   1. Won. One syntax for everything; existing code keeps working.
2. **Only the native tool directives**
   1. Lost. Native linters would need yet another syntax.

## Decision

Use option 1.

1. Directive forms.
   1. `// nolint:function-length,naming // reason` on the line.
   2. On its own line: applies to the next declaration or statement.
   3. `// nolint` without names: all linters (discouraged).
   4. `/* nolint:... */` also accepted, for C89 code.
2. clang-tidy and cppcheck directives still work.
   1. The tools filter those issues themselves.
3. A `nolintlint` linter reports bad directives.
   1. Unknown linter names.
   2. Directives that suppress nothing.
   3. A missing reason, when required by config.

## Consequences

### Positive

1. One syntax across all linters.

### Negative and risks

1. Next-node scope needs the syntax tree.
   1. In `tokens` mode it falls back to the next line.

### Neutral

1. Processor lives in `pkg/result/processors/nolint.go`.
