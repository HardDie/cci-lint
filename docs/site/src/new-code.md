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
