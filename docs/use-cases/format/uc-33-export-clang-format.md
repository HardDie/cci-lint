# UC-33: Give editors the layout

**Module:** `pkg/ccformatters/layout`
**Status:** Implemented
**Actors:** Developer
**Goal:** Editors format code like `cci-lint fmt`
**Preconditions:** `layout` is enabled

## Main scenario (happy path)

1. User runs `cci-lint config clang-format > .clang-format`.
2. The file has the layout as options of clang-format.
3. The editor uses it.

## Alternative scenarios and errors

* **1a. `layout` is not enabled:** Exit 3 with a hint.
* **2a. `label-indent` is above 0:** A comment says that only `cci-lint fmt` does it.
* **2b. The config changes later:** The file is old until the command runs again.

## Postconditions

* `cci-lint` itself does not read the file, also with `prefer-clang-format-file`.
