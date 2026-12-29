# UC-27: Use messages of cppcheck as a linter

**Module:** `pkg/cclinters/cppcheck`
**Status:** Implemented
**Actors:** Developer
**Goal:** A rule is checked without knowing the ids of cppcheck
**Preconditions:** Compiler flags, as for `cppcheck`

## Main scenario (happy path)

1. User names linters such as `shadowed-names` in `linters.enable`.
2. User runs `cci-lint run`.
3. cppcheck runs once per file for all of them.
4. Issues have the names of the linters.

## Alternative scenarios and errors

* **1a. `cppcheck` is off:** Named linters still run.
* **1b. `cppcheck` is on:** It shares the process and shows only its own groups.
* **1c. `unused-function` is on:** One more process reads all files.
* **1d. `cppcheck.suppress` has an id of a named linter:** A warning; it has no effect.
* **3a. cppcheck can't read a file:** A warning; with `cppcheck` on, an issue.
* **4a. `nolint:shadowed-names` on the line:** Only issues of that linter are hidden.

## Postconditions

* `run` changes no files.
