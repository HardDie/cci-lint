# cci-lint

A fast linters runner for C and C++, in the spirit of golangci-lint.

One binary. One config file. One output.
It runs clang-tidy, cppcheck, clang-format, compiler warnings and its own native linters.

> Status: design phase. See [docs/ROADMAP.md](docs/ROADMAP.md).

## Planned usage

```sh
cci-lint doctor --install        # fetch pinned clang-tidy, clang-format, cppcheck
cci-lint compdb detect           # how to get compile_commands.json for your build
cci-lint run                     # lint the project
cci-lint run --new-from-rev=origin/main
cci-lint fmt                     # format with clang-format
cci-lint linters                 # list linters
```

## Docs

* [Roadmap](docs/ROADMAP.md)
* [Architecture decisions](docs/architecture/INDEX.md)
* [Use cases](docs/use-cases/INDEX.md)
