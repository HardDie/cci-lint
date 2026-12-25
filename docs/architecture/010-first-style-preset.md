# 10. First style preset

* **Status:** Accepted
* **Date:** 2026-12-24
* **Authors:** @HardDie

---

## Context

1. The first preset proves the whole design end to end.
2. Candidates.
   1. id Software coding conventions (id Tech 4 / Doom 3 era).
   2. Google C++ Style Guide.
3. Google style is already covered by existing tools.
   1. `clang-format BasedOnStyle: Google`.
   2. clang-tidy `google-*` checks.
4. id style is C-oriented and has rules no single tool covers.

## Considered options

1. **`idtech` first, `google` second**
   1. Won. Exercises all three layers: formatter config, clang-tidy config, native rules.
2. **`google` first**
   1. Lost. Mostly config files; leaves the native layer untested.

## Decision

Use option 1.

1. A preset is a named bundle of settings.
   1. Enabled with `presets: [idtech]`.
   2. User settings override preset values.
2. `idtech` contents, by layer.
   1. clang-format settings.
      1. Tabs, width 4.
      2. Attached braces; `else` on the closing brace line.
      3. Spaces inside parentheses: `if ( x )`, `x = ( y * 0.5f );`.
      4. `const` on the left: `const int *p`, not `int const *p`.
      5. Class members aligned in two columns: type, then name.
   2. clang-tidy `readability-identifier-naming`.
      1. Functions and methods: `CamelCase`.
      2. Variables and class variables: `camelBack`.
      3. Typedefs, structs, enums: `camelBack` with `_t` suffix.
      4. Enum constants and macros: `UPPER_CASE`.
      5. Classes: `id` prefix, then `CamelCase` (`idVec3`).
   3. Native rules.
      1. Recursive functions end in `_r` (syntax).
      2. Float literals carry an `f` suffix (tokens).
         1. A digit follows the point: `1.0f`, not `1.f`.
         2. Plain `double` literals need a `nolint` with a reason.
      3. Empty parameter lists are written `( void )` (syntax).
         1. Shown in every example; not stated as a rule.
         2. Off by default in the preset.
      4. Function definitions start with the standard header comment (syntax).
         1. `/*`, a `====` line, the function name, a description, a `====` line, `*/`.
      5. Classes start with the standard class header comment (syntax).
      6. Class member order (syntax).
         1. Friends, then public, protected, private.
         2. Variables before methods in each access level.
      7. Overloads only for a `const` twin (syntax, heuristic).
      8. File name matches the class without `id` (tokens).
         1. `idWinding` lives in `Winding.h` and `Winding.cpp`.
         2. Split files use `Winding_<part>.cpp`.
         3. Subsystem internals use `<Name>_local.h`.
   4. Other clang-tidy checks.
      1. `cppcoreguidelines-pro-type-const-cast`: avoid `const_cast`.
      2. `readability-make-member-function-const`: const methods.
   5. Additions of cci-lint, not in the document.
      1. `R_RenderView`: a subsystem prefix is fine.
      2. Constants may have any case.
      3. Tags of typedefs may end in `_s` and `_e`.
      4. Line length counts a tab as 4 columns.
      5. The project's `.clang-format` replaces the format settings.
      6. clang-format aligns local variables too; it can't do members only.
      7. Include guards may start with underscores.
3. Source: id Software, "Doom 3 Code Style Conventions".
   1. Copy read: <https://fabiensanglard.net/fd_proxy/doom3/CodeStyleConventions.pdf>.
   2. Every rule above maps to a line of that document.
4. Out of scope.
   1. id Studio tool class suffixes (`Dlg`, `Ctrl`, `Frm`, `View`).
   2. "Return `const` objects" and "use `const` as much as possible": judgment, not checkable.

## Consequences

### Positive

1. The first preset tests every subsystem.

### Negative and risks

1. Few current projects use id style, so it has limited direct demand.

### Neutral

1. `google` follows in a later stage (see [ROADMAP](../ROADMAP.md)).
