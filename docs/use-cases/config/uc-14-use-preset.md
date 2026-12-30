# UC-14: Use a style preset

**Module:** `pkg/config`
**Status:** Implemented
**Actors:** Developer
**Goal:** The project follows a known code style without a long config
**Preconditions:** None

## Main scenario (happy path)

1. User adds `presets: [idtech]` to `.cci-lint.yml`.
2. User runs `cci-lint run`.
3. Linters, their settings and the format style of the preset apply.
4. Places that differ from the style are issues.
5. `cci-lint fmt` formats the code in that style.

## Alternative scenarios and errors

* **1a. The config sets the same key:** The config wins over the preset.
* **1b. `linters.disable` names a linter of the preset:** It is off.
* **1c. `formatters.disable` names its formatter:** It is off.
* **1d. Several presets:** A later one wins over an earlier one.
* **1e. Unknown preset:** Exit 3; the error names the key.
* **3a. The project has a `.clang-format`:** That file sets the format.
* **3b. `-D` or `-E` on the command line:** The flag wins over config and preset.
* **4a. Files are named in lower case:** `file-name.ignore-case: true` accepts them.
* **1f. `presets: [google]`:** The Google C++ Style Guide applies.
* **1g. The project is in C++:** `google` reads `.h` files as C++; `idtech` needs `run.headers`.
* **1h. The config changes one key of `layout`:** The rest of the preset's layout stays.
* **1i. The config names `clang-format` in `formatters`:** Exit 3; presets use `layout`.

## Postconditions

* `run` changes no files.
