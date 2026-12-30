# Roadmap

Stages run in order.
Each stage ends with green CI on Linux, macOS and Windows.
Tick a box only when the code, tests and docs for it are merged.

## Stage 0. Design

- [x] Vision and architecture ([ADR 001](architecture/001-vision-and-reference-architecture.md))
- [x] ADRs 002–010
- [x] Roadmap
- [x] Planned use cases

## Stage 1. Skeleton

- [x] Go module `github.com/HardDie/cci-lint`, `cmd/cci-lint`
- [x] `mise.toml`: pinned go, golangci-lint, gotestsum; tasks build, test, lint, fmt
- [x] Cobra commands: `run`, `linters`, `version`, `config path`, `config verify`
- [x] Config loader, JSON Schema, `.cci-lint.reference.yml` ([ADR 006](architecture/006-config-format.md))
- [x] `result.Issue`, text and json printers
- [x] `pkg/lint/linter` + `lintersdb` with one linter (`line-length`, raw lines)
- [x] CI workflow on 3 OS ([ADR 008](architecture/008-build-and-release.md))
  - Written in `.github/workflows/ci.yml`; first green run on GitHub done.
- [x] Unit tests and e2e tests with golden files (`mise run ci`)

## Stage 2. Syntax tree spike

- [x] tree-sitter C/C++ via cgo, built in CI on 3 OS
  - `pkg/ccsyntax` and CI cgo setup written; first green run on GitHub done.
- [x] Parse corpus: id Software C sources, one large C++ project
  - `mise run spike:corpus`, `mise run spike:parse`, hidden `cci-lint debug parse` written.
  - Corpus: DOOM, Quake, Quake III Arena, DOOM-3-BFG at pinned commits.
  - Raw results in `.cache/spike/results` (gitignored).
- [x] Report: `ERROR` node rate, parse time per file
  - [Stage 2 report](spikes/stage-2-tree-sitter.md): raw 13.5% of functions with problems, configured 1.2%.
- [x] Accept or revise [ADR 002](architecture/002-syntax-tree-source.md)
  - Accepted with revisions; scheduled parts added to Stages 3 and 6.

## Stage 3. Sources and flags

- [x] File discovery, `run.skip-dirs`, generated-file detection
- [x] `compile_commands.json` loader and auto-discovery
  - No linter uses flags yet; the first user is Stage 5.
- [x] Fallback flags and per-path overrides
  - `pkg/ccflags`; no linter uses flags yet, the first user is Stage 5.
- [x] `compdb detect`, `compdb wrap`, `compdb synth`, `compdb merge` ([ADR 003](architecture/003-compilation-database.md))
- [x] Default skip list for vendored dirs (`zlib`, `jpeg*`, SDK dirs) ([ADR 002](architecture/002-syntax-tree-source.md) item 9)
- [x] Data-table headers detected as generated (ADR 002 item 9)
- [x] `.h` language setting with per-path overrides, default C (ADR 002 item 7)
  - No linter parses files yet; the first user is Stage 6.

## Stage 4. Doctor

- [x] Embedded tool manifest and its update script
- [x] Download, SHA-512 verify, cache, `CCI_LINT_TOOLS_DIR`, mirror
- [x] `doctor`, `doctor --install`, `tools.auto-install`
  - No linter declares a tool yet; the first user is Stage 5.
- [x] `HardDie/cci-lint-tools` repo: static cppcheck builds ([ADR 004](architecture/004-tool-provisioning-doctor.md))
  - First release: `cppcheck-2.23.0`, all six platforms.

## Stage 5. External linters

- [x] `clang-tidy`
- [x] `cppcheck`
- [x] `compiler-warnings` (clang or gcc, `-fsyntax-only -Wall -Wextra`)
- [x] `include-cleaner` (clang-include-cleaner)
- [x] Formatter `clang-format` and `cci-lint fmt`

## Stage 6. Native linter framework

- [x] `pkg/ccsyntax`: Go lexer (tokens mode) and tree-sitter (syntax mode)
- [x] `pkg/ccanalysis`: Analyzer, Pass, load modes
- [x] `analysistest` helper with `// want` comments ([ADR 009](architecture/009-testing-strategy.md))
- [x] First native linters (see table below)
- [x] Known-macro list in `pkg/ccsyntax`, offset-preserving blanking ([ADR 002](architecture/002-syntax-tree-source.md) item 8)
- [x] Macro config key and built-in sets: Windows calling conventions, id Tech (ADR 002 item 8)
- [x] Per-node "has problems" in `pkg/ccsyntax`; native linters skip `ERROR`/`MISSING` subtrees (ADR 002 item 10)
- [x] Experiment: blank inactive `#ifdef` branches from `-D`/`-U` flags (ADR 002 item 11)
  - Result: flags are not needed, see the [Stage 6 report](spikes/stage-6-macros-and-conditionals.md).

