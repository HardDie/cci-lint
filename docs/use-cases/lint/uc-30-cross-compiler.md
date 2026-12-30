# UC-30: Lint cross-compiled code

**Module:** `pkg/toolrun`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** Clang tools read the headers of the cross compiler, not of the host
**Preconditions:** The database names a gcc such as `aarch64-linux-gnu-gcc`, which runs on this machine

## Main scenario (happy path)

1. User runs `cci-lint run`.
2. cci-lint asks the compiler for its target and header directories.
3. clang-tidy and include-cleaner get both.
4. Issues are those of the code for that target.

## Alternative scenarios and errors

* **2a. A file is built with `-nostdinc`:** It gets the target, but no directories.
* **2b. The project has several cross compilers:** Each file gets the answer of its own.
* **2c. The compiler is missing or fails:** One warning; the tools may read the headers of the host.
* **2d. The flags are in a response file:** The same as 2c.
* **2e. The compiler has no target in its name:** cci-lint does not ask it.

## Postconditions

* A run does not change the database.
