# cci-lint

A fast linters runner for C and C++, in the spirit of [golangci-lint](https://github.com/golangci/golangci-lint).

One binary. One config file. One output.
It runs clang-tidy, cppcheck, clang-format, compiler warnings and its own native linters.

> Status: early development. See [docs/ROADMAP.md](docs/ROADMAP.md).

## Install

```sh
# Linux, macOS, Git Bash
curl -sSfL https://raw.githubusercontent.com/HardDie/cci-lint/main/install.sh | sh -s -- -b ~/.local/bin

# Homebrew
brew tap HardDie/cci-lint https://github.com/HardDie/cci-lint
brew install HardDie/cci-lint/cci-lint

# Scoop
scoop bucket add cci-lint https://github.com/HardDie/cci-lint
scoop install cci-lint/cci-lint

# Docker, with all tools inside
docker run --rm -v "$PWD:/src" ghcr.io/harddie/cci-lint cci-lint run

# From source; needs a C compiler
go install github.com/HardDie/cci-lint/cmd/cci-lint@latest
```

## Usage today

```sh
cci-lint run                     # lint the working directory, recursively
cci-lint run src/ include/...    # lint some paths
cci-lint run --fix               # also repair what can be repaired
cci-lint run --output.json.path=stdout
cci-lint fmt                     # format the code (formatters.enable)
cci-lint fmt --diff              # show the changes only
cci-lint linters                 # list enabled and disabled linters
cci-lint config verify           # validate .cci-lint.yml
cci-lint doctor                  # show external tools and their versions
cci-lint doctor --install        # fetch pinned clang-tidy, clang-format, cppcheck and others
cci-lint cache status            # results kept from earlier runs; "cache clean" deletes them
cci-lint compdb detect           # how to get compile_commands.json for your build
cci-lint compdb wrap -- make     # record it from a build
cci-lint compdb synth            # write it from the flags in the config
```

Linters: `clang-tidy`, `compiler-warnings`, `cppcheck` and `line-length` by default; `include-cleaner` on request.
Native linters need no tools and no build: try `cci-lint run --default=fast`.
They check function size and complexity, include guards, unsafe functions, spelling, white space and more.
The first run downloads the pinned tools. For good results, give it a `compile_commands.json`.
Third-party directories and generated files are skipped by default; `-v` lists them.
All config keys are listed in [.cci-lint.reference.yml](.cci-lint.reference.yml).

Exit codes: 0 clean, 1 issues found, 3 failure, 4 timeout, 5 no sources, 6 no config file.

## Presets

```yaml
presets: [idtech]    # id Software style, as in Doom 3; or google
```

A preset sets linters, their settings and the format. Your own config wins over it.

Coding standards: `misra-c-2012`, `cert-c`, `cert-c-recommendations`, `linux-kernel`.
Issues then name the rule, such as `[CERT EXP33-C]`. A clean run is not a proof of compliance:
`cci-lint standards coverage cert-c` tells which rules are checked and which need a review.

## Reports

```sh
cci-lint run --output.sarif.path=cci-lint.sarif          # GitHub code scanning
cci-lint run --output.code-climate.path=gl-code-quality-report.json    # GitLab
cci-lint run --output.html.path=report.html --output.text.path=stdout
cci-lint run --show-stats --show-timing                  # issues and time per linter
```

Also `tab`, `json`, `checkstyle`, `junit-xml` and `teamcity`.

## Only new code

```sh
cci-lint run --new                                  # uncommitted changes
cci-lint run --staged                               # for a pre-commit hook
cci-lint run --new-from-merge-base=origin/main      # for a pull request
```

Add `--keep-old-code` to the last one while you fix issues of a committed change: it reports edits of lines that are older than the branch. [More](https://harddie.github.io/cci-lint/new-code.html)

Ready to copy: [pull request workflow](docs/examples/github-actions-pr.yml), [pre-commit config](docs/examples/pre-commit-config.yaml).

## Coding agents

A [skill](skills/cci-lint/SKILL.md) teaches Codex, Cursor, Claude Code and others to install cci-lint, set it up in your project, lint each change and upgrade it:

```sh
npx skills add HardDie/cci-lint                       # any agent

claude plugin marketplace add HardDie/cci-lint        # or as a plugin of Claude Code
claude plugin install cci-lint@cci-lint
```

Then ask the agent: "set up cci-lint in this project". More ways are in the [guide](https://harddie.github.io/cci-lint/agents.html).

## Silence an issue

```c
strcpy(a, b); // nolint:banned-api // the length is checked above
```

Rules for paths, linters and texts go into `linters.exclusions` in the config.
By default a run shows 3 equal issues and 50 per linter; `--max-same-issues=0 --max-issues-per-linter=0` shows all.

## Docs

* [User guide](https://harddie.github.io/cci-lint/)
* [Roadmap](docs/ROADMAP.md)
* [Architecture decisions](docs/architecture/INDEX.md)
* [Use cases](docs/use-cases/INDEX.md)

## License

[GPL-3.0](LICENSE). It covers cci-lint itself, not the code you lint.
