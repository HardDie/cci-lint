# UC-29: Use a database at another path

**Module:** `pkg/compdb`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** One `compile_commands.json` works on the host and in a container
**Preconditions:** The project builds on one of them

## Main scenario (happy path)

1. User creates the database with `compdb wrap` or `compdb synth`.
2. cci-lint writes paths below the project relative.
3. User mounts the project into a container, at another path.
4. User runs `cci-lint run` there.
5. cci-lint resolves the paths against the new place.
6. Tools get temporary databases with the resolved directory.

## Alternative scenarios and errors

* **1a. CMake wrote the database:** `cci-lint compdb merge build/compile_commands.json` converts it.
* **1b. CMake wrote it in the container:** User converts it there.
* **2a. A path is outside the project:** It stays absolute.
* **2b. A macro value has a path:** It stays absolute.
* **2c. clangd uses the file too:** User adds `--absolute`; the file then works at one path only.
* **4a. The container has no such system headers:** The tools report them as missing.
* **4b. The host has another OS:** Its flags, such as `-arch`, may fail; User creates the database in the container.

## Postconditions

* A run does not change the database.
