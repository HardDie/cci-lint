# CI and hooks

## GitHub Actions

Lints the changed lines of a pull request.

```yaml
{{#include ../../examples/github-actions-pr.yml}}
```

## GitLab CI

```yaml
cci-lint:
  image: ghcr.io/harddie/cci-lint:v0.1.0
  script:
    - cci-lint run --output.code-climate.path=gl-code-quality-report.json --output.text.path=stdout
  artifacts:
    when: always
    reports:
      codequality: gl-code-quality-report.json
```

## pre-commit

For [pre-commit](https://pre-commit.com). It builds cci-lint, which needs Go and a C compiler.

```yaml
{{#include ../../examples/pre-commit-config.yaml}}
```
