# Reports

Each format has a path: `stdout`, `stderr` or a file. A run can write several.

```sh
cci-lint run --output.sarif.path=cci-lint.sarif --output.text.path=stdout
```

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

`--show-stats` prints the number of issues per linter, and `--show-timing` their time.
