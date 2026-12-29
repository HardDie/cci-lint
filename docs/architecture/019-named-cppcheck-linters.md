# 19. Named linters for messages of cppcheck

* **Status:** Accepted
* **Date:** 2026-12-29
* **Authors:** @HardDie

---

## Context

1. `cppcheck` has groups of messages, not single checks.
2. Rules of a code style need the group `style`.
   1. It has about 100 messages at once.
   2. It also turns on `warning`, `performance` and `portability`.
   3. Users must then suppress messages by id.
3. Checks of clang-tidy already have linters of their own ([018](018-named-clang-tidy-linters.md)).

## Considered options

1. **Named linters that share one cppcheck process per file**
   1. Won. The same config style as in ADR 018.
2. **One process per named linter**
   1. Lost. Each one analyzes the file again.
3. **Only `cppcheck.enable` and `suppress`**
   1. Lost. Users must know the ids of cppcheck.

## Decision

Use option 1.

1. The table is `cppcheck.NamedChecks`.
   1. Per linter: name, description, ids of messages.
   2. A linter stands for a problem and may have several ids.
   3. An id belongs to one linter.
2. The linters for style.
   1. `const-variable`, `shadowed-names`, `variable-scope`.
   2. `unused-value`, `unused-member`, `unused-function`.
   3. `constant-condition`, `repeated-expressions`, `unreachable-code`.
   4. `ternary-parentheses`.
   5. Linters for bugs: [020](020-rules-not-tools.md).
3. `cppcheck.Merge` makes one linter of all enabled ones, `cppcheck` too.
4. cppcheck can't enable a single message.
   1. Named linters turn on `style`; cci-lint drops the rest.
   2. The `cppcheck` linter still shows only its own groups.
5. `unused-function` needs only the process for all files.
6. Issues have the name of the linter, and no id in the text.
   1. They keep the labels of coding standards that the id has.
7. Settings of `cppcheck` do not change named linters.
   1. `suppress` of their ids has no effect, with a warning.
   2. `inconclusive` is the exception: it is for the whole process.
8. Without the `cppcheck` linter, a file that cppcheck can't read is a warning.
9. Named linters are in no group.
10. Errors and warnings, such as `memleak`, have linters too: [020](020-rules-not-tools.md).
11. Messages that need `--inconclusive` get no linter.
    1. One example is `funcArgNamesDifferent`.
    2. The flag is for the whole process.

## Consequences

### Positive

1. A style rule from cppcheck is one name in `enable`.
2. No list of suppressed ids in the config.

### Negative and risks

1. `style` takes about 60 % more CPU time; measured on 40 files of Quake and Doom.
2. `nolint:cppcheck` does not cover issues that moved to a named linter.
3. An id that a new cppcheck renames is lost; an integration test checks them.

### Neutral

1. `const-parameter` has a part in both tools: [020](020-rules-not-tools.md).
