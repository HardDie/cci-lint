# Parse Spike

Stage 2 of the roadmap measures how well tree-sitter parses real C and C++ before [ADR 002](https://github.com/HardDie/cci-lint/blob/main/docs/architecture/002-syntax-tree-source.md) is accepted. The tooling is for developers only; nothing here is a stable interface.

## Corpus

`mise run spike:corpus` runs `scripts/spike-corpus.sh`. It shallow-fetches each repo at a pinned commit into `.cache/spike/corpus/<name>` (gitignored). Override the location with `CCI_LINT_CORPUS_DIR`.

| Name | Repo | Language |
|---|---|---|
| `doom` | `id-Software/DOOM` | C |
| `quake` | `id-Software/Quake` | C |
| `quake3` | `id-Software/Quake-III-Arena` | C, some C++ (q3radiant, splines) |
| `doom3bfg` | `id-Software/DOOM-3-BFG` | C++ (id Tech 4) |

The pins live in the script. The downloaded code is untrusted data: it is only parsed, never built or run. The fetch runs with hooks disabled, LFS smudge off and no submodules.

## `cci-lint debug parse`

A hidden command (`pkg/commands/debug.go`, logic in `pkg/parsestats`). It walks the paths with `fsutils.FindSources`, but without the skip rules and config that `run` applies, parses each file once with `pkg/ccsyntax`, and prints a short summary.

```sh
cci-lint debug parse [--h-lang c|c++] [--h-lang-path REGEX=LANG]... [--exclude REGEX]...
                     [--macro SPEC]... [--live] [--top N]
                     [-o out.json|out.csv] [--format json|csv] paths...
```

* `--h-lang` picks the grammar for `.h` files. The default is C, as in `ccsyntax.LanguageForPath`; id Tech 4 uses `.h` for C++ headers, so the spike measures both.
* `--live` also parses a copy with `#if 0` code blanked by `ccsyntax.BlankConstantConditionals` (and the `#else` of `#if 1`). The difference shows how many problems come from dead code.
* `--h-lang-path REGEX=LANG` sets the `.h` grammar for paths that match; the first matching rule wins over `--h-lang`. Paths are the reported ones, e.g. `doom3bfg/neo/idlib/Str.h`.
* `--exclude REGEX` skips files whose reported path matches. The summary prints how many were skipped.
* `--macro SPEC` expands a macro before every parse: `NAME` (to nothing), `NAME=body` or `NAME(a,b)=body`. It is `parsestats.ExpandMacros`, a measuring aid like `BlankConstantConditionals`: comments, literals and preprocessor lines are left alone, arguments are substituted as text, the result is not rescanned, and line numbers are kept (byte offsets are not).
* `--top N` also lists the N worst files by error bytes and by functions with problems.
* `-o` writes per-file results. JSON holds `{summary, files}`; CSV holds one row per file.

Per-file fields: path, language, bytes, lines, `parse_ms` (only the `Parse` call), `errors` and `missing` (every node, nested ERRORs included), `error_bytes` (bytes under outermost ERROR nodes), `problems_in_conditional` (problems under an `#if`/`#ifdef`/`#else` branch), `problems_outside_functions`, `functions` (`function_definition` nodes) and `functions_with_problems` (functions with any ERROR or MISSING inside).

Function counts only see functions the grammar recognised. A top-level ERROR that swallows a function hides it from both counts; `problems_outside_functions` and `error_bytes` show how much of that happens.

Parse time is measured on one goroutine, one file at a time, so numbers are per-file wall time without contention.

## Running it

`mise run spike:parse` builds the binary and runs `scripts/spike-parse.sh`. For each corpus repo it runs `debug parse --live --top 10` in four setups. Results go to `.cache/spike/results` (override with `CCI_LINT_SPIKE_RESULTS`):

* `<name>.h-c.*`, `<name>.h-cpp.*`: raw, every file, `.h` as C and as C++
* `<name>.real.*`: vendored and generated files excluded, `.h` grammar per path
* `<name>.real-mac.*`: `real` plus the corpus's known-macro list
* `id-c.h-c.*`, `id-c.h-cpp.*`, `id-c.real.*`: DOOM, Quake and Quake III together
* `summary.txt`, the printed summaries of every run

The exclude patterns, `.h` rules and macro lists are arrays at the top of the script. They are spike settings, not product defaults.

Paths in the results start with the corpus name, e.g. `quake/WinQuake/r_main.c`, so CSVs can be grouped by directory.

## Results

The findings, tables and the recommendation for ADR 002 are in the [Stage 2 report](https://github.com/HardDie/cci-lint/blob/main/docs/spikes/stage-2-tree-sitter.md). In short: raw, 13.5% of functions have an `ERROR` or `MISSING` node; with vendored files excluded, the right `.h` grammar per path and a short macro list, 1.2%. Parse time is p50 about 0.5 ms, p95 2–6 ms per file.
