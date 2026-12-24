# Stage 2 spike: tree-sitter on id Software sources

* **Date:** 2026-12-24
* **Authors:** @HardDie
* **Roadmap:** Stage 2, item 3 ("Report: `ERROR` node rate, parse time per file")
* **Decides:** [ADR 002](../architecture/002-syntax-tree-source.md) (Accepted with revisions)
* **Tooling:** [Parse Spike](../wiki/Parse-Spike.md) wiki page

---

## Summary

1. Raw, tree-sitter flags 13.5% of functions; 12.0% of C functions.
   1. That misses the ADR 002 target (under 1% of C functions) by far.
2. Three causes explain almost all of it.
   1. Unexpanded calling-convention and inline macros (`APIENTRY`, `QDECL`, `ID_INLINE`).
   2. The wrong grammar for `.h` files (C++ headers parsed as C, or the reverse).
   3. Vendored and generated files (DirectX SDK, jpeg-6, zlib, lcc, data tables).
3. With all three handled, 1.20% of functions are affected.
   1. C: 1.57% (DOOM 0.89%, Quake 0.82%, Quake III 2.03%).
   2. C++: 0.96% (DOOM 3 BFG 1.00%).
4. Most of the rest is `#ifdef` that splits a statement, mainly Quake III `#ifdef MISSIONPACK`.
5. Parse time is small: p50 0.5–0.6 ms, p95 2–6 ms, worst file 44 ms.
   1. About 12 MB/s on one core of an Apple M4.
6. Recommendation: accept ADR 002 with revisions (see the last section).

## Headline

All four corpora together.
"Functions" counts `function_definition` nodes; "with problems" has an `ERROR` or `MISSING` node inside.

| Setup | Files | Files with problems | ERROR | MISSING | Error bytes | Functions | Functions with problems | C functions | C++ functions |
|---|---|---|---|---|---|---|---|---|---|
| (a) raw, `.h` as C (product default) | 2435 | 41.89% | 47304 | 9007 | 7.56% | 31181 | 4195 (13.45%) | 19.51% | 6.46% |
| (a) raw, `.h` as C++ | 2435 | 33.47% | 24559 | 5712 | 4.32% | 33713 | 4316 (12.80%) | 10.62% | 14.28% |
| (b) realistic: excludes, `.h` per path | 2041 | 27.34% | 13237 | 2332 | 3.52% | 31705 | 3213 (10.13%) | 7.51% | 11.89% |
| (c) realistic + known macros | 2041 | 15.43% | 5090 | 2269 | 2.16% | 31725 | **382 (1.20%)** | **1.57%** | **0.96%** |

Only the id Software C corpora (DOOM, Quake, Quake III), C files only:

| Setup | C functions | With problems |
|---|---|---|
| raw, `.h` as C | 14350 | 1715 (11.95%) |
| realistic | 12708 | 955 (7.51%) |
| realistic + macros | 12708 | 200 (1.57%) |

## Setup

1. Machine
   1. Apple M4, 10 cores, 16 GB, macOS 15.8.3.
   2. Go 1.27.5, `CGO_ENABLED=1`, `go build -trimpath`.
2. Load
   1. Load average 1.74 / 4.44 / 9.06 (1, 5, 15 min) at the start.
   2. 2.69 / 4.13 / 8.46 at the end; the run took 93 s.
   3. An earlier run under a load of 10–15 gave times 2–4x higher; those numbers are dropped.
3. Grammars (pinned in `go.mod`)
   1. `github.com/tree-sitter/go-tree-sitter` v0.25.0.
   2. `github.com/tree-sitter/tree-sitter-c` v0.24.2.
   3. `github.com/tree-sitter/tree-sitter-cpp` v0.23.4.
4. Corpus (pinned in `scripts/spike-corpus.sh`)

| Name | Repo | Commit | Files | MB |
|---|---|---|---|---|
| `doom` | `id-Software/DOOM` | `a77dfb96cb91780ca334d0d4cfd86957558007e0` | 146 | 1.3 |
| `quake` | `id-Software/Quake` | `bf4ac424ce754894ac8f1dae6a3981954bc9852d` | 402 | 4.9 |
| `quake3` | `id-Software/Quake-III-Arena` | `dbe4ddb10315479fc00086f08e25d968b4b43c49` | 912 | 13.8 |
| `doom3bfg` | `id-Software/DOOM-3-BFG` | `8aef31523b2b259a28e1cfeb4b27481d4b40a289` | 975 | 17.6 |

