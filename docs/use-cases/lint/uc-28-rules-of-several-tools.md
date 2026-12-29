# UC-28: Enable a rule that several tools check

**Module:** `pkg/lint/linter`
**Status:** Implemented
**Actors:** Developer
**Goal:** Bugs are found without naming a tool in the config
**Preconditions:** Compiler flags, as for `clang-tidy`

## Main scenario (happy path)

1. User names rules such as `memory-leak` in `linters.enable`.
2. User runs `cci-lint run`.
3. clang-tidy and cppcheck both look for the problem.
4. Each issue has the name of the rule.

## Alternative scenarios and errors

* **3a. Only one tool finds it:** It is an issue.
* **3b. Both find it on one line:** It is one issue.
* **3c. A tool has a message that cci-lint does not know:** An issue marked `[no rule for this message yet]`.
  * It is yellow on a terminal; `NO_COLOR` turns that off.
  * A warning asks to report it.

## Postconditions

* `run` changes no files.
