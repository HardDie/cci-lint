# UC-01: Lint a project

**Module:** `pkg/commands`
**Status:** Implemented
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
* **3a. No database:** Fallback flags are used; without any, a warning names `cci-lint compdb detect`.
* **3b. `run.compile-commands` is missing or malformed:** Exit 3; the error names the file.
* **3c. A discovered database is malformed:** A warning is printed; the next one is tried.
* **4a. Tool missing, auto-install off:** Exit 3 with a hint to run `cci-lint doctor --install`.
* **4b. Tool unusable:** Exit 3; the error names the tool and the linters that need it.
* **5a. Timeout:** Running linters stop; exit 4; partial issues are printed.
* **6a. Invalid config:** Exit 3 with the schema error and its path.
* **5b. Code does not compile:** The compiler error is an issue of `typecheck`.
* **5c. A linter fails:** The others go on; issues are printed; exit 3.
* **5d. No C or C++ compiler:** `compiler-warnings` fails with a hint; exit 3.
* **5e. A formatter is enabled:** Badly formatted places are issues, see [UC-11](../format/uc-11-format-code.md).
* **5f. Native linters can't read some functions:** A warning gives their number; `-v` lists them.
* **5g. Files did not change:** Their results are reused, see [UC-21](uc-21-reuse-results.md).
* **5h. A tool exceeds `tools.timeout`:** It is killed; exit 4; other issues are printed.

## Implementation status

* Done: all steps and alternatives.
* File selection is described in [UC-10](uc-10-select-files.md).
* Issue filters are described in [UC-13](uc-13-filter-issues.md), `--fix` in [UC-12](uc-12-fix-issues.md).

## Postconditions

* No files are changed unless `--fix` was given.
