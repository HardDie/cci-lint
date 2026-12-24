# UC-02: Install tools with doctor

**Module:** `pkg/tools`
**Status:** Planned
**Actors:** Developer, CI job
**Goal:** Pinned clang-tidy, clang-format and cppcheck are ready to use
**Preconditions:** Network access, or a mirror set in `CCI_LINT_TOOLS_MIRROR`

## Main scenario (happy path)

1. User runs `cci-lint doctor`.
2. cci-lint prints each tool: wanted version, found version, path, status.
3. User runs `cci-lint doctor --install`.
4. Missing tools are downloaded for the current OS and arch.
5. Each file is checked against its pinned SHA-512.
6. Verified files go to the cache dir and become executable.
7. `doctor` now shows every tool as ok.

## Alternative scenarios and errors

* **4a. No build for this OS or arch:** Tool marked unsupported; a hint suggests `source: system`.
* **5a. Checksum mismatch:** File deleted; exit 3; nothing is installed.
* **2a. `source: system` and version out of range:** Status is warning, with both versions shown.

## Postconditions

* Later runs work offline with the cached tools.
