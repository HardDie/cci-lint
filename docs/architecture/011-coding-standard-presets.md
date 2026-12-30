# 11. Coding standard presets: MISRA C, Linux kernel, SEI CERT C

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. Three more references were requested.
   1. MISRA C.
   2. Linux kernel coding style.
   3. SEI CERT C Coding Standard.
2. They are of two kinds.
   1. Style guide: Linux kernel (like `idtech`, [010](010-first-style-preset.md)).
   2. Safety and security standards: MISRA C, CERT C.
      1. Users need to know which rules are checked, not just issues.
3. MISRA C findings.
   1. cppcheck covers MISRA C:2012 with amendments.
      1. Its page: "almost all" rules; with a compiler, full coverage.
      2. Rules 1.1 and 1.2 are left to the compiler.
   2. Newer editions (MISRA C:2023) are not listed on that page.
   3. MISRA rule texts are copyrighted.
      1. Users must supply their own licensed rule texts file.
   4. clang-tidy has no `misra-*` module.
4. SEI CERT C findings.
   1. Current release: 2016 Edition, with errata; the site is a work in progress.
   2. Guidelines are rules (normative) and recommendations.
   3. IDs: category prefix, number, language suffix (`EXP33-C`).
   4. clang-tidy has about 42 `cert-*` checks, many of them aliases.
   5. cppcheck had a small `cert` addon; current releases do not (seen in 2.23.0).
5. Linux kernel style findings (`process/coding-style`).
   1. Tabs, 8 wide; no trailing whitespace.
   2. Preferred limit: 80 columns; user-visible strings are never split.
   3. K&R braces; function opening brace on its own line.
   4. Space after `if`, `for`, `while`, `switch`, `case`, `do`.
   5. No space after `sizeof`, `typeof`, `alignof`, `__attribute__`.
   6. `*` binds to the name: `char *p`.
   7. Names: `lower_case`; no Hungarian notation.
   8. No `typedef` for structs and pointers, with listed exceptions.
   9. Short functions; about 5 to 10 local variables.
   10. Multi-statement macros use `do { } while (0)`.
   11. Multi-line comments: `/*`, ` * ` lines, ` */`.
   12. The guide points to `clang-format`; the kernel tree has `.clang-format` and `scripts/checkpatch.pl`.

## Considered options

1. **Presets plus a rule coverage map per standard**
   1. Won. Users see which rules are checked, by what, and which are not.
2. **Presets only**
   1. Lost. A clean run would look like compliance, which it is not.
3. **Own MISRA and CERT engines in Go**
   1. Lost. cppcheck and clang-tidy already do the semantic work.

## Decision

Use option 1.

1. New presets.
   1. `linux-kernel`.
   2. `misra-c-2012`.
   3. `cert-c`.
2. Each standard has a coverage map in `pkg/standards/<name>/rules.yaml`.
   1. Per rule: ID, category, the linter and check that cover it.
   2. Coverage status: `full`, `partial`, `none`.
   3. Only IDs and our own short titles; never copyrighted rule texts.
3. Issues carry the standard rule IDs they map to.
   1. Shown in text output, e.g. `[MISRA C:2012 10.4]`, `[CERT EXP33-C]`.
   2. Written as SARIF taxa.
4. `cci-lint standards coverage <name>` prints the coverage map.
   1. Makes clear which rules need manual review.
5. `misra-c-2012` contents.
   1. cppcheck with the `misra` addon.
   2. `linters.settings.cppcheck.misra.rule-texts`: path to the user's licensed file.
   3. Rules 1.1 and 1.2: `compiler-warnings` with strict standard flags (`-std=c99 -pedantic-errors` or `c11`).
6. `cert-c` contents.
   1. clang-tidy `cert-*` and matching `bugprone-*` checks.
   2. clang static analyzer checks.
   3. No cppcheck addon: `cert` was removed upstream.
   4. Rules and recommendations can be turned on separately.
      1. Recommendations are a preset of their own: `cert-c-recommendations`.
   5. cppcheck and compiler warnings are used too, without an addon.
   6. If a check is wider than the rule, only its `cert-*` alias is mapped.
