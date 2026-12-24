# UC-10: Select files to lint

**Module:** `pkg/fsutils`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** Only the project's own, hand-written files are linted
**Preconditions:** cci-lint binary on `PATH`

## Main scenario (happy path)

1. User runs `cci-lint run`.
2. cci-lint walks the working directory for C and C++ files.
3. Hidden directories are skipped.
4. Common third-party directories are skipped.
   1. Examples: `third_party`, `vendor`, `zlib-1.3`, `jpeg-6b`.
5. Directories that match `run.skip-dirs` are skipped.
6. Generated files are skipped.
   1. A marker such as `DO NOT EDIT` in the leading comments.
   2. A header that holds only a table of literals.
7. Linters run on the remaining files.

## Alternative scenarios and errors

* **1a. A path is named:** That file or directory is linted, even if a rule matches it.
  * Rules still apply to other directories and generated files below it.
* **4a. `run.skip-dirs-use-default: false`:** Third-party directories are linted.
* **6a. `linters.exclusions.generated: strict`:** Only `Code generated … DO NOT EDIT.` counts.
* **6b. `linters.exclusions.generated: disable`:** Generated files are linted.
* **7a. Nothing remains:** Exit 5; the error counts what was skipped.
* **7b. `-v` given:** Every skipped directory and file is logged.

## Postconditions

* No files are changed.