## Stage 7. Issue processing

- [x] `nolint` directives and `nolintlint` ([ADR 007](architecture/007-suppression-directives.md))
- [x] Exclusions: paths, rules, generated
  - Generated files are already skipped as inputs (Stage 3).
  - Issues that tools report in included generated headers are dropped.
- [x] uniq-by-line, max-same-issues, max-issues-per-linter, sort
- [x] Severity rules
- [x] `new-from-rev`, `new-from-patch` (diff filter)
- [x] `--fix` through clang-tidy fix-its and analyzer suggested fixes
- [x] Diff mode: `--new`, `--new-from-merge-base`, `--staged`, `--whole-files` ([ADR 012](architecture/012-diff-mode.md))
- [x] Diff mode: select TUs that include changed headers
  - One per header, see ADR 012.
- [x] `.pre-commit-hooks.yaml` and a GitHub Actions example for PRs

## Stage 8. `idtech` preset

- [x] Preset mechanism (`presets:` key)
- [x] `idtech` preset ([ADR 010](architecture/010-first-style-preset.md))
- [x] E2E fixture in id style
- [x] Native rules: `recursive-suffix`, `float-literal`, `void-params`
- [x] Native rules: `function-header`, `class-header`, `member-order`, `overloads`, `file-name`

## Stage 9. Output formats

- [x] sarif, checkstyle, junit-xml, code-climate
- [x] tab, html, teamcity
- [x] `--show-stats` and timing report (`--show-timing`)

## Stage 10. Releases

- [x] `release.yml`: native matrix, static Linux, archives, checksums, attestations
  - First release: `v0.1.0`, all six platforms.
- [x] Install script
- [x] Homebrew tap, Scoop, Docker image ([ADR 014](architecture/014-distribution-channels.md))
  - Scoop: hashes checked; no install on Windows tried yet.
- [x] Docs site: <https://harddie.github.io/cci-lint/>

## Stage 11. Extensibility

- [x] `cci-lint custom` with `.custom-cci.yml` (module plugins)
- [x] Process plugins (JSON over stdio)
- [x] `google` preset ([ADR 015](architecture/015-google-preset.md))
- [x] Linters `dupl` and `repeated-literals`

## Stage 12. Performance

- [x] Result cache keyed by file hash, flags, tool versions, config ([ADR 016](architecture/016-result-cache.md))
- [x] `cci-lint cache clean`, `cache status`
- [x] Parallel TU scheduling and timeout per tool

## Stage 13. Semantic layer (optional)

- [ ] Decide on a full `clang` source for doctor
- [ ] `semantic` load mode from clang JSON AST
- [ ] First semantic native linter

## Linter map: golangci-lint → cci-lint

Planned native and wrapped linters, by analogy.

| golangci-lint | cci-lint | Backend | Stage |
|---|---|---|---|
| govet | compiler-warnings | clang / gcc | 5 |
| staticcheck | clang-tidy | clang-tidy | 5 |
| gosec | clang-tidy (`cert-*`, `bugprone-*`), cppcheck | external | 5 |
| unused | cppcheck (`unusedFunction`) | external | 5 |
| goimports | include-cleaner | clang-include-cleaner | 5 |
| gofmt | clang-format (formatter) | clang-format | 5 |
| funlen | function-length | syntax | 6 |
| gocyclo, cyclop | cyclomatic | syntax | 6 |
| gocognit | cognitive | syntax | 6 |
| nestif | nesting-depth | syntax | 6 |
| lll | line-length | tokens | 6 |
| godox | todo-comments | tokens | 6 |
| misspell | misspell | tokens | 6 |
| whitespace | whitespace | tokens | 6 |
| goheader | file-header | tokens | 6 |
| — | header-guard | tokens | 6 |
| forbidigo, depguard | banned-api (`gets`, `strcpy`, includes) | syntax | 6 |
| revive (naming) | naming | syntax | 8 |
| nolintlint | nolintlint | tokens | 7 |
| dupl | dupl | tokens | 11 |
| goconst | repeated-literals | tokens | 11 |
| — | recursive-suffix, float-literal, void-params | syntax / tokens | 8 |
| — | function-header, class-header, member-order, overloads, file-name | syntax / tokens | 8 |
| — | typedef-style, local-vars | syntax | 14 |
| — | macro-style, comment-style | tokens | 14 |
| — | checkpatch | `checkpatch.pl` (system) | 14 |
| — | cppcheck `misra` addon | cppcheck | 14 |
| bidichk | bidi-chars | tokens | 16 |
| asciicheck, gosmopolitan | ascii-names | tokens | 16 |
| dupword | repeated-words | tokens | 16 |
| gochecknoglobals | global-vars | syntax | 16 |
| mnd | magic-numbers | syntax | 16 |

