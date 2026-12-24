# 4. Tool provisioning: doctor

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Results must not depend on the tool versions a machine happens to have.
   1. clang-tidy check sets differ between LLVM releases.
   2. cppcheck findings differ between releases.
2. Users should not install tools by hand.
3. Sources found during research.
   1. `cpp-linter/clang-tools-static-binaries`.
      1. clang-format, clang-tidy, clang-query, clang-apply-replacements.
      2. clang-include-cleaner and clangd from LLVM 18.
      3. LLVM 12 to 23 (rolling window).
      4. linux, macos, windows; amd64 and arm64.
      5. `SHA512SUMS` per release and build provenance attestations.
      6. No `clang` compiler binary.
   2. cppcheck publishes a Windows installer.
      1. No official portable Linux or macOS binaries were found.

## Considered options

1. **Pinned static binaries in a user cache**
   1. Won. Reproducible, offline after first run, no package manager.
2. **Delegate to mise**
   1. Lost. Forces mise on every user.
3. **Detect and print install hints**
   1. Lost. Versions drift between machines and CI.

## Decision

Use option 1.

1. A tool manifest is embedded in the binary.
   1. Per tool: version, URL template, SHA-512 per OS and arch.
   2. Updated by a script; never edited by hand.
2. Cache directory: `os.UserCacheDir()/cci-lint/tools/<tool>/<version>/`.
   1. Override: `CCI_LINT_TOOLS_DIR`.
3. Commands.
   1. `cci-lint doctor`: report tools, versions, paths, status.
   2. `cci-lint doctor --install`: download missing pinned tools.
   3. `cci-lint run` installs missing tools when `tools.auto-install: true`.
4. Every download is checksum-verified before it is marked executable.
5. Per-tool source in config.
   1. `managed` (default): pinned binary from the cache.
   2. `system`: first match on `PATH`, version checked against a range.
   3. `path`: an explicit binary.
6. Sources.
   1. LLVM tools: `cpp-linter/clang-tools-static-binaries`.
   2. cppcheck: a sibling repo `HardDie/cci-lint-tools`.
      1. GitHub Actions builds static cppcheck per OS and arch.
      2. Publishes `SHA512SUMS` and attestations.
   3. Full `clang` for the semantic layer: deferred ([002](002-syntax-tree-source.md)).
7. Mirrors: `CCI_LINT_TOOLS_MIRROR` replaces the URL host.
   1. Needed for air-gapped CI.

## Consequences

### Positive

1. Same tool versions on laptops and in CI.
2. One binary is the only install step.

### Negative and risks

1. We now maintain cppcheck builds.
2. A third-party binary source is a supply-chain dependency.
   1. Mitigated by pinned SHA-512 and attestation checks.
3. First run downloads tens of MB.

### Neutral

1. GCC is never downloaded; compiler warnings use the user's compiler.
