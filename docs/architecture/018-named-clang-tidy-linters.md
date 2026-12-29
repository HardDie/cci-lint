# 18. Named linters for checks of clang-tidy

* **Status:** Accepted
* **Date:** 2026-12-28
* **Authors:** @HardDie

---

## Context

1. Most linters have a name and settings of their own.
2. The `clang-tidy` linter has check names and `check-options` instead.
   1. Users must know clang-tidy to read the config.
   2. All its issues have one linter name.
   3. So `enable`, `nolint` and exclusions can't tell its checks apart.
3. clang-tidy 23.1 has about 600 checks, many of them aliases.
4. Many checks need types, which tree-sitter does not give ([002](002-syntax-tree-source.md)).

## Considered options

1. **Named linters that share one clang-tidy process per file**
   1. Won. Clear names, precise results, no extra run time.
2. **One process per named linter**
   1. Lost. Each one parses the file again.
3. **Native linters for all of them**
   1. Lost. Types and macros would be guessed.
4. **One linter for every check**
   1. Lost. Hundreds of names, and aliases report the same twice.

## Decision

Use option 1.

1. The table is `clangtidy.NamedChecks`.
   1. Per linter: name, description, check, options.
   2. The registry is built from it.
2. A linter stands for a problem, not for a check.
   1. Its name says what it reports.
   2. A check belongs to one linter: it has one set of options per process.
3. `clangtidy.Merge` makes one linter of all enabled ones, `clang-tidy` too.
4. Issues of a named linter.
   1. They have its name, and no name of a check in the text.
   2. If aliases report the same, the named linter gets the issue.
   3. `NOLINT(check)` still works.
   4. They keep the labels of coding standards that the check has.
5. Settings.
   1. Only `linters.settings.<name>` counts.
   2. `.clang-tidy` files and `clang-tidy.check-options` do not.
   3. A warning names settings of `clang-tidy` that have no effect.
6. Without the `clang-tidy` linter no `.clang-tidy` file is read.
7. With it, there is one process, and one exception.
   1. A `.clang-tidy` may have options of `identifier-naming`.
   2. clang-tidy can't take them back: an empty prefix is still a style.
   3. Then named linters get a second process per file.
8. Named linters are in no group.
   1. Presets or `linters.enable` turn them on.
9. The presets `idtech`, `google` and `linux-kernel` use them.
   1. They no longer enable `clang-tidy`; the `standard` group does.
10. The CERT presets still use `clang-tidy.checks`.
11. `clang-tidy` stays for checks without a named linter.
12. `compiler-warnings` keeps its flags for now.
13. More linters, for C code styles.
    1. `one-declaration`, `init-variables`, `reserved-names`, `const-parameter`.
    2. `internal-linkage`, `unused-result`, `thread-unsafe-calls`.
    3. `unchecked-conversion`, `constant-if-directive`, `include-cycle`.
14. Repeated includes stay with the native `include-order`.
15. cppcheck has named linters too: [019](019-named-cppcheck-linters.md).
16. Linters for bugs, and several checks per linter: [020](020-rules-not-tools.md).

## Consequences

### Positive

1. One config style for native linters and checks of clang-tidy.
2. A new named linter is a table entry, its schema and its reference.
3. Presets find the same as before.

### Negative and risks

1. `nolint:clang-tidy` does not cover issues that moved to a named linter.
2. `disable: [clang-tidy]` does not turn named linters off.
3. `check-options` that changed a preset's names must move to `identifier-naming`.
4. `show-timing` has one line for the shared process.
5. `ExcludeHeaderFilterRegex` of a `.clang-tidy` still applies in a shared process.
6. With `default: none`, the three presets no longer run the default checks of `clang-tidy`.

### Neutral

1. Hungarian notation of names is only in `check-options`.
