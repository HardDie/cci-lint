# 9. Testing strategy

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. The project must have unit, integration and e2e tests.
2. External tool output changes between versions.
3. golangci-lint tests linters with testdata files and `// want` comments.

## Considered options

1. **Three layers with separate mise tasks**
   1. Won. Fast unit loop; slow layers run in CI.
2. **Only e2e golden files**
   1. Lost. Slow, and failures are hard to locate.

## Decision

Use option 1.

1. Unit tests.
   1. Plain `go test`; table-driven; no network, no external tools.
   2. Native analyzers use an `analysistest`-style helper.
      1. Testdata C/C++ files carry `// want "regexp"` comments.
      2. It is `pkg/ccanalysis/analysistest`.
   3. Tool output parsers use recorded output files.
2. Integration tests.
   1. Build tag `integration`.
   2. Real clang-tidy and cppcheck from the doctor cache.
   3. Pinned tool versions make the expected output stable.
   4. `mise run test:integration` runs them; CI does on 3 OS.
   5. `test/external_e2e_test.go` runs the built binary with all tools.
3. E2E tests.
   1. Live in `test/`.
   2. Build the binary, run it on fixture projects in `test/testdata/projects/`.
      1. CMake project, Make project, headers-only, broken code, id-style C.
   3. Golden output per printer: text, json, sarif.
   4. Run in CI on Linux, macOS and Windows.
4. Coverage.
   1. Reported in CI.
   2. Target for `pkg/`: 80%.

## Consequences

### Positive

1. Parser and analyzer bugs show up in unit tests.

### Negative and risks

1. A tool version bump updates golden files.
   1. A `-update` flag regenerates them.

### Neutral

1. Download tests use a local HTTP server, not the internet.
