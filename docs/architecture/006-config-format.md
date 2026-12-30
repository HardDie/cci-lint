# 6. Configuration file format

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. golangci-lint v2 uses `version: "2"`.
   1. Top-level keys: `version`, `linters`, `formatters`, `issues`, `output`, `run`, `severity`.
2. cci-lint needs two extra areas.
   1. Compile flags ([003](003-compilation-database.md)).
   2. Tool versions ([004](004-tool-provisioning-doctor.md)).

## Considered options

1. **golangci-lint v2 shape plus `tools` and `presets`**
   1. Won. Familiar shape; the new areas are top-level keys.
2. **Pass-through of `.clang-tidy` and cppcheck config only**
   1. Lost. No single place for enable, exclude and output.

## Decision

Use option 1.

1. File names, searched upward from the working dir.
   1. `.cci-lint.yml`, `.cci-lint.yaml`, `.cci-lint.toml`, `.cci-lint.json`.
2. JSON Schema in `jsonschema/cci-lint.jsonschema.json`.
3. Full reference in `.cci-lint.reference.yml`.
4. `cci-lint config verify` validates against the schema.
5. Existing `.clang-tidy` and `.clang-format` files are honored.
   1. cci-lint settings can point to them or override them.
6. Shape:

```yaml
version: "1"

run:
  timeout: 5m
  concurrency: 0                  # 0 = number of CPUs
  relative-path-mode: gitroot
  skip-dirs: [^tools/legacy$]     # regexes
  skip-dirs-use-default: true     # third-party dirs, see ADR 002
  headers:
    language: c                   # .h files: c | c++
    overrides:                    # first match wins
      - path: ^src/engine/
        language: c++
  compile-commands: build/compile_commands.json
  fallback:
    c-std: c99
    cxx-std: c++17
    include-dirs: [include]
    defines: [DEBUG=1]
    extra-args: []
    overrides:
      - path: ^tools/
        defines: [TOOLS]

presets: [idtech]                 # expands into linter and formatter settings

linters:
  default: standard               # standard | fast | all | none
  enable: [cppcheck, function-length]
  disable: [compiler-warnings]
  settings:
    clang-tidy:
      checks: [bugprone-*, -bugprone-easily-swappable-parameters]
      config-file: .clang-tidy
    cppcheck:
      enable: [warning, performance, portability]
    function-length:
      lines: 80
      statements: 50
  exclusions:
    generated: lax                # lax | strict | disable
    paths: [third_party/]
    rules:
      - path: _test\.c$
        linters: [function-length]

formatters:
  enable: [clang-format]
  settings:
    clang-format:
      style: file

issues:
  max-issues-per-linter: 50
  max-same-issues: 3
  new: false                      # diff mode, see ADR 012
  new-from-rev: ""
  new-from-merge-base: ""
  new-from-patch: ""
  whole-files: false
  fix: false

output:
  formats:
    text:
      path: stdout
    sarif:
      path: cci-lint.sarif
  sort-order: [file, linter]
  show-stats: true

severity:
  default: error
  rules:
    - linters: [todo-comments]
      severity: info

tools:
  auto-install: true
  clang-tidy:
    version: "21"
    source: managed               # managed | system | path
  cppcheck:
    version: "2.23.0"
```

7. Precedence: CLI flags, then config file, then defaults.
8. Path regexes use Go syntax and `/` separators.
   1. They match paths relative to the config file's directory.
   2. Without a config file, relative to the working directory.
   3. A bad regex fails `run` and `config verify`.
9. `run.compile-commands` is a file path, not a regex.
   1. Relative to the same directory as path regexes.
   2. Unset means auto-discovery ([003](003-compilation-database.md) item 5).
10. `run.fallback` flags ([003](003-compilation-database.md) item 11).
    1. `include-dirs` are relative to the same directory as path regexes.
    2. `defines` have no `-D`; `extra-args` are passed as they are.
    3. All matching `overrides` apply, in file order.
       1. This differs from `run.headers.overrides`, where the first wins.
    4. `c-std` and `cxx-std` replace the earlier value.
    5. `include-dirs`, `defines` and `extra-args` append to it.
    6. To undo a base define, add `-UNAME` to `extra-args`.
    7. Nothing is set by default, standards included.
11. `linters.settings` of external linters.
    1. `clang-tidy`: `checks`, `config-file`, `check-options`.
    2. `compiler-warnings`: `compiler`, `flags`.
    3. `cppcheck`: `enable`, `inconclusive`, `suppress`.
    4. `include-cleaner`: `unused`, `missing`, `ignore-headers`.
12. `formatters`.
    1. None is enabled by default.
    2. `clang-format`: `style`, `fallback-style`.
    3. Without a `.clang-format`, files stay as they are.
    4. `layout`: keys of our own ([021](021-layout-formatter.md)).
13. `run.macros` ([002](002-syntax-tree-source.md) item 8).
    1. `sets`: built-in lists, `windows` by default.
    2. `known`: the project's own macros.
    3. `config verify` checks both.
14. `presets` ([010](010-first-style-preset.md)).
    1. Each is a config file inside the binary: `pkg/config/presets/`.
    2. Order: defaults, presets as listed, config file, CLI flags.
    3. Tables merge key by key; other values are replaced.
    4. These lists are added to, not replaced.
       1. `enable` and `disable` of linters and formatters.
       2. `linters.exclusions.paths` and `rules`.
       3. `checks` of clang-tidy.
       4. `flags` of `compiler-warnings`.
    5. `disable` in the config beats `enable` in a preset, and the reverse.
    6. `layout.base` replaces the whole `layout` of earlier presets.
15. `-E` and `-D` beat `enable` and `disable` of the config.
16. `formatters.disable` exists for formatters that a preset enables.
17. `fallback-style` of clang-format also takes `{key: value, ...}`.
    1. A `.clang-format` still wins over it.
18. `clang-tidy.check-options` adds options of checks; they win over `.clang-tidy`.
19. `output`.
    1. Formats: `text`, `tab`, `json`, `html`, `sarif`, `checkstyle`.
    2. Also `code-climate`, `junit-xml`, `teamcity`.
    3. Names and shapes follow golangci-lint v2.
    4. `show-stats` and `show-timing` print to stderr; both are off by default.
       1. golangci-lint prints statistics to stdout by default.
    5. An issue without a severity gets the default of each format.
       1. `sarif`: warning. An error can fail GitHub's check.
       2. `code-climate`: major.
       3. `checkstyle`, `junit-xml`, `teamcity`: error, as in golangci-lint.
    6. `sort-order` and `relative-path-mode` do not exist yet.
20. `linters.custom` declares plugins ([005](005-linter-api-and-registry.md) item 26).
    1. Keys: `type`, `path`, `args`, `compiler-flags`.
    2. Also `description`, `original-url`, `settings`.
    3. A plugin runs only if `enable` names it, or with `default: all`.
21. The schema allows any well-formed linter name.
    1. The loader checks names against built-in and custom ones.
22. `run.cache` and the `timeout` keys: [016](016-result-cache.md).
23. Linters that are checks of clang-tidy: [018](018-named-clang-tidy-linters.md).
24. Linters that are messages of cppcheck: [019](019-named-cppcheck-linters.md).

## Consequences

### Positive

1. golangci-lint users can read it at once.
2. One file controls tools, flags, linters and output.

### Negative and risks

1. Two sources of truth for clang-tidy (`.clang-tidy` and our settings).
   1. Rule: our settings are added after `.clang-tidy`, so they win.

### Neutral

1. `version: "1"` allows a later breaking migration (`cci-lint migrate`).
