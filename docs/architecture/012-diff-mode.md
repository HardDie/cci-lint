# 12. Diff mode: lint only changed code

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Legacy projects have thousands of existing issues.
   1. Adoption must not need a big cleanup first.
   2. Rule: new and changed code is clean; old code waits.
2. golangci-lint has the same feature.
   1. `--new`, `--new-from-rev`, `--new-from-patch`, `--new-from-merge-base`.
   2. `--whole-files`: all issues in changed files.
3. C/C++ adds a problem Go does not have.
   1. A header change affects every TU that includes it.
   2. Tools lint TUs, not single headers.
4. Running tools on unchanged files wastes time.
   1. clang-tidy costs seconds per TU.

## Considered options

1. **Select changed files and their TUs, then filter issues by changed lines**
   1. Won. Fast, and correct for header changes.
2. **Lint everything, then filter issues**
   1. Lost. Correct, but as slow as a full run.
3. **Baseline file of known issues**
   1. Lost for now. Breaks when lines move; needs a committed file.
   2. May come later as a separate feature.

## Decision

Use option 1.

1. Modes (CLI flag and `issues.*` key).
   1. `--new`: uncommitted changes, staged and untracked included.
   2. `--new-from-rev=<rev>`: changes since a revision.
   3. `--new-from-merge-base=<branch>`: changes since the merge base; best for pull requests.
   4. `--new-from-patch=<file>`: changes from a unified diff.
   5. `--staged`: index only; for pre-commit hooks.
2. `--whole-files`: keep all issues in changed files, not only changed lines.
3. Step 1: file selection.
   1. Changed sources are linted.
   2. A changed header selects one TU that includes it.
      1. A changed source if possible, else the first one.
      2. The include graph is a text scan with each source's flags.
      3. All TUs would make a change of a common header a full run.
   3. Per-file linters (native tokens and syntax) run on changed headers directly.
4. Step 2: issue filter.
   1. Hunks come from `git diff -U0`.
   2. An issue is kept if its line is in an added or changed hunk.
   3. Renames are followed.
5. Git access through the `git` binary.
   1. Uses the user's git config; fast on big repos.
   2. Diff modes fail with exit 3 when `git` is missing.
   3. `--new-from-patch` works without it.
6. Integration helpers.
   1. `.pre-commit-hooks.yaml` with a hook that runs `cci-lint run --staged`.
   2. GitHub Actions example with `--new-from-merge-base=origin/main`.
   3. Examples are in `docs/examples/`.
7. Details.
   1. `--new` without changes reports nothing.
      1. golangci-lint falls back to the last commit there.
   2. `--staged`: lines edited again after `git add` are left out.
      1. The tools read the working tree.
   3. Issues about a whole old file are old, unless line 1 changed.
   4. `typecheck` is always kept: that code was not checked.
   5. Nothing changed: exit 0, no tools are downloaded.
   6. A flag replaces the diff mode of the config.
   7. An issue of a formatter is about all lines it would change.
      1. It is kept if one of them changed, and moves to that line.
      2. If it starts in old code, `--fix` leaves it alone.
   8. `--keep-old-code` reports edits of old code: [022](022-keep-old-code.md).

## Consequences

### Positive

1. New projects adopt cci-lint on day one, whatever the old issue count.
2. PR runs are as fast as the change is small.

### Negative and risks

1. An issue caused by a change but reported on an unchanged line is dropped.
   1. Example: a removed call makes an old function unused.
   2. `--whole-files` or a periodic full run catches it.
3. A header issue that only other TUs show is missed.
   1. A periodic full run catches it.
2. Shallow CI clones may lack the base revision.
   1. Error message tells the user to fetch more history.

### Neutral

1. Result cache ([ROADMAP](../ROADMAP.md) stage 12) makes the selection step cheaper later.
