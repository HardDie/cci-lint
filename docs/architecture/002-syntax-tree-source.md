# 2. Syntax tree source for native linters

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Native linters are written in Go, like golangci-lint analyzers.
   1. They need more than raw text: declarations, blocks, expressions.
2. Two candidate sources were compared.
   1. tree-sitter (`tree-sitter-c`, `tree-sitter-cpp`).
   2. `clang -Xclang -ast-dump=json` plus a pure-Go lexer.
3. The choice is judged on linter quality, not on ease of writing.
4. Semantic checks already exist in mature tools.
   1. clang-tidy: 400+ checks, clang static analyzer.
   2. cppcheck: flow analysis, UB, leaks.
   3. cci-lint wraps both (see [005](005-linter-api-and-registry.md)).
5. So native linters mostly cover what those tools do not.
   1. Style, naming, structure, comments, house rules.
   2. Rules from style guides such as id Software's ([010](010-first-style-preset.md)).

## Comparison

| Criterion | tree-sitter | clang JSON AST + Go lexer |
|---|---|---|
| Needs compile flags | No | Yes; wrong flags give a wrong or empty AST |
| Needs headers present | No | Yes, every `#include` must resolve |
| Broken / partial code | Error-tolerant; `ERROR` nodes, rest of file still parsed | Errors may drop whole subtrees |
| Headers linted alone | Yes | Only through an including TU |
| Inactive `#if` branches | Parsed (both branches visible) | Invisible |
| Macros | Seen as written, unexpanded | Seen expanded; spelling vs expansion locations |
| Comments, whitespace | Every byte is in the tree | Absent (doc comments only, with flags) |
| Types, name resolution | None | Full: types, `referencedDecl`, implicit casts |
| Templates (C++) | Syntax only | Instantiations visible |
| C++ ambiguity (`a * b;`, `<`) | Grammar guesses; can be wrong | Resolved correctly |
| Speed | ~ms per file, incremental | Full frontend per TU, often seconds |
| Output size | Small, in-memory | One TU with `<iostream>` can be 100+ MB of JSON |
| Format stability | Grammar versions pinned in `go.mod` | JSON dump documented as unstable across LLVM releases |
| Rule authoring | Tree queries (S-expressions); YAML user rules possible later | Walk large JSON; filter nodes from included files |
| Runtime dependency | None, linked into the binary | Full `clang` binary (not in the static tool builds) |
| Go build | cgo (or WASM via a pure-Go runtime) | Pure Go, `CGO_ENABLED=0` |

## Thoughtful limits

1. tree-sitter limits.
   1. No semantics: it cannot tell a type from a variable.
   2. Heavy macro code (`BEGIN_NS`, `DECLARE_FOO(x)`) can produce `ERROR` nodes.
   3. C++ grammar is weaker than C; expect more misparses there.
   4. Rules must stay syntactic or be clearly marked heuristic.
   5. cgo makes cross-compiling harder (see [008](008-build-and-release.md)).
   6. Junk inside an inactive `#if 0` branch becomes an `ERROR` node.
2. clang JSON AST limits.
   1. Useless without a correct compilation database.
   2. Doctor cannot ship it cheaply.
      1. `cpp-linter/clang-tools-static-binaries` has no `clang` binary.
      2. Official LLVM release archives are hundreds of MB.
   3. Memory and time grow with the include tree, not with the linted file.
   4. JSON shape changes between LLVM versions.
   5. Style rules still need the lexer, because comments and spacing are gone.
3. Shared limit: neither source knows the build's real macro set, unless flags exist.
4. Spike evidence ([Stage 2 report](../spikes/stage-2-tree-sitter.md)).
   1. Corpus: DOOM, Quake, Quake III Arena, DOOM-3-BFG; 2435 files, 37.6 MB.
   2. 0 parse failures; p50 0.5–0.6 ms, p95 2–6 ms, worst file 44 ms.
   3. Raw: 13.45% of functions have an `ERROR` or `MISSING` node.
   4. Realistic setup plus a known-macro list: 1.20%.
   5. Per language there: C 1.57%, C++ 0.96%.
   6. So the 1% C target of item 5.4 is not met as written.
   7. Three causes: unexpanded macros, wrong `.h` grammar, vendored and generated files.
   8. Most of the rest: `#ifdef` splitting a statement (Quake III `MISSIONPACK`).
   9. Error bytes overstate damage: one `ERROR` can wrap a file of clean functions.

