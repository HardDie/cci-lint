# Packages

## Run flow

`cci-lint run` goes through these packages in order:

1. `pkg/commands` parses flags (cobra) and calls `config.Load`.
2. `pkg/config` finds `.cci-lint.{yml,yaml,toml,json}` upward from the working directory, decodes it into `map[string]any`, validates the map against the embedded JSON Schema (`jsonschema/`), puts it on top of its `presets` (`presets.go`), then decodes the result strictly (mapstructure, `ErrorUnused`) over `config.NewDefault()`. CLI flags are applied afterwards, only when the user set them.
3. `pkg/lint/lintersdb` builds every linter (`builder_linter.go`) and computes the enabled set: the `linters.default` group, plus `enable`, minus `disable`.
4. `pkg/fsutils` expands the path arguments into absolute, sorted C/C++ file paths. Directory walks skip hidden directories, `run.skip-dirs` matches and generated files (`IsGenerated`); paths named as arguments are never skipped. `pkg/commands/sources.go` turns the config into `fsutils.Options` and into `ccsyntax.Languages`, which linters get in `linter.Context` to pick C or C++ for `.h` files. `loadCompDB` in the same file loads `run.compile-commands` or the first database that `compdb.Find` discovers; the result is nil when there is none. The database and `run.fallback` go into a `ccflags.Resolver`, which linters get as `linter.Context.Flags`: `ForFile` returns the compiler calls of a file and their origin (its own entries, the entry of a file that includes the header, or fallback flags).
5. `pkg/lint` (`Runner`) runs the enabled linters in parallel, bounded by the slots of `toolrun.Pool` (`run.concurrency`). A failing or panicking linter does not stop the others; its error is reported and the exit code becomes 3. Wrapped tools run through `linter.Context.Pool`, which bounds the processes of all linters together. Enabled formatters join as linters. `ccanalysis.Merge` turns all native linters into one, so that a file is parsed once.
6. `pkg/result/processors` rewrites the issue list: `pkg/commands/pipeline.go` puts the processors in order: `nolint`, `exclusions`, `diff`, `sort_results`, `uniq_typecheck`, `fixer`, `uniq_by_line`, the two limits, `severity`, `path_prettifier` (ADR 013). In a diff mode `pkg/commands/diff.go` first cuts the file list down to the changed files.
7. `pkg/printers` writes the enabled formats to stdout, stderr or files; `pkg/commands/report.go` adds statistics and timing on stderr. For `--show-timing`, `linter.Context.Timing` collects the time: `Runner` measures the tool processes of each linter, `ccanalysis` each native linter and the shared parsing.
8. `pkg/exitcodes` maps the outcome to the process exit code.

## Package list

