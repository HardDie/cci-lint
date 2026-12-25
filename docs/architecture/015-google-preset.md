# 15. Google preset

* **Status:** Accepted
* **Date:** 2026-12-25
* **Authors:** @HardDie

---

## Context

1. `google` is the second style preset, after `idtech` ([010](010-first-style-preset.md)).
2. Source: Google C++ Style Guide.
   1. <https://google.github.io/styleguide/cppguide.html>, read on 2026-12-25.
3. clang-format and clang-tidy know most of the guide.
4. Code written as in the guide must have no issues.

## Considered options

1. **Named checks, native linters for the rest**
   1. Won. Each check maps to a rule of the guide.
2. **All of `google-*`**
   1. Lost. It has Objective-C and googletest checks.
   2. New clang-tidy versions could add issues.
3. **Only `BasedOnStyle: Google` and clang-tidy**
   1. Lost. Member order, guards and blank lines stay unchecked.
4. **cpplint**
   1. Lost. It needs Python and repeats the checks above.

## Decision

Use option 1.

1. `run` settings.
   1. `.h` files are C++.
   2. Files without compiler flags use C++20, the version of the guide.
2. clang-format.
   1. `fallback-style: Google`.
   2. A `.clang-format` of the project wins.
3. clang-tidy, the `google-*` checks.
   1. `build-namespaces`, `build-using-namespace`, `global-names-in-headers`.
   2. `default-arguments`, `explicit-constructor`, `runtime-operator`.
   3. `runtime-int`, `runtime-float`, `readability-casting`.
   4. `readability-namespace-comments`, `readability-todo`.
   5. `readability-braces-around-statements`.
      1. A short body may stand on the next line without braces.
4. clang-tidy, other checks.
   1. `modernize-use-nullptr`, `modernize-use-override`.
   2. `bugprone-switch-missing-default-case`.
5. clang-tidy `readability-identifier-naming`.
   1. Types, concepts and type parameters: `CamelCase`.
   2. Functions: `CamelCase`.
   3. Variables and parameters: `lower_case`.
   4. Private and protected members: `lower_case_`.
   5. Public members: `lower_case`, as in structs.
   6. Static members: with or without the last underscore.
   7. Constants and enumerators: `kCamelCase`.
      1. `kAndroid8_0_0` is fine.
      2. Local constants may also be `lower_case`.
   8. Namespaces: `lower_case`. Macros: `UPPER_CASE`.
6. Native linters.
   1. `line-length`: 80.
      1. Not for includes, using-declarations, guards and URLs.
      2. Not for lines that end in a string or have one word.
   2. `header-guard`: `#ifndef`, no `#pragma once`.
   3. `member-order`: public, protected, private.
      1. Variables after methods; constants anywhere.
      2. Structs may have variables first.
   4. `float-literal`: digits on both sides of the point, no suffix needed.
   5. `whitespace`: line ends and edges of blocks.
7. Additions of cci-lint, not in the guide.
   1. Names of the standard library: `value_type`, `is_foo_v`, `npos`.
   2. One capital letter for a template value: `size_t N`.
   3. Files end with one line break.
8. Out of scope.
   1. File names: `file-name` expects the name of the class.
   2. The text of include guards.
   3. `include-cleaner`: the guide asks for it.
      1. It needs exact compiler flags; projects enable it themselves.
   4. License text: `file-header` needs a template.
   5. Function length: the guide has no hard limit.
   6. Exceptions, RTTI, comments, ownership.

## Consequences

### Positive

1. One line of config covers format, names and layout.
2. The native part works without tools.

### Negative and risks

1. Any function in `lower_case` passes.
   1. Accessors can't be told from other functions.
2. Long lines inside raw strings are issues.
   1. They need an exclusion.
3. Constants that look like functions are issues.
   1. They need a `nolint`.
4. `long double` and `1248e6`: only the first is found.

### Neutral

1. `[idtech, google]` works, but keeps linters and options of both.
   1. The two styles contradict each other; use one.
