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
7. `linux-kernel` contents.
   1. clang-format settings written from the documented rules.
      1. Not a copy of the kernel's `.clang-format`, to keep licenses apart.
      2. `style: file` still uses a project's own kernel `.clang-format`.
   2. clang-tidy naming: `lower_case` everywhere, macros `UPPER_CASE`.
   3. Native rules.
      1. `no-typedef-struct`: no `typedef` of structs or pointers (syntax).
      2. `local-vars`: max local variables per function, default 10 (syntax).
      3. `macro-do-while`: multi-statement macros wrapped in `do { } while (0)` (tokens).
      4. `comment-style`: kernel multi-line comment form (tokens).
      5. `line-length` with tab width 8, limit 80, strings exempt (tokens).
   4. Optional `checkpatch` linter.
      1. Runs `scripts/checkpatch.pl` when Perl and the script exist.
      2. Tool source `system` or `path` only; doctor does not download it.
8. cci-lint never claims certification.
   1. Output and docs say "checked rules", not "compliant".

## Consequences

### Positive

1. Safety teams get a rule-by-rule view.
2. The same linters serve several standards through the map.

### Negative and risks

1. MISRA C:2023 and later need an addon that may not exist in cppcheck OSS.
2. Coverage maps must be updated when tool versions change.
3. Heuristic syntax rules can misreport against semantic standards.
   1. Map entries for them are `partial`, never `full`.

### Neutral

1. MISRA C++ and CERT C++ can reuse the same mechanism later.
