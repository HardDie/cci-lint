# UC-05: Lint only new code

**Module:** `pkg/result/processors`
**Status:** Implemented
**Actors:** Developer, CI job on a pull request
**Goal:** Only issues in changed lines are reported
**Preconditions:** Project is a git repository

## Main scenario (happy path)

1. User runs `cci-lint run --new-from-rev=origin/main`.
2. cci-lint reads the diff against that revision.
3. Linters run on the changed files.
4. Issues outside changed lines are dropped.

## Alternative scenarios and errors

* **2a. Revision not found:** Exit 3 with the git error.
* **1a. `--new-from-patch=file.diff`:** The patch replaces the git diff.
* **1b. `--new`:** Uncommitted changes are used, untracked files included.
* **1c. `--new-from-merge-base=main`:** Changes since the merge base with `main`.
* **1d. `--staged` from a pre-commit hook:** Only staged changes are used.
* **1e. `--whole-files`:** All issues in changed files are kept.
* **3a. Only a header changed:** One source that includes it is linted; issues are kept only in the header's changed lines.
* **2b. Shallow clone lacks the revision:** Exit 3 with a hint to fetch more history.
* **2c. `git` not installed:** Exit 3 with the reason; `--new-from-patch` still works.
* **2d. Nothing changed:** No linter runs; exit 0.
* **4a. Code does not compile:** The error is reported, wherever it is.
* **4b. A changed line is in a badly formatted block:** The formatter's issue is on that line.
* **4c. The same with `--fix`, and the block starts in old code:** The issue stays; the code is not changed.

## Postconditions

* Old code can stay as is while new code is clean.
