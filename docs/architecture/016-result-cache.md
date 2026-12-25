# 16. Result cache and scheduling

* **Status:** Accepted
* **Date:** 2026-12-25
* **Authors:** @HardDie

---

## Context

1. clang-tidy and cppcheck take seconds per file.
2. Most runs come after a change of a few files.
3. A wrong result from a cache is worse than a slow run.
4. The result of a file depends on all headers that it includes.

## Considered options

1. **Keep the output of each tool process**
   1. Won. Parsing and filters run as always.
   2. Warnings in the output are there again too.
2. **Keep the issues of each linter**
   1. Lost for tools: each linter would need its own rules.
   2. Used for native linters: they have no process.
3. **Ask the compiler for the headers (`-MD`)**
   1. Lost. One more compiler run per file, and `cl` differs.
4. **`ctcache` or `ccache`**
   1. Lost. One more tool to install, for one linter only.

## Decision

Use option 1 for tools and option 2 for native linters.

1. Store: `pkg/cache`.
   1. One compressed file per result; the name is a SHA-256 key.
   2. Directory: `cci-lint/results` in the cache directory of the user.
   3. `CCI_LINT_CACHE_DIR` replaces it.
   4. Results that no run used for 7 days are deleted.
   5. A damaged or unwritable cache costs time, not results.
2. Key of a tool process: `toolrun.Cache`.
   1. Hash of the cci-lint binary itself.
   2. Version of a managed tool.
   3. For other programs: `--version`, path, size and time.
   4. Arguments, stdin and the variables that compilers read.
   5. Hashes of the source and all headers.
   6. Hashes of `.clang-tidy` and `.clang-format` files.
3. Headers come from a text scan: `compdb.DepScanner`.
   1. It runs each time, so a new header in an earlier directory counts.
   2. Headers in inactive `#if` branches count.
   3. System directories are scanned too.
4. When the scan can't know all files, nothing is cached.
   1. `#include MACRO`, response files, modules, `-F`, `-imacros`.
   2. `-v` tells the file and the reason.
5. Paths of temp files are replaced in keys and outputs.
6. Only good outputs are kept: no crash, no failed start.
7. A file that changes during the run is noticed; nothing is kept then.
8. Native linters: one result per file for all of them.
   1. Key: content, path, language, linter settings, macros.
   2. `Analyzer.Inputs` names other files that a linter reads.
   3. `Pass.FileExists` tells if a file is there.
      1. The answers are kept with the result and checked again.
9. Not cached.
   1. `dupl`: it needs all files, and is fast.
   2. Process plugins: nobody knows what they read.
   3. `fmt`.
10. `run.cache: false` and `--no-cache` turn it off.
11. `cci-lint cache status` and `cci-lint cache clean`.
    1. Installed tools are not touched.
12. Scheduling.
    1. All linters start at once; `toolrun.Pool` is the only limit.
    2. Native linters take slots of it, like processes.
    3. The largest translation units go first.
       1. Size: the source with all its headers.
       2. Without the cache: the source alone.
13. Time limits for one process.
    1. `tools.timeout` for all tools and compilers; off by default.
    2. `tools.<name>.timeout` for one tool.
    3. `linters.custom.<name>.timeout` for a process plugin.
    4. Issues of the other files are printed; the exit code is 4.
    5. `unusedFunction` of cppcheck has no limit: it reads all files.

## Consequences

### Positive

1. A second run of the tools took 0.12 s instead of 5.5 s.
   1. Measured on `code/server` of Quake III, all wrapped linters.
2. Native linters: 0.7 s instead of 3.2 s on DOOM-3-BFG.

### Negative and risks

1. Headers that only the compiler finds are not hashed.
   1. They change together with its version.
2. Keys have absolute paths: another directory starts anew.
3. A module plugin that reads files without `Inputs` gets old results.

### Neutral

1. `--show-timing` counts only work that was done.
