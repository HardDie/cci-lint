# 8. Build, tasks and releases

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. All local work runs through mise.
2. Releases must cover Windows, macOS and Linux.
   1. amd64 and arm64 each.
3. tree-sitter needs cgo ([002](002-syntax-tree-source.md)).
   1. Cross-compiling cgo for macOS from Linux is fragile.

## Considered options

1. **Native runners per OS in a GitHub Actions matrix**
   1. Won. No cgo cross-compilation; each runner uses its own C toolchain.
2. **Single Linux runner, cross-compile with zig as the C compiler**
   1. Lost for now. macOS targets risk link problems; kept as a fallback.
3. **Pure Go only (`CGO_ENABLED=0`)**
   1. Lost. Rules out linked tree-sitter.

## Decision

Use option 1.

1. `mise.toml` pins every dev tool.
   1. go, golangci-lint (to lint our own Go code), gotestsum, shellcheck, actionlint, mdbook.
2. mise tasks.
   1. `build`: binary into `bin/`.
   2. `test`: unit tests.
   3. `test:integration`: needs tools from doctor.
   4. `test:e2e`: runs the built binary on fixture projects.
   5. `lint`: golangci-lint on this repo.
   6. `fmt`, `generate` (schema, tool manifest), `release:snapshot`.
   7. `test:e2e:update`: rewrites e2e golden files.
   8. `ci`: lint, test, test:e2e and build, as CI runs them.
   9. `generate:tools`: the tool manifest; part of `generate`.
   10. `lint:go` and `lint:scripts`: the two parts of `lint`.
   11. `docs:build` and `docs:serve`: the docs site ([014](014-distribution-channels.md)).
3. CI workflow `ci.yml`, on push and PR.
   1. Matrix: ubuntu, macos, windows.
   2. Steps: `mise install`, `mise run lint`, `mise run test`, `mise run test:e2e`.
   3. Lint runs once, on ubuntu; tests and build run on all three.
   4. cgo is on: `CGO_ENABLED=1` in `mise.toml` `[env]`.
   5. Windows gets gcc from MSYS2 UCRT64 (`msys2/setup-msys2`).
4. Release workflow `release.yml`, on tag `v*`.
   1. Matrix of native runners, one per OS and arch.
   2. Linux builds run in an Alpine container: static musl binary.
   3. Build jobs make the archives; the final job adds `SHA256SUMS` and attests all.
   4. Upload to a GitHub release.
   5. Static Linux link flags: `-linkmode external -extldflags -static`.
   6. The steps are in the Go program `scripts/release`; it runs on every OS.
   7. Linux asks for 8 MiB of thread stack; musl gives 128 KiB by default.
   8. Linux uses the network code of Go: `-tags netgo,osusergo`.
   9. musl's allocator costs about 7% against mimalloc; accepted.
   10. macOS: 13.0 or later, the oldest that Go 1.27 supports.
   11. Windows amd64: gcc of MSYS2 UCRT64, static.
   12. Windows arm64: clang of MSYS2 CLANGARM64; there is no gcc.
   13. Archives: `cci-lint-<version>-<os>-<arch>.tar.gz`, `.zip` for Windows.
   14. `<os>` and `<arch>` are the names of Go; one top-level directory.
   15. Each archive has the licenses of all that is linked in.
   16. `release smoke` checks the archive and the libraries the program needs.
   17. The e2e tests run the program from the archive: `CCI_LINT_E2E_BINARY`.
   18. A tag needs a `LICENSE`; `release check-tag` stops without one.
   19. Run by hand on a branch, the workflow publishes nothing.
   20. Actions are pinned by commit SHA.
5. Channels: [014](014-distribution-channels.md).

## Consequences

### Positive

1. Each binary is built and smoke-tested on its own OS.

### Negative and risks

1. Arm64 runners for every OS must be available.
   1. Fallback: zig cross-compilation for the missing target.
2. goreleaser OSS cannot merge split builds.
   1. So it is not used; `scripts/release` does the work.

### Neutral

1. Version is stamped at link time with `-ldflags -X`.
