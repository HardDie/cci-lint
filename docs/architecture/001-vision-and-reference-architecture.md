# 1. Vision and reference architecture

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. C and C++ have strong analysis tools, but no single runner.
   1. clang-tidy, cppcheck, clang-format, compiler warnings.
   2. Each has its own config, output format and suppression syntax.
2. Go solved the same problem with golangci-lint.
   1. One binary, one config file, one output.
   2. Many linters behind one registry.
3. cci-lint is that runner for C and C++.

## Considered options

1. **Copy golangci-lint's structure and adapt it to C/C++**
   1. Won.
   2. Proven layout; contributors who know golangci-lint feel at home.
2. **Design a new layout from scratch**
   1. Lost. No gain, and loses the familiar mental model.
3. **Thin shell script around existing tools**
   1. Lost. No unified config, results, suppression or caching.

## Decision

Use option 1.

1. Written in Go; shipped as one binary per OS and arch.
2. Config file: `.cci-lint.yml` ([006](006-config-format.md)).
3. Package layout mirrors golangci-lint v2.

```text
cmd/cci-lint/            main.go
pkg/
  commands/              cobra commands: run, fmt, linters, config, doctor, compdb, custom, version, cache
  config/                config structs, loader, settings per linter
  exitcodes/             process exit codes
  fsutils/               path helpers, line cache
  logutils/              leveled logging
  timeutils/             stopwatch, timing report
  report/                data for --show-stats and JSON report
  lint/
    linter/              Linter interface and linter.Config builder
    lintersdb/           registry: builder_linter.go, plugins, validator
    runner.go            schedules linters, collects issues
  ccanalysis/            analyzer framework (golangci: goanalysis)
  ccsyntax/              tokens + syntax tree behind an interface
  cclinters/<name>/      one package per linter (golangci: golinters)
  ccformatters/<name>/   clang-format and friends (golangci: goformatters)
  compdb/                compile_commands.json loader, fallback, generators
  tools/                 doctor: manifest, download, verify, cache
  result/
    issue.go             Issue type
    processors/          nolint, exclusions, uniq, max-same, sort, diff, severity, fixer
  printers/              text, json, tab, sarif, checkstyle, junit-xml, code-climate, html, teamcity
jsonschema/              cci-lint.jsonschema.json
test/                    integration and e2e tests, testdata projects
docs/                    ADRs, use cases, wiki
```

4. Pipeline of one `cci-lint run`.
   1. Load config.
   2. Discover files; load the compilation database ([003](003-compilation-database.md)).
   3. Ensure tools via doctor ([004](004-tool-provisioning-doctor.md)).
   4. Run enabled linters in parallel.
   5. Pass issues through processors.
   6. Print through printers; set the exit code.
5. Two kinds of linters ([005](005-linter-api-and-registry.md)).
   1. Native: Go analyzers over tokens or syntax tree.
   2. External: wrapped tools whose output is parsed into issues.
6. Go module path: `github.com/HardDie/cci-lint`.

## Consequences

### Positive

1. A known architecture shortens design time.
2. Linters from golangci-lint map to C/C++ analogs (see [ROADMAP](../ROADMAP.md)).

### Negative and risks

1. Some golangci-lint ideas do not fit C/C++.
   1. Go plugins (`.so`) are dropped ([005](005-linter-api-and-registry.md)).
   2. Packages become translation units and headers.

### Neutral

1. Names use a `cc` prefix where golangci-lint uses `go`.
