# External tools

clang-tidy, clang-format, clang-include-cleaner and cppcheck are pinned: the same versions run on every machine.
cci-lint downloads them on first use and checks their SHA-512.

```sh
cci-lint doctor              # tools, versions and paths
cci-lint doctor --install    # download them now
```

| Variable | Meaning |
|---|---|
| `CCI_LINT_TOOLS_DIR` | Where the tools are kept; an absolute path |
| `CCI_LINT_TOOLS_MIRROR` | Server that replaces the host in the URLs |

## Your own tools

```yaml
version: "1"
tools:
  auto-install: false
  clang-tidy:
    source: system    # the one on PATH
  cppcheck:
    source: path
    path: tools/bin/cppcheck
```

Compiler warnings always use your compiler: cci-lint downloads none.

## Time limits

```yaml
version: "1"
tools:
  timeout: 5m         # for one process, which usually checks one file
  clang-tidy:
    timeout: 10m
```

A process that takes longer is killed. The other issues are printed, and the exit code is 4.
