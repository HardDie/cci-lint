# UC-03: Generate a compilation database

**Module:** `pkg/compdb`, `pkg/ccwrap`, `pkg/buildsys`
**Status:** Implemented
**Actors:** Developer
**Goal:** `compile_commands.json` exists and matches the real build
**Preconditions:** The project builds on this machine

## Main scenario (happy path)

1. User runs `cci-lint compdb detect`.
2. cci-lint names the build system and the command to use.
3. For Make, user runs `cci-lint compdb wrap -- make -j8`.
4. The shim records each compiler call and runs the real compiler.
5. cci-lint merges the records into `compile_commands.json`.
6. `cci-lint run` now uses it.

## Alternative scenarios and errors

* **2a. CMake found:** cci-lint prints `-DCMAKE_EXPORT_COMPILE_COMMANDS=ON`.
* **4a. Build calls the compiler by absolute path:** No records, exit 3; cci-lint suggests `--method=bear`.
* **4c. Nothing to rebuild:** No records, exit 3; cci-lint suggests a clean build.
* **4d. Incremental build:** Files that were not rebuilt keep their old entries.
* **4b. Build fails:** Records so far are kept; exit code of the build is returned.
* **3a. No build at all:** `cci-lint compdb synth` writes a database from fallback flags.
* **2b. No known build system:** Exit 3; the error names `compdb synth` and `compdb wrap`.
* **2c. A database exists already:** `compdb detect` names it first.
* **3b. clang `-MJ` fragments:** `cci-lint compdb merge <dir>` joins them.
* **3c. `synth` finds an existing database:** Exit 3; `--force` replaces it.
* **3d. `run.fallback` changes after `synth`:** User runs `synth --force` again.
* **5a. A fragment is malformed:** Exit 3; the error names the file.
* **5b. Another tool needs absolute paths:** User adds `--absolute`.

## Postconditions

* An existing database is replaced only when the new one is complete.
* Paths below the project are relative: [UC-29](uc-29-move-compdb.md).