| Package | Role |
|---|---|
| `cmd/cci-lint` | `main` with the ldflags variables; calls `commands.Main`, which hands over to `ccwrap.RunShim` when called under a compiler name and fills version info |
| `pkg/commands` | cobra commands: `run`, `linters`, `config path`, `config verify`, `config clang-format`, `custom`, `cache status`, `cache clean`, `standards list`, `standards coverage`, `version`, `doctor`, `fmt`, `formatters`, `compdb detect`, `merge`, `synth`, `wrap`; hidden `debug parse` |
| `pkg/config` | config structs, loader, schema validation |
| `jsonschema` | embedded `cci-lint.jsonschema.json` |
| `pkg/lint/linter` | `Linter` interface, `Context`, registry entry `Config` |
| `pkg/lint/lintersdb` | registry and enabled-set logic |
| `pkg/lint` | `Runner` |
| `pkg/cclinters/<name>` | one package per linter |
| `pkg/ccformatters` | formatter registry, `Format`, line diff, the adapter that lets `run` report unformatted places; `clangformat`; `layout`: our keys as a style of clang-format, and the indent of labels |
| `pkg/cache` | results between runs: `Store` (files on disk), `KeyBuilder`, `Files` (content hashes) |
| `pkg/toolrun` | runs external tools: `Pool` (slots and time limits), `ForEach`, `ForEachBy` (largest first), `Cache` (output of earlier runs, see ADR 016), `ParseDiagnostics` (clang and gcc text), `TempDatabase`, `ClangEnv` (macOS SDK), `Cross` (target and system headers of gcc cross compilers, for clang tools) |
| `pkg/tools/tooltest` | real tools for integration tests |
| `pkg/gitdiff` | changed files and lines from `git diff` or a patch; `OldCode`: later changes of lines that are older than the branch |
| `pkg/nolint` | parses `nolint` directives and finds the lines they cover |
| `pkg/result` | `Issue`, `Fix` |
| `pkg/result/processors` | issue processors |
| `pkg/printers` | output formats |
| `pkg/fsutils` | source file discovery, skip rules, generated-file detection |
| `pkg/logutils` | leveled stderr logger |
| `pkg/exitcodes` | exit codes and `ExitError` |
| `pkg/ccanalysis` | framework of the native linters: `Analyzer`, `Pass`, `NewLinter`, `Merge` (one read, lex and parse per file for all of them); `analysistest` checks `// want` comments |
| `pkg/ccsyntax` | `Lex` (tokens, comments, `Directives`; pure Go); tree-sitter C/C++ parsing (cgo): `ParseWith` (with help for known macros and `#if`s that cut through statements), `Tree`, `Node` (a copy of the tree in Go), `Tree.Reliable`; `Languages` (grammar per file); `Problems`, `Stats`, `BlankConstantConditionals` for measuring |
| `pkg/ccflags` | the compiler calls of a file: `Resolver.ForFile` (database, then includer, then fallback), `Fallback.Entry` (a complete `compdb.Entry` from `run.fallback`) |
| `pkg/compdb` | reads `compile_commands.json`: `Find` (auto-discovery), `Load`, `Database.Lookup` (entries of a file), `Database.Includer` (an entry whose file includes a header), `Entry.ForHeader` (that entry rewritten for the header), `Entry.ForCheck` (without flags that write files), `DepScanner` (all files that a call reads, for the cache); writes it: `Merge`, `ReadFragments` (clang `-MJ` output), `Relative` (paths below the project relative, so that the file works at another path), `Write` (atomic) |
| `pkg/tools` | external tools: `Manifest` (embedded `manifest.json`), `Store` (cache, download, verify, unpack), `FindSystem`/`FindPath` (tools on the machine), `Resolver` (config to a usable `Program`; used by `doctor` and `run`) |
| `pkg/standards` | coverage maps of coding standards, and which rules an issue is about |
| `pkg/plugin` | where Go modules register linters: `Register`, `DecodeSettings` |
| `pkg/cclinters/clangtidy` | the `clang-tidy` linter and the named linters for its checks (`NamedChecks`); `Merge` lets them share one process per file, see ADR 018 |
| `pkg/cclinters/cppcheck` | the `cppcheck` linter and the named linters for its messages (`NamedChecks`); `Merge` lets them share one process per file, see ADR 019 |
| `pkg/cclinters/processplugin` | linters that are programs: JSON on stdin and stdout; see [Process Plugins](Process-Plugins) |
| `pkg/customcci` | `cci-lint custom`: reads `.custom-cci.yml`, generates a module and builds it; see [Module Plugins](Module-Plugins) |
| `scripts/toolmanifest` | generates `pkg/tools/manifest.json` from GitHub releases |
| `scripts/release` | builds, checks and describes the files of a release; see [Releasing](Releasing) |
| `scripts/linterdocs` | writes the page of the docs site that lists the linters |
| `scripts/skillcheck` | tests of the agent skill in `skills/cci-lint`: its frontmatter, links and config examples |
| `pkg/ccwrap` | `compdb wrap`: `Run` starts the build with compiler shims, each shim records its call and runs the real compiler; the package comment shows the temp dir layout |
| `pkg/buildsys` | `Detect`: build systems by marker files, with the steps to export a database |
| `pkg/parsestats` | per-file parse stats for `cci-lint debug parse` (Stage 2 spike) |
