# UC-09: List linters

**Module:** `pkg/lint/lintersdb`
**Status:** Implemented
**Actors:** Developer
**Goal:** The user sees which linters will run and which will not
**Preconditions:** cci-lint binary on `PATH`

## Main scenario (happy path)

1. User runs `cci-lint linters`.
2. cci-lint loads the config like `run` does.
3. cci-lint prints enabled linters: name, description, groups.
4. cci-lint prints disabled linters the same way.

## Alternative scenarios and errors

* **1a. `--default`, `-E`, `-D` given:** They change the lists like in `run`.
* **2a. Unknown linter in `enable` or `disable`:** Exit 3 with the name.
* **2b. Invalid config:** Exit 3 with the schema error.

## Postconditions

* Nothing is linted.