7. `linux-kernel` contents.
   1. `layout` settings written from the documented rules.
      1. Not a copy of the kernel's `.clang-format`, to keep licenses apart.
      2. `prefer-clang-format-file` still uses a project's own kernel `.clang-format`.
   2. `identifier-naming`: `lower_case` everywhere, macros `UPPER_CASE`.
   3. Native rules.
      1. `typedef-style`: no `typedef` of structs or pointers (syntax).
      2. `local-vars`: max local variables per function, default 10 (syntax).
      3. `macro-style`: multi-statement macros wrapped in `do { } while (0)` (tokens).
      4. `comment-style`: kernel multi-line comment form (tokens).
      5. `line-length` with tab width 8, limit 80, strings exempt (tokens).
   4. Optional `checkpatch` linter.
      1. Runs `scripts/checkpatch.pl` when Perl and the script exist.
      2. `linters.settings.checkpatch.path`; doctor does not download it.
      3. The preset does not turn it on.
      4. Its license, GPL-2.0-only, keeps it out of this repo.
8. cci-lint never claims certification.
   1. Output and docs say "checked rules", not "compliant".
9. How issues get their rules.
   1. `pkg/standards` compares the linter and the check at the end of the text.
   2. It happens only if a preset of the standard is active.
   3. One issue may be about several rules.
   4. `unlabelled` in a map: the check covers the rule, but gives no label.
      1. For checks that are about many rules, such as clang-format.
10. Where the rules are shown.
    1. Behind the text in all formats but JSON, which has `Rules`.
    2. SARIF: also one taxonomy per active standard.
       1. It has only the rules that results name.
       2. GitHub does not show taxa, so the labels stay in the message.
    3. Fingerprints of Code Climate ignore the labels.
11. The presets of MISRA and CERT show all issues.
    1. No limit per linter or text; several issues per line.
12. IDs of `linux-kernel` rules are ours: section number and a letter.
    1. Example: `3.1a`.
    2. Limits: 48 lines and 10 variables per function, nesting 2.
13. The MISRA addon: `linters.settings.cppcheck.misra`.
    1. Keys: `enable`, `rule-texts`.
    2. Python 3.7 or newer must be on `PATH`; it is not downloaded.
    3. Each process has a temp build dir: nothing is written to the sources.
    4. Rules about several files are computed in Go: 2.3 to 2.5, 5.6 to 5.9, 8.5 to 8.7.
       1. Some of them need all files, so diff mode skips these.
    5. cppcheck starts the addon through a shell.
       1. Files with unsafe names are skipped with a warning.
    6. C++ files are skipped.
    7. Known wrong reports of 7.3, 12.3 and 19.2 are dropped.
14. Categories of MISRA rules were compared with public tables of tool vendors.
15. `standards list` and `standards coverage` print text, JSON or Markdown.
16. Python and Perl stay for now.
    1. Python is only for the MISRA addon, Perl only for `checkpatch`.
    2. If we need to add or change checks of these scripts, we don't patch them.
       1. Those checks become native Go linters.
    3. `checkpatch.pl` is GPL-2.0-only: write from the kernel documentation.
       1. Do not port its code.

## Consequences

### Positive

1. Safety teams get a rule-by-rule view.
2. The same linters serve several standards through the map.

### Negative and risks

1. MISRA C:2023 and later need an addon that may not exist in cppcheck OSS.
2. Coverage maps must be updated when tool versions change.
3. Heuristic syntax rules can misreport against semantic standards.
   1. Map entries for them are `partial`, never `full`.
4. The MISRA addon is slow: 56 s for the 72 files of DOOM.
   1. The cache helps from the second run on.
5. Linting a part of a project gives false 2.x and 8.7 reports.
6. Several programs in one project give false 8.6 reports.

### Neutral

1. MISRA C++ and CERT C++ can reuse the same mechanism later.
