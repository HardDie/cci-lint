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
    generated: lax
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

## Consequences

### Positive

1. golangci-lint users can read it at once.
2. One file controls tools, flags, linters and output.

### Negative and risks

1. Two sources of truth for clang-tidy (`.clang-tidy` and our settings).
   1. Rule: our settings are added after `.clang-tidy`, so they win.

### Neutral

1. `version: "1"` allows a later breaking migration (`cci-lint migrate`).
