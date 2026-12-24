# UC-01: Lint a project

**Module:** `pkg/commands`
**Status:** In progress
**Actors:** Developer, CI job
**Goal:** All enabled linters report issues in one output
**Preconditions:** cci-lint binary on `PATH`

## Main scenario (happy path)

1. User runs `cci-lint run` in the project.
2. cci-lint finds `.cci-lint.yml` upward from the working dir.
3. cci-lint finds `compile_commands.json`.
4. Doctor ensures the pinned tools are in the cache.
5. Enabled linters run in parallel.
6. Processors filter and sort issues.
7. Issues print as `file:line:col: message (linter)`.
8. Exit code is 1 if any issue remains, else 0.

## Alternative scenarios and errors

* **2a. No config file:** Defaults are used; the `standard` group runs.
* **3a. No database:** Fallback flags are used; a hint names `cci-lint compdb detect`.
* **4a. Tool missing, auto-install off:** Exit 3 with a hint to run `cci-lint doctor --install`.
* **5a. Timeout:** Running linters stop; exit 4; partial issues are printed.
* **6a. Invalid config:** Exit 3 with the schema error and its path.

## Implementation status

* Done: steps 1, 2, 5 to 8; alternatives 2a, 5a, 6a.
* Not yet: steps 3 and 4 (compilation database, doctor).

## Postconditions

* No files are changed unless `--fix` was given.
