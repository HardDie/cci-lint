# 22. Check that a cleanup keeps old code

* **Status:** Accepted
* **Date:** 2026-12-30
* **Authors:** @HardDie

---

## Context

1. In legacy projects only the code of the task should change.
2. Diff mode ([012](012-diff-mode.md)) hides issues of old code.
   1. It does not notice when a cleanup rewrites that code.
   2. Coding agents often restyle near lines or whole functions.
3. The task itself may change old code; the cleanup after it may not.
   1. So three states count: base, finished work, now.

## Considered options

1. **Flag of `run`, a revision marks the finished work**
   1. Won. One command tells what to fix and what to restore.
2. **Command of its own**
   1. Lost. Agents would have to remember a second step.
3. **Key in the config**
   1. Lost. Before the work is committed, each change of old code would be an issue.
4. **Compare only base and now**
   1. Lost. It can't tell the task from the cleanup.

## Decision

Use option 1.

1. `--keep-old-code[=<rev>]`; the default is `HEAD`.
   1. It needs `--new-from-merge-base` or `--new-from-rev`.
   2. Another revision is for a cleanup that is committed too.
2. A line is old if it is in `<rev>` and the base has it too.
3. An old line that is changed or removed since `<rev>` is an issue.
   1. One issue per place, with the lines to restore.
   2. Deleted files count too.
4. Added lines are fine, also between old ones.
5. Moved lines are fine.
   1. Long functions may be split.
   2. The indentation may change with the move, not in place.
   3. Lines without letters or digits moved if code around them did.
6. The issues are named `old-code`.
   1. It is no linter: `nolint`, exclusions and limits don't apply.
   2. `severity` and all outputs do.
7. The check runs after `--fix`, so it covers the fixes.
8. Only files that `run` would lint count, and deleted sources.
9. The code is `gitdiff.OldCode` and `pkg/commands/oldcode.go`.

## Consequences

### Positive

1. An agent learns from the exit code that it changed too much.

### Negative and risks

1. With a clean working tree the default finds nothing.
   1. CI needs the revision of the finished work.
2. Code of the task that is edited again next to old code depends on how git aligns lines.
3. A removed line that equals an added one elsewhere counts as moved.

### Neutral

1. Nothing is restored automatically.
