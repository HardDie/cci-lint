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
   1. Per tool: releases, and files per OS and arch.
   2. Updated by a script; never edited by hand.
   3. Per file: URL, SHA-512, size, archive type, path.
   4. The newest release of the three newest major versions is pinned.
   5. Script: `mise run generate:tools`.
      1. `SHA512SUMS` is compared with the digest from the GitHub API.
      2. Its build provenance is verified when `gh` is installed.
2. Cache directory: `os.UserCacheDir()/cci-lint/tools/<tool>/<release>/<os>-<arch>/`.
   1. Override: `CCI_LINT_TOOLS_DIR`.
   2. It must be an absolute path.
   3. The platform is in the path, so systems can share a cache.
   4. Old releases stay until cache cleanup exists (Stage 12).
3. Commands.
   1. `cci-lint doctor`: report tools, versions, paths, status.
   2. `cci-lint doctor --install`: download missing pinned tools.
   3. `cci-lint run` installs missing tools when `tools.auto-install: true`.
4. Every download is checksum-verified before it is marked executable.
5. Per-tool source in config.
   1. `managed` (default): pinned binary from the cache.
   2. `system`: first match on `PATH`, version checked if one is set.
   3. `path`: an explicit binary.
   4. `version` is a full version or its leading part: `23`, `23.1`.
      1. It must be quoted: YAML reads 23.10 as 23.1.
      2. Ranges such as `>=18` are not supported.
   5. `system` tries the exact name only, not `clang-tidy-18`.
   6. A program in the current directory is never used for `system`.
   7. `path` lets a project choose a program that cci-lint runs.
      1. Check the config before linting untrusted code.
6. Sources.
   1. LLVM tools: `cpp-linter/clang-tools-static-binaries`.
   2. cppcheck: a sibling repo `HardDie/cci-lint-tools`.
      1. GitHub Actions builds static cppcheck per OS and arch.
      2. Publishes `SHA512SUMS` and attestations.
      3. A new version: change `cppcheck.env` there and push a tag.
      4. The workflow creates the release; never create it by hand.
   3. Full `clang` for the semantic layer: deferred ([002](002-syntax-tree-source.md)).
7. Mirrors: `CCI_LINT_TOOLS_MIRROR` replaces the URL host.
   1. Needed for air-gapped CI.
   2. It replaces scheme, host and port; its path goes in front.
   3. Plain `http` is fine: the hash is pinned.
8. Installing a release.
   1. Files are verified first, then unpacked in a temp dir of the cache.
   2. One rename publishes the release; a partial one is never visible.
   3. Two processes may install at once.
   4. A wrong hash is not retried; network errors and 5xx are.
   5. Archives with paths or links that lead outside are rejected.
9. clang-tidy and clang-include-cleaner need clang's own headers.
   1. They are a second file of the build, unpacked next to `bin/`.
10. Statuses in `doctor`.
    1. `ok`.
    2. `missing`: managed, not installed.
    3. `unsupported`: no managed build for this platform.
    4. `warning`: it runs, but with another or an unknown version.
    5. `error`: not found, does not start, or the version is not pinned.
11. `doctor` exits 3 in two cases.
    1. An install failed; the other tools are still installed.
    2. A tool named in the config or on the command line is unusable.
       1. `missing` counts only with `auto-install: false`.
       2. Defaults ask for all tools, so they never cause it.
12. Tools in `run`.
    1. A linter declares them with `WithTools`.
    2. Only tools of enabled linters are looked at.
    3. All are checked before the first download.
    4. Downloads count against `run.timeout`: it limits the whole run.
       1. `doctor --install` has no timeout.
    5. `auto-install` is on by default.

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
