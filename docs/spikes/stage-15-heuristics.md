# Stage 15: false reports of the heuristic linters

1. Question
   1. How many reports of the wave 4 linters are false?
   2. Which settings should be on by default?
2. Setup
   1. The Stage 2 corpus: Doom, Quake, Quake III, DOOM 3 BFG; 2435 files.
   2. Parser options as in a real run.
   3. Reports were read by AI agents, with the lines around them, not whole functions.
   4. False means: against the rule, or wrong advice. It does not mean "no bug".

## Results

| Linter | Setting | Reports | Read | False |
|---|---|---|---|---|
| `alloc-style` | `null-after-free` | 10; 41 with project functions | 51 | 4 |
| `alloc-style` | `no-cast` | 29; 167 with project functions | about 50 | 0 |
| `commented-code` | default | 2619 | 70 | 0 |
| `commented-code` | `whole-file` | 3570 | 70 | 9 |
| `goto-cleanup` | `forward-only` | 161 | about 45 | 0 |
| `goto-cleanup` | `early-exit` | 0 | 0 | unknown |
| `pointer-checks` | `results` | 139 | 139 | 0 |
| `pointer-checks` | `parameters` | 7201 | about 210 | 0 |
| `single-exit` | default list | 17 | 17 | 0 |
| `single-exit` | with 45 project functions | 59 | 59 | 3 |
| `zero-init` | `memset` | 129 | 52 | 0 |
| `zero-init` | `uninitialized` | 3064 | about 120 | 0 |

## What follows

1. `parameters` and `uninitialized` are off by default.
   1. They are right by the rule, but few of their reports are bugs.
2. `early-exit` has no true report on real code yet, only in unit tests.
   1. The corpus has few cleanup labels.
   2. A first version had 8 false reports of 9, so it now wants a call that releases something.
3. The false reports of `whole-file` are prototypes that serve as documentation.
   1. All 9 are in one file, `macosx_qgl.h`.
4. Unknown functions that do not return cause some false reports of `alloc-style`.

## Settings of wave 5

1. Same corpus, after two rounds of fixes.
2. Read by one AI agent: only the line of the report, not its uses.

| Linter | Setting | Reports | Read | False |
|---|---|---|---|---|
| `macro-style` | `functions` | 460 | 45 | 1 |
| `typedef-style` | `keyword` | 2529 | 40 | 0 |
| `comment-style` | `marks: by-length`, wants `/* */` | 8943 | 25 | 0 |
| `comment-style` | `marks: by-length`, wants `//` | 5546 | 25 | 0 |
| `declaration-place` | `static-inline` | 2 | 2 | 0 |

1. The false one is `CONST_FLOORPOWEROF10`: other files need it as a constant.
2. Fixed in the first round.
   1. `functions` reported macros that use local variables of the caller.
   2. `by-length` counted empty lines and rules such as `// ====`.