## Stage 14. Coding standard presets

See [ADR 011](architecture/011-coding-standard-presets.md).

- [x] Rule ID mapping on issues; SARIF taxa
- [x] Coverage maps in `pkg/standards/<name>/rules.yaml`
- [x] `cci-lint standards coverage <name>` ([UC-07](use-cases/standards/uc-07-standard-coverage.md))
- [x] `cert-c` preset: clang-tidy `cert-*`, analyzer
- [x] `misra-c-2012` preset: cppcheck `misra` addon, user rule texts, strict compiler flags
- [x] `linux-kernel` preset: clang-format settings, naming, native rules, optional `checkpatch`
- [x] E2E fixtures per standard

## Stage 15. C style linters

Checks for C code styles that no wrapped tool has.
Every rule is a setting; the new linters are in no group, so nothing changes by default.
Waves go from exact rules to heuristics; each one can be released alone.

### Wave 1. New settings of existing linters

- [x] `file-name`: one regex for file names with their extension, also in C
- [x] `banned-api`: regexes for identifiers, each with a message
  - Types (`UINT4`, `BOOL`), macros (`TRUE`, `__FUNCTION__`) and name patterns (`is_not_*`, `g_*`).
- [x] `header-guard`: guard name from the path of the header
- [x] `function-length`: highest number of loops

### Wave 2. Exact rules

- [x] `yoda`: constant on the left of `==` and `!=`, or never there; with a fix
- [x] `enum-values`: explicit value of the first element
- [x] `switch-cases`: declarations before the first `case`; fall-through needs a comment, with any compiler
- [x] `condition-complexity`: highest number of `&&` and `||` in a condition
- [x] `include-style`: standard headers in `<>`
- [x] `file-length`: highest number of lines in a file
- [x] `conditional-code`: `#if` in functions and enums

### Wave 3. Structure of files and declarations

- [x] `typedef-style`: `typedef` with the name of the tag, `struct` keyword in declarations
  - Exists since Stage 14 for the opposite style, with the setting `forbid`; this adds settings.
  - Sees only types of the same file until Stage 13.
- [x] `declaration-place`: function bodies and `inline` in headers, `extern` functions in sources, file of `main()`
- [x] `section-order`: order of includes, constants, types, globals, macros and functions
- [x] `doxygen`: which functions need it, in the header or the source, not in a body
- [x] `comment-style`: `//` or `/* */`, scripts of the letters in comments
  - Exists since Stage 14 with the kernel form of block comments; this adds settings.
- [x] `macro-style`: `do { } while (0)`, parentheses, calls and `++` in arguments, unknown names, `#define` constants
  - Exists since Stage 14 with `do-while`; this adds settings.

### Wave 4. Heuristics

Measure false reports on the Stage 2 corpus before a release.

- [x] `goto-cleanup`: allowed labels, forward jumps only, no early exit from the cleanup
- [x] `alloc-style`: `NULL` after `free`, no cast of `malloc`
- [x] `zero-init`: `= {0}` instead of `memset`, arrays and structs without an initializer
- [x] `single-exit`: several `return` in functions that allocate or open
- [x] `pointer-checks`: pointers used without a `NULL` check, except in functions with a suffix
- [x] `commented-code`: comments that parse as code
  - In function bodies by default; a setting for whole files, which also finds `#define` lines.

### Wave 5. Settings that were left

- [x] `typedef-style`: `keyword`, `struct foo` instead of the typedef
- [x] `declaration-place`: `static-inline` for headers
- [x] `macro-style`: `functions`, macros that could be functions
- [x] `comment-style`: `marks: by-length`, `//` for one line and `/* */` for several
- [x] `label-indent`: spaces before the labels of `goto`; with a fix
- [x] `include-order`: local, project and system headers in groups, none twice
  - Project headers need `<>`.
  - `detect` tells local headers from project ones; `overrides` per path.

