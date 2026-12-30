# 20. The config names rules, not tools

* **Status:** Accepted
* **Date:** 2026-12-29
* **Authors:** @HardDie

---

## Context

1. A user enables rules. Which tool checks them does not matter.
2. Named linters ([018](018-named-clang-tidy-linters.md), [019](019-named-cppcheck-linters.md)) covered style only.
   1. Checks for bugs still needed `clang-tidy` and `cppcheck` in `enable`.
3. Both tools look for the same bugs, and each finds some that the other misses.
4. When checks move to linters, some may get lost without anyone noticing.

## Considered options

1. **One linter per rule, checked by all tools that can**
   1. Won. The config has only rules, and nothing found is lost.
2. **One tool per rule**
   1. Lost. It misses what only the other tool finds.
3. **Aliases for groups of checks**
   1. Lost. `nolint` and exclusions would still need names of tools.

## Decision

Use option 1.

1. A linter with the same name in both tables is one linter.
   1. The tables are `clangtidy.NamedChecks` and `cppcheck.NamedChecks`.
   2. `linter.Combine` joins the parts, `linter.Split` takes them apart to run.
   3. The description is in the table of clang-tidy.
2. Two tools, one rule, one line: one issue.
   1. The processor `uniq_by_tool` does it, also with `uniq-by-line: false`.
   2. The text of clang-tidy wins; the labels of standards of both stay.
   3. The higher severity wins.
3. A check may find several kinds of problems.
   1. `unix.Malloc` finds leaks, uses after free and bad frees.
   2. Then the text of the message decides which linter gets it.
4. No check gets lost.
   1. Each message of cppcheck and each default check of clang-tidy is in a table.
   2. Or it is in `withoutLinter`, with the reason.
   3. `TestIntegration_NoMessageIsLost` and `TestIntegration_NoCheckIsLost` ask the real tools.
   4. `TestIntegration_NamedFindAll` compares the issues with those of the tools.
   5. `cppcheck --errorlist` is not complete: `TestIsKnown_NotInErrorList` has the rest.
5. A message that is in no list is still an issue.
   1. It has the name of the tool and of the message.
   2. It is marked `[no rule for this message yet]`, yellow on a terminal.
   3. `uniq-by-line` does not hide it, and a warning lists all such messages.
   4. JSON has the field `NoRule`.
6. The linters `clang-tidy` and `cppcheck` stay.
   1. They are for a project's own `.clang-tidy` and for other checks.
   2. The group `standard` still has them.
7. Flags of `compiler-warnings` get linters later.
   1. Until then its issues show the flag, such as `-Wvla`.

## Consequences

### Positive

1. A config needs no names of tools for bugs.
2. A new version of a tool can't bring messages that nobody notices.

### Negative and risks

1. Two real problems of one rule on one line, one per tool, become one issue.
2. The same problem on two lines, one per tool, stays two issues.
3. A linter with parts in both tools needs both installed.
4. The texts of clang-tidy may change; unknown ones go to the linter without a pattern.

### Neutral

1. A `.clang-tidy` can change options of checks for bugs, if `clang-tidy` is enabled.
2. Formatters follow the same idea: [021](021-layout-formatter.md).
