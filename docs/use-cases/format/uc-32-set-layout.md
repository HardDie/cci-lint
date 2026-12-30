# UC-32: Set the layout in the config

**Module:** `pkg/ccformatters/layout`
**Status:** Implemented
**Actors:** Developer
**Goal:** The code layout is set by checked keys, not by a style of clang-format
**Preconditions:** None

## Main scenario (happy path)

1. User adds `layout` to `formatters.enable`.
2. User sets keys such as `indent` and `braces` in `formatters.settings.layout`.
3. `cci-lint config verify` accepts the config.
4. `cci-lint fmt` formats the code by these keys.
5. `line-length` and `label-indent` take their limits from the same keys.

## Alternative scenarios and errors

* **2a. No key for an option:** It goes into the table `clang-format` inside `layout`.
* **2b. An option there has a key:** Exit 3; the error names the key.
* **2c. Unknown key or value:** Exit 3; the error names it.
* **2d. `label-indent` is set:** Labels of `goto` and comments above them get these spaces.
* **4a. The project has a `.clang-format`:** The config wins.
* **4b. The same with `prefer-clang-format-file: true`:** That file wins.
* **4c. `clang-format` is enabled too:** Exit 3; only one of them can format.
* **5a. The linter has its own value:** That one counts for the linter.

## Postconditions

* A second `cci-lint run` has no issues of `layout`.