5. Notes on the corpus
   1. Quake has two near-copies (`WinQuake`, `QW`); Quake III has two copies of `splines`.
   2. Duplicates are counted as they are; they weigh those directories twice.
   3. The code is untrusted data: it is only read and parsed, never built or run.

## Method

1. Reproduce
   1. `mise run spike:corpus`, then `mise run spike:parse`.
   2. Output: `.cache/spike/results/` (gitignored), with `summary.txt` and per-file JSON and CSV.
2. Each file is parsed once per setup with `cci-lint debug parse`.
   1. One goroutine, one file at a time.
   2. `parse_ms` times only the tree-sitter `Parse` call.
3. Setups
   1. (a) raw: every C/C++ file; `.h` as C, then `.h` as C++.
   2. (b) realistic: vendored and generated files excluded; `.h` grammar per path.
   3. (c) realistic + macros: (b) plus a per-corpus list of known macros, expanded before parsing.
   4. Every setup also reports "live": the same parse with `#if 0` code blanked.
4. The filters live in `scripts/spike-parse.sh`, not in the product.

### Metric definitions

| Metric | Meaning |
|---|---|
| ERROR | `ERROR` nodes, nested ones included |
| MISSING | `MISSING` nodes (a token the parser inserted) |
| Error bytes | Bytes under outermost `ERROR` nodes, over all bytes |
| Files with problems | Files with any `ERROR` or `MISSING` node |
| Functions | `function_definition` nodes the grammar recognised |
| Functions with problems | Functions with any `ERROR` or `MISSING` node inside |
| Live | The same counts with `#if 0` / `#if 1 … #else` dead code blanked |

1. "Functions with problems" is the ADR 002 metric and the one that matters for linters.
2. Error bytes overstate damage.
   1. tree-sitter can wrap a whole file in one `ERROR` and still parse every function inside.
   2. `MatX.cpp`: one `ERROR` covers 114 KB, yet 0 of 87 functions have a problem.
3. A top-level `ERROR` that swallows a function hides it from both function counts.

### Realistic setup

Excluded as vendored (regexes on the reported path):

| Pattern | What |
|---|---|
| `/(dxsdk\|scitech\|jpeg-6\|jpeg6\|zlib)/` | DirectX SDK, SciTech MGL, IJG jpeg-6, zlib |
| `^quake3/lcc/` | lcc compiler and its test suite |
| `^doom3bfg/doomclassic/timidity/` | TiMidity |
| `^quake3/code/qcommon/unzip\.c$` | minizip with zlib inlined |
| `^quake/WinQuake/mpdosock\.h$` | a copy of Microsoft `winsock.h` |
| `^doom3bfg/neo/renderer/OpenGL/w?glext\.h$` | Khronos headers |

Excluded as generated or not C:

| Pattern | What |
|---|---|
| `/(adivtab\|anorm_dots\|anorms\|gl_warp_sin\|block8\|block16)\.h$` | data tables included in the middle of an initializer |
| `/(quakeasm\|qasm\|opstrings)\.h$` | assembler headers, opcode tables |
| `/resource\.h$` | MSVC resource headers |

`.h` grammar: C++ for `^doom3bfg/`, `^quake3/(q3radiant|code/splines)/` and `^quake3/libs/str\.h$`; C elsewhere.
The split was checked per directory: in those paths C++ gave fewer problems in almost every header.

Known macros (setup c), one list per corpus, as a project config would hold:

| Corpus | Macros |
|---|---|
| doom | `far`, `interrupt` (Borland DOS keywords) |
| quake | `APIENTRY`, `WINAPI`, `PASCAL`, `FAR` |
| quake3 | `APIENTRY`, `WINAPI`, `CALLBACK`, `QDECL`, `FAR`, `GLOBAL`, `MAC_STATIC`, `CONST=const`, `ID_INLINE=inline` |
| doom3bfg | `APIENTRY`, `WINAPI`, `CALLBACK`, `VPCALL`, `ALIGNTYPE16`, `ALIGN16(x)=x`, `VERIFY_FORMAT_STRING`, `ID_INLINE=inline`, `ID_FORCE_INLINE=inline`, `ID_FORCEINLINE=inline`, `ID_INLINE_EXTERN=inline`, `ID_FORCE_INLINE_EXTERN=inline` |

1. Names without `=` expand to nothing.
2. The lists were read off the error lines of setup (b), so they are an upper bound for this approach.
3. Expansion skips comments, literals and preprocessor lines; it is not a preprocessor.

## Results per corpus

### Rates

