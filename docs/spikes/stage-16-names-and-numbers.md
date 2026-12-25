# Stage 16: false reports of the name, number and text linters

1. Question
   1. How many reports of the Stage 16 linters are false?
   2. Which of them can be in the group `fast`?
   3. When is the fix of `repeated-words` safe?
2. Setup
   1. The Stage 2 corpus: Doom, Quake, Quake III, DOOM 3 BFG.
   2. Parser options as in a real run.
   3. Reports were read by AI agents, most as single lines.
   4. False means: against the rule, or wrong advice.
   5. Cheap causes were fixed after the reading; the table shows both.

## Results

| Linter | Reports | Read | False | False after the fixes |
|---|---|---|---|---|
| `ascii-names` with `strings` | 21 | 21 | 0 | 0 |
| `bidi-chars` | 0 | 0 | unknown | unknown |
| `global-vars`, sample | 13749 | 152 | 0 | 0 |
| `global-vars`, odd shapes | same | about 200 | 15 | 12 |
| `magic-numbers` | 33171 | 216 | 2 | 0, the rule was described wrong |
| `repeated-words` | 73 | 73 | 12 | 3 of 64 |

## What follows

1. `global-vars` and `magic-numbers` are in no group.
   1. They are right by the rule, but have thousands of reports in old code.
2. The 12 false reports of `global-vars` are in one generated file, `gram.c`.
   1. It hides `const` in a macro, `YYCONST`; the setting `ignore` helps.
3. `repeated-words` has a fix only for words such as `the` and `of`.
   1. The 3 false reports that stay are good English: `in state state`.
   2. All wrong fixes of the first version were for other words.
4. No identifier of the corpus has a character that is not ASCII.
   1. So the default of `ascii-names` is only tested in unit tests.
   2. The same is true for all of `bidi-chars`.
5. Git 2.98 and Emacs (`aeb1ed0`) were linted later, with all native linters.
   1. `switch-cases` had 49 reports in Git, 45 of them after calls such as `die()`.
   2. With `run.no-return`, 4 are left, and all are right.
   3. `global-vars` took the macro in `} GCALIGNED_STRUCT;` for a variable, 18 times.
   4. `repeated-words` took `nil nil` for a mistake, 6 times.
