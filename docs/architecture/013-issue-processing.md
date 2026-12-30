# 13. Issue processing order

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Linters report everything they find; users see a part of it.
2. The steps between depend on each other.
   1. A directive for a hidden issue must not look unused.
   2. A limit must not hide what `--fix` could repair.
3. golangci-lint has a similar chain of processors.

## Considered options

1. **One fixed order, small processors**
   1. Won. Each step is testable alone; the order is in one place.
2. **Filters inside the linters**
   1. Lost. Every linter would repeat them.

## Decision

Use option 1.

1. The order, in `pkg/commands/pipeline.go`.
   1. `nolint` directives, and the issues of `nolintlint`.
   2. `linters.exclusions`: `paths`, then `rules`.
   3. Diff mode ([012](012-diff-mode.md)).
   4. Sort by file, line, column, linter, text.
   5. One `typecheck` issue per position.
   6. `--fix`.
   7. `issues.uniq-by-line`.
   8. `issues.max-same-issues`.
   9. `issues.max-issues-per-linter`.
   10. `severity`.
   11. Paths relative to the working directory.
   12. Issues of `--keep-old-code` join before `severity`: [022](022-keep-old-code.md).
2. Paths are absolute until the last step.
   1. Regexes in the config see them relative to the config's directory.
3. Defaults follow golangci-lint.
   1. 50 issues per linter, 3 with the same text, 1 per line.
   2. On one line an error wins; else the first linter by name.
   3. A warning says how many issues a limit has hidden.
   4. `uniq-by-line` hides without a word: the next run shows the rest.
4. Exclusion rules need two fields or more.
   1. `path` and `path-except` count as one.
   2. A linter alone belongs in `linters.disable`.
   3. A path alone belongs in `exclusions.paths`.
5. Generated files.
   1. They are not linted, so there is nothing to filter.
   2. Tools do see them in includes; `Context.Reportable` drops those issues.
6. Fixes.
   1. Linters give edits; only `processors.Fixer` writes files.
   2. A fix changes the file of its issue only.
   3. clang-tidy fixes come from `--export-fixes`; those of notes are ignored.
   4. A file changed during the run is left alone.
   5. Formatter hunks that move text share one fix.
   6. Files that fixes changed are formatted again.
      1. clang-tidy inserts braces without indentation.
      2. Not in diff mode: old code must stay as it is.
7. `severity.default: "@linter"` keeps the severity of the linter.
   1. The exit code does not depend on severity.

## Consequences

### Positive

1. First runs on old code stay readable.

### Negative and risks

1. Default limits hide issues in CI too.
   1. `--max-same-issues=0 --max-issues-per-linter=0` shows all.

2. A clang-tidy fix may break odd code, such as a macro defined twice.
   1. Review the diff after `--fix`, as with clang-tidy itself.

### Neutral

1. `--fix` works on all issues, before any limit.