| Corpus | Setup | Files | With problems | ERROR | MISSING | Error bytes | Functions | With problems | Live |
|---|---|---|---|---|---|---|---|---|---|
| doom | raw, .h as C | 146 | 8.22% | 34 | 9 | 0.03% | 785 | 14 (1.78%) | 1.67% |
| doom | raw, .h as C++ | 146 | 8.22% | 34 | 9 | 0.03% | 785 | 14 (1.78%) | 1.67% |
| doom | realistic | 146 | 8.22% | 34 | 9 | 0.03% | 785 | 14 (1.78%) | 1.67% |
| doom | realistic + macros | 146 | 4.11% | 12 | 6 | 0.02% | 785 | 7 (0.89%) | 0.77% |
| quake | raw, .h as C | 402 | 25.12% | 10363 | 191 | 11.99% | 4053 | 43 (1.06%) | 1.05% |
| quake | raw, .h as C++ | 402 | 25.12% | 4047 | 2453 | 5.68% | 4141 | 127 (3.07%) | 3.07% |
| quake | realistic | 350 | 15.43% | 232 | 35 | 0.44% | 4049 | 39 (0.96%) | 0.95% |
| quake | realistic + macros | 350 | 10.57% | 70 | 34 | 0.41% | 4049 | 33 (0.82%) | 0.80% |
| quake3 | raw, .h as C | 912 | 43.64% | 10258 | 2286 | 4.04% | 11826 | 1943 (16.43%) | 16.49% |
| quake3 | raw, .h as C++ | 912 | 41.34% | 7900 | 1632 | 4.33% | 12030 | 1697 (14.11%) | 14.15% |
| quake3 | realistic | 685 | 36.93% | 6130 | 953 | 4.24% | 10764 | 1153 (10.71%) | 10.74% |
| quake3 | realistic + macros | 685 | 24.09% | 1625 | 944 | 3.71% | 10773 | 181 (1.68%) | 1.66% |
| doom3bfg | raw, .h as C | 975 | 52.21% | 26649 | 6521 | 9.67% | 14517 | 2195 (15.12%) | 15.09% |
| doom3bfg | raw, .h as C++ | 975 | 33.33% | 12578 | 1618 | 4.27% | 16757 | 2478 (14.79%) | 14.76% |
| doom3bfg | realistic | 860 | 27.79% | 6841 | 1335 | 4.08% | 16107 | 2007 (12.46%) | 12.44% |
| doom3bfg | realistic + macros | 860 | 12.44% | 3383 | 1285 | 1.62% | 16118 | 161 (1.00%) | 0.96% |

Per language in setup (c): Quake III C 2.03% of 7874, C++ 0.72% of 2899.

### Parse time

| Corpus | Setup | Files | MB | Total ms | p50 ms | p95 ms | Max ms | Slowest file |
|---|---|---|---|---|---|---|---|---|
| doom | raw, .h as C | 146 | 1.3 | 95 | 0.188 | 2.083 | 10.9 | `doom/linuxdoom-1.10/tables.c` |
| doom | realistic + macros | 146 | 1.3 | 95 | 0.173 | 2.000 | 11.0 | `doom/linuxdoom-1.10/tables.c` |
| quake | raw, .h as C | 402 | 4.9 | 579 | 0.658 | 4.413 | 39.8 | `quake/QW/client/adivtab.h` |
| quake | realistic + macros | 350 | 4.0 | 316 | 0.512 | 2.895 | 5.7 | `quake/QW/client/vid_win.c` |
| quake3 | raw, .h as C | 912 | 13.8 | 1346 | 0.591 | 5.218 | 25.1 | `quake3/code/win32/win_qgl.c` |
| quake3 | realistic + macros | 685 | 11.6 | 958 | 0.560 | 4.917 | 19.5 | `quake3/q3radiant/MainFrm.cpp` |
| doom3bfg | raw, .h as C | 975 | 17.6 | 2367 | 0.972 | 7.604 | 258.3 | `doom3bfg/neo/idlib/math/Matrix.h` |
| doom3bfg | raw, .h as C++ | 975 | 17.6 | 1674 | 0.708 | 6.239 | 88.9 | `doom3bfg/neo/renderer/OpenGL/glext.h` |
| doom3bfg | realistic + macros | 860 | 15.3 | 1312 | 0.589 | 5.622 | 43.5 | `doom3bfg/neo/d3xp/gamesys/Callbacks.cpp` |

1. All four corpora, setup (c): 32.2 MB in 2.7 s, about 12 MB/s on one core.
2. Error recovery is the slow path.
   1. `Matrix.h` takes 258 ms as C and a few ms as C++.
   2. The worst file in (c), `Callbacks.cpp`, is 185 KB with 2040 `ERROR` nodes.
