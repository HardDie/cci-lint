# UC-03: Generate a compilation database

**Module:** `pkg/compdb`
**Status:** Planned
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
* **4a. Build ignores `CC` and `CXX`:** No records; cci-lint suggests `--method=bear`.
* **4b. Build fails:** Records so far are kept; exit code of the build is returned.
* **3a. No build at all:** `cci-lint compdb synth` writes a database from fallback flags.

## Postconditions

* An existing database is replaced only when the new one is complete.
