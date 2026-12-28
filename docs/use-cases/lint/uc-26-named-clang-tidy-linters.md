# UC-26: Use a check of clang-tidy as a linter

**Module:** `pkg/cclinters/clangtidy`
**Status:** Implemented
**Actors:** Developer
**Goal:** A rule is checked without knowing clang-tidy
**Preconditions:** Compiler flags, as for `clang-tidy`

## Main scenario (happy path)

1. User names linters such as `identifier-naming` in `linters.enable`.
2. User sets them in `linters.settings`.
3. User runs `cci-lint run`.
4. clang-tidy runs once per file for all of them.
5. Issues have the names of the linters.

## Alternative scenarios and errors

* **1a. `clang-tidy` is off:** Named linters still run.
* **1b. `clang-tidy` is on:** It shares the process.
* **2a. Unknown kind of name or case:** Exit 3 with the schema error.
* **2b. The project has a `.clang-tidy`:** Its options do not change named linters.
* **2c. `clang-tidy.check-options` has options of a named linter:** A warning; they have no effect.
* **5a. `nolint:use-nullptr` on the line:** Only issues of that linter are hidden.
* **5b. `--fix`:** Fixes are made, but names are never changed.

## Postconditions

* `run` changes no files.