3. Parsing is not a bottleneck next to clang-tidy or cppcheck.

## Where the raw problems come from

Share of raw `ERROR` nodes in files that setup (b) excludes:

| Corpus (raw) | Vendored | Generated | Kept |
|---|---|---|---|
| quake, `.h` as C | 40% | 57% | 2% |
| quake3, `.h` as C | 17% | 5% | 78% |
| doom3bfg, `.h` as C++ | 46% | 0% | 54% |

1. `.h` language
   1. DOOM 3 BFG `.h` files are C++: as C, 65% of their functions have problems.
   2. Quake `.h` files are C: as C++, the C++ side has 95.65% of functions with problems.
   3. Quake III is mixed; a single global choice is wrong for one part.
2. `#if 0` blanking ("live") changes the function rate by about 0.1 points at most.
   1. It still fixes single files, e.g. `MatX.cpp` (`#if 0` with an alternative `if (… {`).
3. Macros are the largest lever once excludes and `.h` are right.
   1. Quake III: 10.71% → 1.68%; DOOM 3 BFG: 12.46% → 1.00%.
   2. `ID_INLINE` alone breaks most inline functions in `idlib` headers (`Matrix.h` 170 of 190).
   3. `APIENTRY` breaks every `qgl` function pointer (`win_qgl.c`, `linux_qgl.c`: 336 of 341).

### Top offending files, raw

| File | Error bytes | ERROR | Functions with problems | Cause |
|---|---|---|---|---|
| `quake/*/dxsdk/sdk/inc/ddraw.h` | 106616 of 106919 | 408 | 0/0 | vendored DirectX COM macros |
| `quake/WinQuake/mpdosock.h` | 26952 of 26952 | 67 | 0/0 | vendored `winsock.h` |
| `quake/*/anorm_dots.h` | 21261 of 21261 | 31 | 0/0 | data table fragment |
| `quake/WinQuake/adivtab.h` | 10524 of 10524 | 2048 | 0/0 | data table fragment |
| `quake3/code/win32/win_qgl.c` | 8052 | 1018 | 336/346 | `APIENTRY`, `WINAPI` |
| `quake3/code/qcommon/common.c` | 76670 of 76670 | 170 | 3/77 | `QDECL`, MSVC `__asm` |
| `doom3bfg/neo/idlib/math/Matrix.h` (as C++) | 881 | 170 | 170/190 | `ID_INLINE` |
| `doom3bfg/neo/renderer/OpenGL/glext.h` (as C++) | 44858 | 4051 | 0/0 | vendored Khronos header |
| `doom3bfg/neo/renderer/DXT/DXTEncoder.cpp` | 135362 | 155 | 53/74 | `ALIGN16(...)`, SSE intrinsics, `__asm` |

### Top offending files, realistic + macros

| File | Functions with problems | Cause |
|---|---|---|
| `quake3/code/game/ai_dmq3.c` | 25/132 | `#ifdef MISSIONPACK` around `else if` branches |
| `quake3/code/bspc/bspc.c` | 18/20 | `#ifdef ME` in a long `else if` chain |
| `quake3/code/game/ai_dmnet.c` | 12/43 | `#ifdef MISSIONPACK` |
| `quake3/code/botlib/l_memory.c` | 8/21 | `#ifdef MEMDEBUG` picks one of two function headers |
| `doom3bfg/neo/d3xp/Target.cpp` | 27/57 | `CLASS_DECLARATION` … `END_CLASS` event tables |
| `doom3bfg/neo/renderer/DXT/DXTEncoder.cpp` | 21/74 | SSE code, `__asm` |
| `doom3bfg/neo/renderer/DXT/DXTEncoder_SSE2.cpp` | 13/18 | intrinsics in macros, `__asm` |
| `doom3bfg/neo/d3xp/Misc.cpp` | 11/189 | event tables |
| `quake/WinQuake/sv_phys.c` | 5/26 | `#ifdef QUAKE2` around declarations and `else` |
| `doom/linuxdoom-1.10/am_map.c` | 3/34 | K&R implicit `int` (`static nexttic = 0;`) |

### Causes of the remaining 382 functions

A rough classifier over setup (c): a conditional directive in the function or in the 8 lines before its first problem; `__asm` in the body; else other.

| Corpus | `#if` splits a construct | Inline asm | Other |
|---|---|---|---|
| doom | 4 | 0 | 3 |
| quake | 28 | 0 | 5 |
| quake3 | 135 | 11 | 35 |
| doom3bfg | 9 | 28 | 124 |

