# Hooks and CI

The examples use the latest release. A new release can report new issues and fail the job. If the user prefers to update by hand, name the version that `cci-lint version` shows: after the directory in the install command, or as the tag of the image.

In a project with old issues keep `--new-from-merge-base`: only changed lines count. In a clean project use plain `cci-lint run`.

## GitHub Actions

`.github/workflows/cci-lint.yml`:

```yaml
name: cci-lint

on:
  pull_request:

permissions:
  contents: read

jobs:
  cci-lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          fetch-depth: 0 # cci-lint looks for the commit where the branch started

      - uses: actions/cache@v5
        with:
          path: ~/.cache/cci-lint
          key: cci-lint-tools-${{ runner.os }}-${{ runner.arch }}

      - run: |
          curl -sSfL https://raw.githubusercontent.com/HardDie/cci-lint/main/install.sh | sh -s -- -b "$RUNNER_TEMP/bin"
          echo "$RUNNER_TEMP/bin" >>"$GITHUB_PATH"

      # The step that writes compile_commands.json; it depends on the build system.
      # Drop it if .cci-lint.yml sets run.fallback.
      - run: cmake -B build -DCMAKE_EXPORT_COMPILE_COMMANDS=ON

      - run: cci-lint run --new-from-merge-base="origin/$BASE"
        env:
          BASE: ${{ github.base_ref }}
```

The job must also install the libraries that the code includes, as the build job does.

## GitLab CI

The image has the pinned tools, g++, git and make, but not CMake and not the libraries of the project.

```yaml
cci-lint:
  image: ghcr.io/harddie/cci-lint:latest
  rules:
    - if: $CI_PIPELINE_SOURCE == "merge_request_event"
  variables:
    GIT_DEPTH: 0
  script:
    - cci-lint compdb wrap -- make
    - git fetch origin "$CI_MERGE_REQUEST_TARGET_BRANCH_NAME"
    - cci-lint run --new-from-merge-base=FETCH_HEAD --output.code-climate.path=gl-code-quality-report.json --output.text.path=stdout
  artifacts:
    when: always
    reports:
      codequality: gl-code-quality-report.json
```

## Git hooks

If the project uses [pre-commit](https://pre-commit.com), add a hook that runs the installed program:

```yaml
repos:
  - repo: local
    hooks:
      - id: cci-lint
        name: cci-lint
        entry: cci-lint run --staged
        language: system
        types_or: [c, c++]
        pass_filenames: false
        require_serial: true
```

Without pre-commit, call `cci-lint run --staged` from the hook manager of the project, or from `.git/hooks/pre-commit`. Git does not share that directory: every developer sets it up.