## Stage 16. More linters from golangci-lint

Checks of golangci-lint that fit C and C++ and have no native linter here.
False reports on real code: [report](spikes/stage-16-names-and-numbers.md).

- [x] `bidi-chars` (bidichk): hidden Unicode characters that change the direction of text
  - Overlaps clang-tidy `misc-misleading-bidirectional`; ours needs no compiler flags.
- [x] `ascii-names` (asciicheck): identifiers with non-ASCII letters
  - A setting for string literals, as in gosmopolitan.
  - Comments stay with `comment-style`, setting `scripts`.
- [x] `repeated-words` (dupword): the same word twice in a row in comments and strings; with a fix
- [x] `global-vars` (gochecknoglobals): global variables that are not `const`
  - A setting to allow `static`.
  - In no group: C code has many of them.
- [x] `magic-numbers` (mnd): numbers without a name, also when used once
  - `repeated-literals` with `numbers` sees only repeated ones.
  - In no group: many reports in existing code.
  - Measure false reports on the Stage 2 corpus before a release.

## Stage 17. Named linters instead of tool flags

Rules have names and settings of their own: [ADR 018](architecture/018-named-clang-tidy-linters.md).

- [x] One clang-tidy process per file for all named linters
- [x] Linters for the checks of `idtech`, `google` and `linux-kernel`
- [ ] Linters for the checks of the CERT presets
- [x] Linters for C code styles, such as `one-declaration` and `unused-result`
- [ ] The same for the flags of `compiler-warnings`
- [x] Linters for messages of cppcheck: [ADR 019](architecture/019-named-cppcheck-linters.md)
- [x] Linters for bugs, checked by both tools: [ADR 020](architecture/020-rules-not-tools.md)
- [x] Tests that no check of the tools gets lost

## Stage 18. Cross compilers

Clang tools use the target and system headers of the project's gcc:
[ADR 003](architecture/003-compilation-database.md) item 19.

- [x] Ask gcc cross compilers for their target and header directories
- [x] Files with `-nostdinc` and other files in one project
- [ ] A config key for machines where the compiler can't run
  - Trigger: someone lints on such a machine.

## Stage 19. Layout settings of our own

A formatter `layout` with keys of cci-lint instead of a clang-format style in a string.
clang-format still does the work; [ADR 020](architecture/020-rules-not-tools.md) now covers formatters too.

- [x] ADR: names of the keys, how they map to clang-format, what wins over a `.clang-format`
  - [ADR 021](architecture/021-layout-formatter.md)
- [x] Formatter `layout` with about 10 to 15 keys, checked by the JSON Schema
  - Base style, line length, indent, braces, short forms, qualifiers, pointers, include groups.
  - A raw clang-format style for all other options.
- [x] One place for values that linters share, such as the line length of `line-length`
- [x] Spaces before `goto` labels, without a conflict between `fmt` and `label-indent`
  - It needed an exclusion, and `run --fix` after `fmt`.
- [x] A command that writes a `.clang-format` for editors
- [x] Presets use `layout` where its keys are enough
- [x] The formatter `clang-format` stays for projects with a `.clang-format`

## Later

Not planned for a stage yet.

- [ ] Go linters instead of `misra.py` (Python) and `checkpatch.pl` (Perl)
  - Trigger: we want to add or change checks of these scripts.
  - Until then both stay as they are, see [ADR 011](architecture/011-coding-standard-presets.md).
  - What is done already: [Script checks](wiki/Script-Checks.md).

## References

* id Software, Doom 3 Code Style Conventions: <https://fabiensanglard.net/fd_proxy/doom3/CodeStyleConventions.pdf>
* Linux kernel coding style: <https://www.kernel.org/doc/html/latest/process/coding-style.html>
* SEI CERT C Coding Standard: <https://cmu-sei.github.io/secure-coding-standards/sei-cert-c-coding-standard/>
* MISRA C (cppcheck coverage): <https://cppcheck.sourceforge.io/misra.php>
* Google C++ Style Guide: <https://google.github.io/styleguide/cppguide.html>
* clang-tidy checks: <https://clang.llvm.org/extra/clang-tidy/checks/list.html>
* golangci-lint: <https://github.com/golangci/golangci-lint>