"Other", by kind:

1. Event-table macros: `CLASS_DECLARATION( a, b )`, `EVENT( … )`, `END_CLASS` (about 52 in DOOM 3 BFG).
   1. No trailing `;`, so the next function gets a `MISSING` node.
   2. A macro list with these three names (expand to nothing) would clear them.
2. Macros that take a type: `va_arg( ap, char * )`, `MAX_TYPE( int )`.
3. Statement-like macros: `UNROLL1(OPER)`, `swapcode(…)`, `GRABBITS(20)`.
4. Grammar gaps.
   1. K&R implicit `int`: `static lastfps;`.
   2. Newer C++ keywords used as names: `requires`, `restrict`.
   3. Placement `new (tag) T *[n]`, pointer-to-member calls, a declaration right after `case`.
5. An Objective-C header with a `.h` name (`Q3Controller.h`).

## Against ADR 002

| ADR 002 item | Result | Met |
|---|---|---|
| cgo build on Linux, macOS, Windows | Workflow written; first green GitHub run pending (Stage 2, item 1) | Pending |
| Parse a real corpus (id C, one C++ project) | 2435 files, 37.6 MB, 0 parse failures | Yes |
| Measure `ERROR` rate and parse time | This report | Yes |
| Under 1% of C functions with `ERROR` nodes | Raw 11.95%; realistic 7.51%; realistic + macros 1.57% | No, not as written |
| "~ms per file" (comparison table) | p50 0.5–0.6 ms, p95 2–6 ms, max 44 ms | Yes |
| Error-tolerant: rest of file still parsed | Yes; whole-file `ERROR` wrappers still hold parsed functions | Yes |
| Junk in `#if 0` becomes `ERROR` | True but negligible: about 0.1 points at most | Yes |
| Heavy macro code produces `ERROR` nodes | The main cause; a short macro list removes 88% (3213 → 382) | Yes |

Per corpus, setup (c): DOOM 0.89% and Quake 0.82% meet the 1% target.
Quake III C (2.03%) does not; its `#ifdef MISSIONPACK` branches are the reason.
DOOM 3 BFG C++ sits at 1.00%.

## Recommendation

Accept ADR 002 with revisions.
Keep tree-sitter as the syntax layer; it is fast, never fails, and the problems have known, configurable causes.
The bar should be judged on a configured project, not on raw files.

Revisions to write into ADR 002 (and into ADR 006 for config keys):

1. Per-path `.h` language.
   1. A config setting with per-path overrides; default C.
   2. Later: take the language from `compile_commands.json` of including TUs.
   3. DOOM 3 BFG as C++: files with problems 52.21% → 33.33%; recognised functions 14517 → 16757.
   4. The function rate barely moves alone, but the macro gain needs the right grammar first.
2. Known-macro list.
   1. A config list of `NAME`, `NAME=body`, `NAME(params)=body`.
   2. Ship built-in sets for common cases: Windows calling conventions (`APIENTRY`, `WINAPI`, `CALLBACK`, `FAR`, `PASCAL`), id Tech (`ID_INLINE`, `QDECL`, event tables).
   3. The product version must keep byte offsets, unlike the spike's text expansion.
      1. Blank names and parentheses with spaces instead of rewriting.
      2. Otherwise issue positions drift.
3. Vendored and generated excludes.
   1. Stage 3 already plans `run.skip-dirs` and generated-file detection.
   2. Default skip list should cover common third-party dirs (`zlib`, `jpeg*`, SDK dirs).
   3. Data-table fragments (a `.h` that is only `{ … },` rows) should count as generated.
4. Restate the target.
   1. Metric: functions with problems, per language, on the configured setup.
   2. Target: under 2% now; aim for under 1% once `#ifdef` handling below exists.
   3. Drop error bytes as a quality metric; whole-file `ERROR` wrappers make it misleading.
5. Native linters must stay quiet inside `ERROR` and `MISSING` subtrees.
   1. A missed finding is better than a false one.
   2. `pkg/ccsyntax` should expose "has problems" per node for that.
6. Next experiment (not blocking acceptance): blank inactive `#ifdef` branches from a known define set.
   1. Generalise `BlankConstantConditionals` to `-D`/`-U` names from flags.
   2. The classifier puts 176 of the 382 remaining functions in this group, 135 of them in Quake III.
   3. Trade-off: only one branch is visible, which ADR 002 lists as a tree-sitter strength.

Rejecting ADR 002 is not justified.
The clang JSON AST would need a working build of each of these projects (Win32, DOS, MFC), which is exactly what the spike avoided.
