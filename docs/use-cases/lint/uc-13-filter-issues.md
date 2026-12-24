# UC-13: Filter issues by config

**Module:** `pkg/result/processors`
**Status:** Implemented
**Actors:** Developer
**Goal:** The report has what the team cares about
**Preconditions:** UC-01 reports too much

## Main scenario (happy path)

1. User adds `linters.exclusions.paths` or `rules` to the config.
2. User runs `cci-lint run`.
3. Matching issues are not reported.

## Alternative scenarios and errors

* **1a. `severity.rules`:** Matching issues get another severity.
* **1b. Bad regex or a rule with one field:** Exit 3; the error names the rule.
* **2a. Many equal issues:** Three are shown; a warning gives the number of the others.
* **2b. More than 50 issues of a linter:** The same.
* **2c. Several issues on a line:** One is shown.
* **3a. `warn-unused: true`:** Rules that match nothing are logged.

## Postconditions

* No files are changed.
