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
* **3a. No database:** Fallback flags are used; with `-v`, a hint names `cci-lint compdb detect`.
* **3b. `run.compile-commands` is missing or malformed:** Exit 3; the error names the file.
* **3c. A discovered database is malformed:** A warning is printed; the next one is tried.
* **4a. Tool missing, auto-install off:** Exit 3 with a hint to run `cci-lint doctor --install`.
* **4b. Tool unusable:** Exit 3; the error names the tool and the linters that need it.
* **5a. Timeout:** Running linters stop; exit 4; partial issues are printed.
* **6a. Invalid config:** Exit 3 with the schema error and its path.

## Implementation status

* Done: steps 1 to 3, 5 to 8; alternatives 2a, 3a, 3b, 3c, 5a, 6a.
* File selection is described in [UC-10](uc-10-select-files.md).
* Step 4 and 4a work, but no linter needs an external tool yet (Stage 5).
* Without a database the run goes on; no linter needs flags yet.

## Postconditions

* No files are changed unless `--fix` was given.
