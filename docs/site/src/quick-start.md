# Quick start

Native linters need no setup. Try them in your project:

```sh
cci-lint run --default=fast
```

Then run the default set, with clang-tidy, cppcheck and compiler warnings:

```sh
cci-lint run
```

The first run downloads the [pinned tools](tools.md).
For good results these linters need the [compiler flags](compiler-flags.md) of your project.

More to try:

```sh
cci-lint run src/ include/...    # some paths only
cci-lint run --fix               # also repair what can be repaired
cci-lint fmt --diff              # what the formatter would change
cci-lint linters                 # enabled and disabled linters
```

By default a run shows 3 equal issues and 50 per linter.
`--max-same-issues=0 --max-issues-per-linter=0` shows all.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | No issues |
| 1 | Issues found |
| 3 | Failure |
| 4 | Timeout |
| 5 | No source files |
| 6 | No config file |

## Later runs

cci-lint keeps the results of files that did not change, also of their headers and settings.
`run --no-cache` checks everything again; `cci-lint cache clean` deletes the results.
