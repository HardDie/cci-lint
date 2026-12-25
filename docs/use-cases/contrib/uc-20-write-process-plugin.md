# UC-20: Write a process plugin

**Module:** `pkg/cclinters/processplugin`
**Status:** Implemented
**Actors:** Developer
**Goal:** A program in any language works as a linter
**Preconditions:** `cci-lint` is installed; the program can run

## Main scenario (happy path)

1. Developer writes a program.
   1. It reads one JSON request from stdin.
   2. It writes one JSON response to stdout.
2. Developer adds it to `linters.custom` with `type: process`.
3. Developer adds its name to `linters.enable`, or runs with `-E`.
4. `cci-lint run` starts it once for all files.
5. Its issues are printed under its name.
6. `// nolint:<name>` and exclusion rules work with that name.
7. `cci-lint linters` lists it.

## Alternative scenarios and errors

* **2a. `compiler-flags: true`:** The request also has the compiler calls.
* **2b. The name is taken, or `path` is missing:** Exit code 3.
* **3a. The plugin is not enabled:** It does not run.
* **4a. The program is missing or not executable:** Exit code 3.
* **4b. The program fails:** The end of its stderr is printed; exit code 3.
* **4c. The response is not valid:** No issue of it is used; exit code 3.
* **4d. The response has `error`:** Its issues are printed; exit code 3.
* **5a. An issue is outside of the linted files:** It is dropped.
* **5b. `--fix`:** The edits of the issues are made.
* **5c. `-v`:** The stderr of the program is printed.

## Postconditions

* The plugin is used like a built-in linter.
