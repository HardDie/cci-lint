# UC-04: Suppress an issue inline

**Module:** `pkg/result/processors`
**Status:** Implemented
**Actors:** Developer
**Goal:** One known issue is hidden, with a reason
**Preconditions:** UC-01 reports the issue

## Main scenario (happy path)

1. User adds `// nolint:function-length // generated table` to the line.
2. User runs `cci-lint run`.
3. The issue is not reported.

## Alternative scenarios and errors

* **1a. Directive on its own line:** It covers the next declaration or statement.
* **1b. Unknown linter name:** `nolintlint` reports the directive.
* **3a. Directive suppresses nothing:** `nolintlint` reports it as unused.
* **1c. clang-tidy `NOLINT(...)` used:** clang-tidy filters the issue itself.

## Postconditions

* Other linters on that line still report.
