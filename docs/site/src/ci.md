# CI and hooks

The examples use the latest release. A new release can report new issues: to choose when that happens, name a version from the [releases page](https://github.com/HardDie/cci-lint/releases).

## GitHub Actions

Lints the changed lines of a pull request.

```yaml
{{#include ../../examples/github-actions-pr.yml}}
```

## GitLab CI

```yaml
cci-lint:
  image: ghcr.io/harddie/cci-lint:latest
  script:
    - cci-lint run --output.code-climate.path=gl-code-quality-report.json --output.text.path=stdout
  artifacts:
    when: always
    reports:
      codequality: gl-code-quality-report.json
```

## Keep results between jobs

Files that did not change are not checked again. Keep these two directories between jobs, and check out to the same path:

| Variable | Content |
|---|---|
| `CCI_LINT_CACHE_DIR` | Results of earlier runs |
| `CCI_LINT_TOOLS_DIR` | Downloaded tools |

## pre-commit

For [pre-commit](https://pre-commit.com). It builds cci-lint, which needs Go and a C compiler.

```yaml
{{#include ../../examples/pre-commit-config.yaml}}
```
