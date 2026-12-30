# Only new code

An old project can have thousands of issues. These modes report only the ones on changed lines.

```sh
cci-lint run --new                                  # uncommitted changes
cci-lint run --staged                               # for a pre-commit hook
cci-lint run --new-from-rev=HEAD~3                  # since a revision
cci-lint run --new-from-merge-base=origin/main      # for a pull request
cci-lint run --new-from-patch=changes.diff          # from a file, without git
```

`--whole-files` reports all issues of the changed files.

The clone needs the history up to the revision. In GitHub Actions, set `fetch-depth: 0`.

## Keep old code as it is

Whoever fixes the issues of a branch, a coding agent above all, may also restyle the code around them. `--keep-old-code` reports that. Commit the work, fix the issues, then run:

```sh
cci-lint run --new-from-merge-base=origin/develop --keep-old-code
```

```text
src/a.c:12: code from before the branch was changed: restore lines 12-14 of HEAD:src/a.c (old-code)
```

It compares the working tree with the last commit. `git show HEAD:src/a.c` prints the file to restore from.

| Change since the commit | |
|---|---|
| Lines that the branch added or changed | fine |
| New lines, also between old ones | fine |
| Old lines moved to another function or file, also with another indentation | fine |
| Old lines edited, reformatted, indented in place or removed | reported |

- If the fixes are committed too, name the last commit of the work: `--keep-old-code=HEAD~1`. Without it a clean working tree has nothing to report.
- If the work is not committed, take a snapshot before you fix anything. It changes neither files nor branches:

  ```sh
  work=$(git stash create)
  # fix the issues
  cci-lint run --new-from-merge-base=origin/develop --keep-old-code="${work:-HEAD}"
  ```

- `nolint` and exclusions do not hide these issues.
