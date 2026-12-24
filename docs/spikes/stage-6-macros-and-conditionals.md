# Stage 6: known macros and split conditionals

1. Question
   1. How many functions can native linters not read?
   2. Does the parser need the build's `-D` and `-U` flags?
2. Setup
   1. Corpus and file filters of the [Stage 2 report](stage-2-tree-sitter.md), setup "real".
   2. Metric: functions with an `ERROR` or `MISSING` node inside.
   3. Rerun: `mise run spike:corpus`, `mise run spike:parse`; see the "product" runs.

## Results

| Corpus | Functions | As written | Macro sets | Macro sets and split conditionals |
|---|---|---|---|---|
| doom | 785 | 1.78% | 1.78% | 1.40% |
| quake | 4050 | 0.96% | 0.82% | 0.17% |
| quake3, C | 7832 | 11.46% | 2.16% | 0.60% |
| quake3, C++ | 2898 | 8.69% | 0.76% | 0.35% |
| doom3bfg, C++ | 16129 | 12.46% | 0.63% | 0.60% |

1. All corpora together: about 0.5%, for C and for C++.
   1. Stage 2 reached 1.20% with hand-picked macros.
   2. The 1% target of ADR 002 item 6.4 is met.
   3. DOOM alone stays above it: 11 functions of 785.
2. Parse time grows by 11% to 57%, since files with problems are parsed again.
   1. The median stays under 1 ms, the worst file under 0.1 s.
   2. Measured before tree-sitter was switched to C `malloc`.

## Does it need build flags?

| Quake III, branch to keep | Functions with problems |
|---|---|
| First one | 0.53% |
| Chosen with `-D MISSIONPACK` | 0.53% |
| Chosen with `-U MISSIONPACK` | 0.44% |

1. Quake with `GLQUAKE` and `_WIN32` on or off: 0.17% each time.
2. So the choice hardly matters, and native linters stay free of flags.
3. `debug parse -D` and `-U` stay for measuring.

## How it works

1. A file that parses without problems is left alone.
2. Uses of known macros are blanked with spaces.
3. A conditional that cuts through a statement keeps one branch.
   1. The first one that is not `#if 0`.
   2. Conditionals around whole statements keep all branches.
4. Each step is taken only if it leaves fewer problems.
5. Positions and texts are those of the file.
