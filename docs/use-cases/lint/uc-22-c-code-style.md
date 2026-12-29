# UC-22: Check a C code style

**Module:** `pkg/cclinters`
**Status:** Implemented
**Actors:** Developer
**Goal:** The rules of the team's own C style are checked
**Preconditions:** None; rules 38 to 49 need compiler flags

## Main scenario (happy path)

1. User names the linters for the rules in `linters.enable`.
2. User sets their limits and patterns in `linters.settings`.
3. User runs `cci-lint run`.
4. Places that break a rule are issues.

## Alternative scenarios and errors

* **1a. A linter is not named:** It is off; `linters.default: all` turns it on.
* **2a. Unknown key or value:** Exit 3 with the schema error.
* **2b. Invalid regex:** Exit 3; the error names the setting.
* **3a. The parser does not understand a function:** Linters that need its structure skip it.

## Rules

1. File names: `file-name.pattern`.
2. Names that must not be used: `banned-api.identifiers`.
3. Names of include guards: `header-guard.name`.
4. Number of loops in a function: `function-length.loops`.
5. Side of the constant in a comparison: `yoda`.
6. Value of the first enum element: `enum-values`.
7. Code before the first `case`, and fall-through: `switch-cases`.
8. Number of `&&` and `||`: `condition-complexity`.
9. Standard headers in `<>`: `include-style`.
10. Lines in a file: `file-length`.
11. `#if` in functions and enums: `conditional-code`.
12. Typedefs for all types, named like the tag: `typedef-style`.
13. Functions in headers, `extern` in sources, file of `main()`: `declaration-place`.
14. Order of the parts of a file: `section-order`.
15. Doxygen comments and their place: `doxygen`.
16. `//` or `/* */`, and letters in comments: `comment-style`.
17. Parentheses, arguments, names and constants of macros: `macro-style`.
18. Labels and direction of `goto`: `goto-cleanup`.
19. Pointers after `free`, casts of `malloc`: `alloc-style`.
20. Initializers instead of `memset`: `zero-init`.
21. One exit in functions that allocate or open: `single-exit`.
22. Checks for `NULL`: `pointer-checks`.
23. Code in comments: `commented-code`.
24. Global variables that can change: `global-vars`.
25. Numbers without a name: `magic-numbers`.
26. Functions that end the program, for the rules above: `run.no-return`.
27. `struct` keyword instead of the typedef: `typedef-style.keyword`.
28. `static inline` in headers: `declaration-place.static-inline`.
29. Functions instead of macros: `macro-style.functions`.
30. `//` for one line, `/* */` for several: `comment-style.marks: by-length`.
31. Spaces before the labels of `goto`: `label-indent.spaces`.
32. Groups of includes, none twice: `include-order`.
33. Project headers in `<>`: `include-order.project`.
34. Local headers in quotes: `include-order.local`.
35. Both found by their place on the disk: `include-order.detect`.
36. Other rules for a part of the repository: `include-order.overrides`.
37. `src/` and `inc/` side by side as one module: `include-order.module-dirs`.
38. One variable per declaration, with a value: `one-declaration`, `init-variables`.
39. Names that are reserved: `reserved-names`.
40. Functions that should be `static`: `internal-linkage`.
41. Results that must be used: `unused-result.functions`.
42. Pointer parameters without `const`: `const-parameter`.
43. `strtok()`, `atoi()` and others: `thread-unsafe-calls`, `unchecked-conversion`.
44. `#if 1`: `constant-if-directive`.
45. Headers that include each other: `include-cycle`.
46. Variables that could point to `const`: `const-variable`.
47. Arithmetic in the condition of `?:`: `ternary-parentheses`.
48. Names that hide others: `shadowed-names`.
49. Values, members and functions that nobody uses: `unused-value`, `unused-member`, `unused-function`.

## Postconditions

* `run` changes no files.