## Considered options

1. **tree-sitter as the syntax layer, clang AST later as an optional semantic layer**
   1. Won.
   2. Matches what native linters must check: source as written.
   3. Works on any file with no setup, including headers and dead `#if` code.
   4. Semantics are delegated to clang-tidy and cppcheck, which already do them well.
2. **clang JSON AST + Go lexer as the only tree**
   1. Lost.
   2. Precise, but pays the full compiler cost for mostly syntactic rules.
   3. Blind to comments, formatting and inactive code, which style rules need.
   4. Makes every native linter depend on a perfect compilation database.
3. **Both from day one**
   1. Lost for now.
   2. Two tree models double the analyzer API before any linter exists.
4. **Option 1 plus project configuration (after the spike)**
   1. Won.
   2. The remaining problems have known, configurable causes.
   3. Macro list, `.h` language and excludes cut 13.45% to 1.20%.
5. **Reject after the spike; use the clang AST instead**
   1. Lost.
   2. It needs a working build of each project (Win32, DOS, MFC).
   3. The spike corpus has no such builds; that is the case tree-sitter covers.

## Decision

Use option 1.

1. Three load modes, like golangci-lint's syntax vs types-info modes.
   1. `tokens`: pure-Go lexer; tokens, comments, preprocessor lines.
   2. `syntax`: tree-sitter tree over the same file.
   3. `semantic`: clang JSON AST; reserved, not built in the first stages.
2. Each analyzer declares the lowest mode it needs.
   1. The runner parses only what enabled analyzers need.
3. The tree is hidden behind a `pkg/ccsyntax` interface.
   1. Analyzers never import tree-sitter bindings directly.
   2. This keeps a later switch from cgo to WASM local.
4. Linking: cgo with the official Go bindings.
   1. Binaries are built on native runners per OS ([008](008-build-and-release.md)).
   2. WASM through a pure-Go runtime is the fallback if cgo releases fail.
   3. Pins: `go-tree-sitter` v0.25.0, `tree-sitter-c` v0.24.2, `tree-sitter-cpp` v0.23.4.
   4. Spike code: `pkg/ccsyntax` (parse by extension, count `ERROR` and `MISSING`).
5. A spike must pass before this ADR becomes Accepted.
   1. Build a cgo binary on Linux, macOS and Windows in CI.
   2. Parse a real corpus (id Software C sources, a C++ project).
   3. Measure the `ERROR` node rate and parse time.
   4. Target: under 1% of C functions affected by `ERROR` nodes.
   5. Results: [Stage 2 report](../spikes/stage-2-tree-sitter.md).
   6. Outcome: accepted with the revisions in items 6–13.
   7. Item 5.1 is met: cgo CI on 3 OS is green on GitHub.
6. Quality target, replacing item 5.4.
   1. Metric: functions with an `ERROR` or `MISSING` node inside.
   2. Measured per language, on a configured project, not on raw files.
   3. Target: under 2% now.
   4. Target: under 1% once `#ifdef` handling (item 11) exists.
   5. Error bytes are not a quality metric.
   6. Met in Stage 6: about 0.5% for C and for C++.
   7. Numbers: [Stage 6 report](../spikes/stage-6-macros-and-conditionals.md).
7. `.h` language per path.
   1. A config setting with per-path overrides; default C.
   2. Exists now: `ccsyntax.LanguageForPath` maps `.h` to C.
   3. Exists now: `debug parse --h-lang`, `--h-lang-path` (spike only).
   4. Exists now: `run.headers` in the config, `ccsyntax.Languages`.
   5. Later: take the language from including TUs in `compile_commands.json`.
   6. Exists now: compiler flags of a header do that ([003](003-compilation-database.md)).
