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
      1. Puts cci-lint compiler shims in `PATH`, `CC` and `CXX`: item 16.
      2. The shim records argv and cwd, then runs the real compiler.
      3. After the build, fragments merge into `compile_commands.json`.
      4. Pure Go; works on Windows, macOS and Linux.
   3. `compdb wrap --method=bear`
      1. Uses Bear when installed, for builds that hardcode compiler paths.
   4. `compdb synth`
      1. Writes a database from fallback flags and path arguments.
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
| MSBuild | clang-cl with `/clang:-MJ<file>`, merged by `compdb merge`; `compdb wrap` only when the projects read `CC` |
| clang only | `-MJ <file>` per compile, merged by `compdb merge` |

5. Which database is used.
   1. The key `run.compile-commands` is relative to the config file.
   2. If that file is missing or malformed, `run` exits 3.
   3. `config verify` does not open it; it may not be built yet.
   4. Discovery takes the first match in the order of item 1.2.
   5. Several `cmake-build-*` dirs are tried by name.
   6. A malformed discovered file is a warning; the next match is tried.
   7. `run -v` logs the chosen file and its entry count.
6. Reading entries.
   1. `arguments` wins over `command`.
   2. A relative `directory` is relative to the database file.
   3. `command` in a Windows `directory` is split by Windows rules.
      1. Windows means `C:\`, `C:/` or `\\server`.
      2. Backslashes survive, except before a double quote.
   4. Any other `command` is split by POSIX shell rules.
   5. The OS that runs cci-lint does not matter for the split.
   6. One malformed entry makes the whole file malformed.
7. Finding a file.
   1. Paths are compared absolute and without `..`.
   2. On Windows, case is ignored.
   3. If that fails, symlinks in the requested path are resolved.
   4. A file may have several entries; all are returned in order.
8. Header flags (item 2.1).
   1. The first entry in the database that reaches the header wins.
   2. A text scan follows `#include` from each TU, transitively.
   3. It searches the includer's dir and the dirs in the TU's flags.
   4. Forced includes (`-include`, `/FI`) count.
   5. The scan starts only when a linter asks for a header.
   6. Includes in inactive `#if` branches and in comments count.
   7. Includes through macros, compiler built-in dirs and `@file` args are not seen.
   8. The entry is adapted to name the header: item 10.
9. One resolver for all linters: `ccflags.Resolver`.
   1. It returns compiler calls and their origin.
   2. `database`: all entries of the file, unchanged.
   3. `includer`: for a header, the adapted entry of a TU.
   4. `fallback`: one call built from `run.fallback`.
   5. There is always at least one call.
   6. A `.c` file included by a TU does not inherit; it uses fallback.
   7. The linter replaces `-c` with `-fsyntax-only`; entries keep `-c`.
      1. With both, clang warns; with `-Werror` that is an error.
10. Adapting an entry to a header.
    1. The header replaces the TU; the directory stays.
    2. Object, dependency and PCH output flags are dropped.
    3. The language is that of the TU, not `run.headers`.
       1. `-std=c++17` with C is a compiler error.
       2. The build does compile the header in that language.
    4. gcc and clang get `-x c-header` or `-x c++-header`.
       1. With plain `-x c`, clang warns about `#pragma once`.
    5. cl and clang-cl get `/TC` or `/TP`.
    6. `/Yu` and `/Fp` are dropped: headers do not include the PCH.
11. Fallback calls.
    1. Form: `clang` or `clang++`, gcc-style arguments.
    2. Order: `-x`, `-std`, `-I`, `-D`, `extra-args`, `-c`, file.
    3. Include dirs and the file are absolute.
    4. Paths in `extra-args` are relative to the config's directory.
    5. `.h` files take the language from `run.headers`.
    6. `compdb synth` writes the same entries.
    7. No default standard: without the key there is no `-std`.
       1. Any fixed default is wrong for some project.
12. The hint about `compdb detect`.
    1. An info line, shown with `run -v`.
    2. No linter needs flags yet, so a warning would be noise.
    3. Stage 5 linters that need flags may raise it to a warning.
    4. They do: linters marked `WithCompilerFlags`.
       1. Only without a database and with an empty `run.fallback`.
13. `compdb detect`.
    1. It reads marker files in one directory and runs nothing.
    2. All matches are printed, best first.
    3. Order: CMake, Meson, xmake, Bazel, Ninja, Autotools or Make, MSBuild.
    4. Generators come before the files they generate.
    5. Nothing found: exit 3; the error names `synth` and `wrap`.
    6. MSBuild ignores `CC`, so clang-cl fragments come first.
14. `compdb merge`.
    1. Input files: `-MJ` fragments or complete databases.
    2. An input directory means every `*.json` below it.
       1. The output and `compile_commands.json` files are left out.
       2. They are earlier results and may be stale.
    3. Same source and same output: the last entry wins.
    4. Same source, other output: both stay.
    5. The database is replaced atomically, or not at all.
