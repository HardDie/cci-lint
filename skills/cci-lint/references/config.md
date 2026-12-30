# Config recipes

Start with the smallest config and add what the project needs. Run `cci-lint config verify` after each change.

## Contents

- Presets
- Formatting
- Compiler flags without a build
- C++ headers
- Third-party and old code
- An existing .clang-tidy
- Names
- More linters

## Presets

A preset sets linters, their settings and the format. Keys in the project's config win over it. Use one only if the project follows that style, or the user asks for it.

```yaml
version: "1"
presets: [google]
```

| Preset | Style or standard |
|---|---|
| `google` | Google C++ Style Guide |
| `idtech` | id Software, as in Doom 3 |
| `linux-kernel` | Linux kernel coding style |
| `cert-c`, `cert-c-recommendations` | SEI CERT C |
| `misra-c-2012` | MISRA C:2012; needs Python 3 |

A clean run does not prove compliance with a standard. `cci-lint standards coverage cert-c --status none` lists the rules that need a manual review; tell the user about it.

## Formatting

Only if the project has a `.clang-format`, or the user wants formatting. With a `.clang-format`:

```yaml
version: "1"
formatters:
  enable: [clang-format]
```

Without one, set the layout in the config. Take the values from the code that is there:

```yaml
version: "1"
formatters:
  enable: [layout]
  settings:
    layout:
      max-line-length: 100   # also the limit of line-length
      indent: 4
      tabs: never
      braces: linux
      pointers: right
```

Presets enable `layout`, and a `.clang-format` of the project wins there. Only one of the two formatters can be enabled. `cci-lint config clang-format > .clang-format` gives editors the same layout; run it again after a change of `layout`.

`cci-lint fmt` then rewrites files, `cci-lint fmt --diff` shows the changes, and `cci-lint run` reports unformatted places. Formatting a whole old project makes a large diff: ask first, and keep it in a commit of its own.

## Compiler flags without a build

For files that `compile_commands.json` does not cover, or when there is none:

```yaml
version: "1"
run:
  fallback:
    c-std: c11
    cxx-std: c++17
    include-dirs: [include, src]
    defines: [DEBUG=1]
```

A database from the real build is better: these flags can drift from it.

## C++ headers

`.h` files count as C. In a C++ project:

```yaml
version: "1"
run:
  headers:
    language: c++
```

## Third-party and old code

`third_party`, `vendor`, `_deps` and similar directories and generated files are skipped already; `cci-lint run -v` lists them.

```yaml
version: "1"
run:
  skip-dirs:
    - ^external/          # never lint
linters:
  exclusions:
    paths:
      - ^src/legacy/      # hide its issues
    rules:
      - path: ^tests/
        linters: [line-length]
```

For an old project with many issues, do not exclude everything. Lint only changed lines instead: `--new` locally, `--new-from-merge-base=origin/main` in CI. The debt then shrinks as the code is touched.

## An existing .clang-tidy

cci-lint reads the nearest `.clang-tidy` and `.clang-format`: keep them. Checks here are added to the ones of the file:

```yaml
version: "1"
linters:
  settings:
    clang-tidy:
      checks:
        - bugprone-*
        - -bugprone-easily-swappable-parameters
```

## Names

`identifier-naming` checks the style of names. It uses clang-tidy, so it needs compiler flags. Take the styles from the code that is there, or ask the user:

```yaml
version: "1"
linters:
  enable: [identifier-naming]
  settings:
    identifier-naming:
      function:
        case: lower_case
      struct:
        case: lower_case
        suffix: _t
      macro-definition:
        case: UPPER_CASE
```

If a linter such as `use-nullptr` or `identifier-naming` exists for a rule, use it instead of the check in `clang-tidy.checks`. `nolint` and `disable` then take its name, not `clang-tidy`. The same goes for cppcheck: prefer `const-variable`, `shadowed-names`, `unused-value` and others to its group `style`.

## More linters

`cci-lint linters` lists them. The ones marked `fast` need no compiler flags. Useful in most projects:

```yaml
version: "1"
linters:
  enable:
    - banned-api
    - function-length
    - header-guard
    - misspell
    - nolintlint
  settings:
    line-length:
      max: 100
```
