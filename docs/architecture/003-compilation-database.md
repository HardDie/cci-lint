# 3. Compilation database and fallback flags

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. clang-tidy, cppcheck and compiler warnings need per-file flags.
   1. Include dirs, defines, language standard, target.
2. The standard source is `compile_commands.json`.
3. Many build systems do not write it by default.
   1. CMake needs `CMAKE_EXPORT_COMPILE_COMMANDS=ON`.
   2. Make, MSBuild and custom scripts have no built-in way.
4. Bear intercepts compilers on Linux and macOS only.
   1. It uses `LD_PRELOAD` or similar; Windows is not covered.
5. Users must get a database with one command, on every OS.

## Considered options

1. **Database first, config fallback, built-in generators**
   1. Won. Accurate when a database exists, usable when not.
2. **Database only**
   1. Lost. Blocks adoption on Make and ad-hoc builds.
3. **Config flags only**
   1. Lost. Duplicates the build system and drifts from it.

## Decision

Use option 1.

1. Lookup order for flags.
   1. `run.compile-commands` path from config.
   2. Auto-discovery of `compile_commands.json`.
      1. In the project root, `build/`, `out/`, `cmake-build-*/`, `builddir/`.
   3. Fallback flags from `run.fallback` in config.
   4. Per-path overrides in `run.fallback.overrides`.
2. Files missing from the database use the fallback flags.
   1. Headers inherit flags from a TU that includes them.
   2. If no TU includes a header, fallback flags are used.
3. `cci-lint compdb` command family.
   1. `compdb detect`
      1. Finds the build system.
      2. Prints the exact flag or command to export a database.
   2. `compdb wrap -- <build command>`
      1. Sets `CC`, `CXX` to a cci-lint compiler shim.
      2. The shim records argv and cwd, then runs the real compiler.
      3. After the build, fragments merge into `compile_commands.json`.
      4. Pure Go; works on Windows, macOS and Linux.
   3. `compdb wrap --method=bear`
      1. Uses Bear when installed, for builds that hardcode compiler paths.
   4. `compdb synth`
      1. Writes a database from fallback flags and a source glob.
      2. Also useful for clangd.
4. Known build systems for `compdb detect`.

| Build system | Method |
|---|---|
| CMake | `-DCMAKE_EXPORT_COMPILE_COMMANDS=ON` |
| Meson | Written in the build dir by default |
| Ninja | `ninja -t compdb` |
| Make, Autotools | `cci-lint compdb wrap -- make` |
| Bazel | `hedron_compile_commands` rule |
| xmake | `xmake project -k compile_commands` |
| MSBuild | `cci-lint compdb wrap -- msbuild` (with `CC` respected) or clang-cl `-MJ` |
| clang only | `-MJ <file>` per compile, merged by `compdb merge` |

## Consequences

### Positive

1. Zero-setup runs still work with fallback flags.
2. One command produces a database for any build.

### Negative and risks

1. The shim misses builds that ignore `CC` and `CXX`.
2. Fallback flags may hide include errors as missing-header noise.
   1. Those diagnostics get their own linter name, so users can see the cause.

### Neutral

1. The shim is the same binary, chosen by subcommand.