15. `compdb synth`.
    1. Files are selected as in `run`; generated files are kept.
    2. Headers get no entries.
       1. An own entry would hide the flags of the includer.
       2. clangd infers header flags from the sources.
    3. An existing output needs `--force`.
    4. `run` prefers the written database to `run.fallback`.
       1. After a config change, run `synth` again.
    5. It warns when it hides another discovered database.
    6. Paths below the project are relative: item 18.
16. `compdb wrap`.
    1. A private temp dir holds links to cci-lint, named like compilers.
    2. That dir goes to the front of `PATH`.
       1. It catches the default compiler and `CC = gcc` in a Makefile.
    3. `CC` and `CXX` get a shim only if the user has set them.
       1. Otherwise `${CC:-clang}` in a script would pick another compiler.
    4. Launchers such as `ccache` run, but are not recorded.
    5. One entry per source; `@file` arguments are expanded.
    6. Records are merged into an existing database.
       1. Files that were not rebuilt keep their entries.
       2. Entries whose source file is gone are dropped.
    7. The build's exit code is returned, also when it fails.
    8. A build without records exits 3; the database stays as it was.
    9. A recording failure is a warning; it never breaks the build.
    10. `configure` and `cmake` run before `wrap`, not inside.
        1. They save the path of the compiler, and the shim is temporary.
    11. Probes such as `cc -x c /dev/null` are not recorded.
17. Flags for checking: `Entry.ForCheck`.
    1. Drops flags that write files, precompiled headers and `-Werror`.
    2. `-Werror=name` becomes `-Wname`.
    3. The linter adds `-fsyntax-only` or `/Zs`.
    4. `Entry.WithoutPrecompiled` is for clang tools of another version.
       1. `-include a.h` with an `a.h.gch` next to it would read that file.
       2. They get the plain header instead.
18. Relative paths: `compdb.Relative`.
    1. Containers mount the project at another path.
    2. `merge`, `synth` and `wrap` write paths below the project relative.
       1. `directory` is relative to the database file.
       2. All other paths are relative to `directory`.
       3. So `./` is not always the project: `make -C src` has its own.
    3. The project is the directory of the config, or the current one.
       1. A database above it widens the project to its own directory.
    4. `Load` makes `directory` absolute on every run.
       1. Tools get temp databases, never the user's file.
       2. The user's file is not changed.
    5. These stay absolute.
       1. Paths outside the project.
       2. Macro values: an `#include` may use them.
       3. All paths, when the database is outside the project.
       4. Paths with `..` from a build directory that is a symlink.
    6. A relativized `command` becomes `arguments`.
    7. `--absolute` keeps all paths absolute.
       1. clangd does not resolve a relative `directory`.
    8. The database of CMake is absolute.
       1. `compdb merge build/compile_commands.json` converts it.
       2. It must run where the old paths are valid.
    9. For a link to a database, the directory of its target counts.
    10. Only paths change; flags of another OS, such as `-arch`, stay.
19. Cross compilers: `toolrun.Cross`.
    1. Clang tools do not know where another compiler has its headers.
       1. They would take `/usr/include` of the host.
    2. So the gcc of the entry is asked: `gcc -E -v`.
       1. It prints its target and its header directories.
       2. Clang tools get both in their temp database.
       3. The user's database stays as it is.
    3. Only gcc with a target in its name, such as `aarch64-linux-gnu-gcc`.
       1. The architecture must be one that clang knows.
    4. The question has the flags that change the answer.
       1. Such as `-m*`, `--sysroot`, `--specs` and `-nostdinc`.
       2. So files with `-nostdinc` get no directories, only `--target`.
       3. Files with the same flags share one question per run.
    5. The headers of gcc itself, such as `stddef.h`, are left out.
       1. Clang needs its own ones.
    6. If the compiler can't run, a warning tells it once.
       1. The entry then stays as it was.
       2. The same for entries with a response file: it may hide `-nostdinc`.
    7. There is no config key for a target or a sysroot.
       1. One value would be wrong for projects with several compilers.
       2. It may come for machines where the compiler can't run.

## Consequences

### Positive

1. Zero-setup runs still work with fallback flags.
2. One command produces a database for any build.

### Negative and risks

1. The shim misses compilers called by absolute path.
2. Fallback flags may hide include errors as missing-header noise.
   1. Those diagnostics get their own linter name, so users can see the cause.
3. A header that its own call force-includes is read twice.
   1. Example: `-include pch.h`, then linting `pch.h`.
   2. Include guards handle it; `#pragma once` does not.
4. clangd needs a database written with `--absolute`.
5. A converted CMake database gets old: convert again after a change.
6. A run starts the cross compiler that the database names.
   1. `compiler-warnings` and `cppcheck` do that too.

### Neutral

1. The shim is the same binary, chosen by the name it is called with.
