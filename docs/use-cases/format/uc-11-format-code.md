# UC-11: Format the code

**Module:** `pkg/ccformatters`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** All files follow the project's style
**Preconditions:** `layout` or `clang-format` in `formatters.enable`

## Main scenario (happy path)

1. User runs `cci-lint fmt`, with or without paths.
2. cci-lint selects files like `run` does.
3. Doctor ensures the pinned `clang-format` is in the cache.
4. `layout` uses the config; `clang-format` uses the nearest `.clang-format`.
5. Changed files are replaced; the others are not touched.
6. Exit code is 0.

## Alternative scenarios and errors

* **1a. `--diff`:** Changes are printed, not written; exit 1 if there are any.
* **1b. No formatter enabled:** Exit 3 with a hint.
* **1c. `cci-lint run`:** Each place to change is an issue of the formatter.
* **4a. `clang-format` without a `.clang-format`:** Files stay as they are, unless `fallback-style` is set.
* **4b. Bad style or broken `.clang-format`:** Exit 3; no file is changed.

## Postconditions

* Files differ only where the style asks for it.
