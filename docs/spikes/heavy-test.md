# Heavy test on linux, git and emacs

1. Question
   1. Does cci-lint survive large code it was not written for?
   2. Are the findings right?
2. Setup
   1. Sources: linux `a79543c10`, emacs `aeb1ed0` and git `dec13ab`, or later.
   2. Apple silicon, 10 cores, 16 GB.
   3. First the sources were linted without a build.
   4. Then git and emacs were built under `compdb wrap`; see "With a real build".

## Functions that native linters can't read

| Code | Functions | Before | After guessing macros |
|---|---|---|---|
| linux | 791,000 | 16.5% | 0.8% |
| git | 12,600 | 10.5% | 0.2% |
| emacs | 12,000 | 14.6% | 2.4% |

1. Such functions are skipped; a warning gives their number since this test.
2. Causes: attribute macros, loop macros, types as macro arguments.
3. No id Software function was lost; Quake III and DOOM 3 BFG gained some.

## Speed of the native linters

| Code | Files | Time | Memory |
|---|---|---|---|
| linux | 65,000 | 65 s | 3.5 GB |
| emacs | 665 | 2.4 s | 0.2 GB |
| git | 992 | 1.1 s | 0.1 GB |

1. Parsing is over 90% of the work.
2. The memory goes to register headers of up to 24 MB and 1.5 million issues.
3. clang-tidy, cppcheck and warnings on git: 3 minutes.

## What was fixed

1. The parser guesses unknown macros: ADR 002 item 8.13.
2. cppcheck gave up on nearly all of git after one attribute.
   1. Findings rose from 29 to about 610 after a second try without attributes.
   2. git also needed `-DREG_STARTEND`, as system headers are not read.
   3. A warning now counts the files that were not checked.
3. Five clang-tidy checks and one of cppcheck are off: they reported idioms.
4. `misspell` had wrong entries, such as `hardlinked` and `Sandstrom`.

## What held

1. No crash, no failed file.
2. `--fix` changed 1,672 of 7,942 files and no token of the program.
   1. A second run found nothing more to fix.
3. `--timeout` stopped a run on all of linux within 3 seconds.
4. `--new` on linux takes 8 seconds.

## With a real build

1. `cci-lint compdb wrap -- make -j8 NO_RUST=1 all` in git.
   1. 12 seconds; 575 sources recorded.
   2. A build that failed half way kept its records and its exit code.
2. Bugs found and fixed.
   1. clang-tidy failed on 546 files: git has a precompiled header.
   2. cppcheck gave up on 587 of 646 files at `#error` lines.
      1. Now 26, all outside of the build.
   3. The probe `cc -x c /dev/null` was recorded as a source.
3. Findings on git: clang-tidy 267, cppcheck 603, warnings 251.
4. No compile error is reported for a source that git builds.
5. Time: 3.6 minutes, 75% of it clang-tidy.
6. Emacs: `configure --without-all --without-x --with-ns=no`, then `make src lib-src`.
   1. 31 seconds; 178 sources recorded; the built binary works.
   2. No compile error is reported for a source that emacs builds.
   3. clang-tidy 386 findings, 170 of them dead stores; 14 warnings; 2.3 minutes.
   4. cppcheck gives up on most files, also after two fixes made here.
      1. It fails at an empty `# if` in a disabled block; gnulib writes one.
      2. It can't read `EMACS_INT (XLI) (Lisp_Object o)`.
      3. The run warns with the number of files.

## Known limits

1. Emacs `DEFUN` and similar macros need `run.macros.known`.
2. Default skip rules hide `mediatek/jpeg` and one `asm/vendor` in linux.
3. Kernel headers with generated parts need a build for clang-tidy.
4. Linux was not built.
