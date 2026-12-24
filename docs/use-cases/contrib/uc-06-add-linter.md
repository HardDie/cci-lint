# UC-06: Add a new linter

**Module:** `pkg/cclinters`
**Status:** Implemented
**Actors:** Contributor
**Goal:** A new linter is listed, configurable and tested
**Preconditions:** Repo cloned; `mise install` done

## Main scenario (happy path)

1. Contributor creates `pkg/cclinters/<name>/<name>.go`.
2. Contributor writes testdata with `// want "regexp"` comments.
3. Contributor adds a settings struct, if needed.
4. Contributor adds one entry to `pkg/lint/lintersdb/builder_linter.go`.
5. Contributor adds the name and settings to the schema and the reference config.
6. `mise run test` passes.
7. `cci-lint linters` lists the new linter.

## Alternative scenarios and errors

* **1a. Linter wraps a tool:** Contributor adds the tool to the doctor manifest.
* **4a. Entry not alphabetical:** A registry unit test fails.
* **5a. Name missing in the schema:** A registry unit test fails.

## Postconditions

* The linter can be enabled from `.cci-lint.yml`.
