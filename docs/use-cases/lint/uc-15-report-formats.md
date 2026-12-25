# UC-15: Write reports for other tools

**Module:** `pkg/printers`
**Status:** Implemented
**Actors:** CI job, developer
**Goal:** A CI system or an editor shows the issues
**Preconditions:** UC-01 works

## Main scenario (happy path)

1. User sets `output.formats.<format>.path` or `--output.<format>.path`.
2. User runs `cci-lint run`.
3. Each format goes to its file, `stdout` or `stderr`.
4. The CI system reads the file.

| Format | Reader |
|---|---|
| `text`, `tab` | People |
| `html` | People; one page that loads nothing |
| `json` | Scripts; shape of golangci-lint |
| `sarif` | GitHub code scanning |
| `code-climate` | GitLab Code Quality |
| `checkstyle` | Jenkins and others |
| `junit-xml` | Most CI systems |
| `teamcity` | TeamCity, from stdout |

## Alternative scenarios and errors

* **1a. No format is set:** Text goes to stdout.
* **1b. Several formats:** All are written in one run.
* **1c. `junit-xml.extended`:** Issues have the file and the line as attributes.
* **1d. `--show-stats`:** The number of issues per linter goes to stderr.
* **1e. `--show-timing`:** The time of each linter goes to stderr.
* **2a. No issues:** The reports are written and valid, but empty.
* **2b. No source files:** No report is written; exit 5.
* **3a. The file can't be written:** Exit 3; the error names the format.

## Postconditions

* Missing directories of the reports exist.
