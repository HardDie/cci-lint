# 2. Syntax tree source for native linters

* **Status:** Proposed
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
2. clang JSON AST limits.
   1. Useless without a correct compilation database.
   2. Doctor cannot ship it cheaply.
      1. `cpp-linter/clang-tools-static-binaries` has no `clang` binary.
      2. Official LLVM release archives are hundreds of MB.
   3. Memory and time grow with the include tree, not with the linted file.
   4. JSON shape changes between LLVM versions.
   5. Style rules still need the lexer, because comments and spacing are gone.
3. Shared limit: neither source knows the build's real macro set, unless flags exist.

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
5. A spike must pass before this ADR becomes Accepted.
   1. Build a cgo binary on Linux, macOS and Windows in CI.
   2. Parse a real corpus (id Software C sources, a C++ project).
   3. Measure the `ERROR` node rate and parse time.
   4. Target: under 1% of C functions affected by `ERROR` nodes.

## Consequences

### Positive

1. Native linters run with zero configuration.
2. Fast: suitable for editor and pre-commit use.
3. Style rules see comments, spacing and every `#if` branch.

### Negative and risks

1. cgo complicates the release pipeline.
2. Syntactic C++ rules may misfire on ambiguous code.
3. A semantic rule written in Go must wait for the `semantic` mode.

### Neutral

1. The `semantic` mode stays a Proposed extension.
2. Its trigger: a valuable rule that clang-tidy cannot express.