8. Known-macro list.
   1. Config entries: `NAME`, `NAME(...)`, `NAME(params)=kept`.
   2. Built-in sets: Windows calling conventions; id Tech.
   3. Windows set: `APIENTRY`, `WINAPI`, `CALLBACK`, `FAR`, `PASCAL`.
   4. id Tech set: `ID_INLINE`, `QDECL`, event-table macros.
   5. Product version keeps byte offsets.
   6. It blanks names and arguments with spaces; it does not rewrite text.
   7. Exists now: `parsestats.ExpandMacros`, a spike aid that shifts offsets.
   8. Exists now: the product version, `ccsyntax.ParseWith`.
   9. Exists now: `run.macros` with `sets` and `known`.
   10. After `=` come the parts that stay: parameters or the macro's name.
   11. `windows` is on by default; `idtech` is opt-in.
   12. Macros are blanked only if that leaves fewer problems.
   13. Then unknown macros are guessed: `ccsyntax/guess.go`.
       1. Only in statements where the parser has a problem.
       2. Attributes such as `UNUSED` and `__init` are blanked.
       3. Loops such as `list_for_each (a, b) {` are read as `while`.
       4. Types as arguments are read as names.
       5. This rewrites text of the same length, unlike item 8.6.
       6. A guess stays only if no understood function is lost.
       7. Numbers: [heavy test](../spikes/heavy-test.md).
9. Vendored and generated files are skipped by default.
   1. Default skip list covers common third-party dirs (`zlib`, `jpeg*`, SDK dirs).
   2. Data-table headers (only `{ … },` rows) count as generated.
   3. Exists now: `debug parse --exclude` (spike only).
   4. Exists now: `run.skip-dirs` defaults and generated detection.
   5. Data tables hold literals only; a row with an identifier is code.
   6. Library names match alone or with a version: `jpeg-6b`, not `jpeg_decoder`.
   7. Paths named on the command line are never skipped.
10. Native linters report nothing inside `ERROR` or `MISSING` subtrees.
    1. A missed finding is better than a false one.
    2. `pkg/ccsyntax` exposes "has problems" per node for this.
    3. Exists now: `Tree.HasError`, `Tree.Problems`, `Tree.Stats` (per tree).
    4. Exists now: `Node.HasProblem`, and `Tree.Reliable` for analyzers.
    5. `Reliable` leaves out nodes with a problem inside.
    6. It leaves out nodes in an `ERROR`, up to the enclosing function.
    7. An `ERROR` around a function does not matter: it may wrap a good file.
11. Next experiment, not blocking: blank inactive `#ifdef` branches.
    1. Use `-D` and `-U` names from build flags.
    2. Generalises `ccsyntax.BlankConstantConditionals` (`#if 0`, `#if 1` today).
    3. Trade-off: only one branch stays visible to linters.
    4. Done in Stage 6, with another rule.
    5. Only conditionals that cut through a statement lose branches.
    6. The first branch that is not `#if 0` stays.
    7. Build flags are not used: they changed the result by 0.1 points at most.
    8. All other conditionals keep every branch visible.
12. Config key names are fixed in [006](006-config-format.md) when their stage lands.
    1. Items 7, 8 and 9 are in the JSON Schema.
13. State of items 1–4.
    1. Exists now: `pkg/ccsyntax` over cgo, with the pins of item 4.3.
    2. Exists now: hidden `cci-lint debug parse` and `pkg/parsestats` (spike tooling).
    3. Exists now: the `tokens` lexer, `ccsyntax.Lex`.
    4. Exists now: load modes and the analyzer API in `pkg/ccanalysis`.
    5. Reserved: the `semantic` mode, Stage 13.
14. Speed of the tree.
    1. Each question to tree-sitter is a cgo call.
    2. So a tree is copied into Go once; linters walk the copy.
    3. tree-sitter allocates with C `malloc`, not through Go callbacks.

## Consequences

### Positive

1. Native linters run with zero configuration on plain code.
2. Fast: suitable for editor and pre-commit use.
3. Style rules see comments, spacing and every `#if` branch.
4. Measured on the spike corpus: about 12 MB/s on one core.

### Negative and risks

1. cgo complicates the release pipeline.
2. Syntactic C++ rules may misfire on ambiguous code.
3. A semantic rule written in Go must wait for the `semantic` mode.
4. Macro-heavy projects need a macro list before native linters are useful.
5. Linters stay quiet in broken regions, so some real findings are missed.
6. Of `#ifdef`-split statements, linters see one branch only.

### Neutral

1. The `semantic` mode stays a Proposed extension.
2. Its trigger: a valuable rule that clang-tidy cannot express.
3. Parse time is not a bottleneck next to clang-tidy or cppcheck.
4. The spike tooling (`debug parse`, `scripts/spike-*.sh`) stays for re-measuring.
