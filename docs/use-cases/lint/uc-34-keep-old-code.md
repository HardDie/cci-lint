# UC-34: Keep old code in a cleanup

**Module:** `pkg/gitdiff`, `pkg/commands`
**Status:** Implemented
**Actors:** Developer, coding agent
**Goal:** Fixing issues of a branch does not rewrite older code
**Preconditions:** The work of the branch is committed

## Main scenario (happy path)

1. User fixes issues in the working tree.
2. User runs `cci-lint run --new-from-merge-base=origin/develop --keep-old-code`.
3. cci-lint reports the issues in changed lines, as in UC-05.
4. It compares the working tree with the last commit.
5. Each changed line that is older than the branch is reported as `old-code`.
6. The issue names the lines to restore; exit 1.

## Alternative scenarios and errors

* **1a. New lines between old ones:** No issue.
* **1b. Old lines moved to another function or file:** No issue, also with another indentation.
* **1c. Old file deleted:** An issue names it.
* **2a. The cleanup is committed:** `--keep-old-code=<rev>` names the last commit of the work.
* **2b. No `--new-from-merge-base` or `--new-from-rev`:** Exit 3 with the reason.
* **2c. Revision not found:** Exit 3 with the git error.
* **2d. `--fix` is on:** The check runs after the fixes.

## Postconditions

* No file is changed by the check.
