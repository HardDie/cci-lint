# Use cases

| ID | Name | Module | Status | File |
|---|---|---|---|---|
| UC-01 | Lint a project | `pkg/commands` | Implemented | [uc-01-lint-project.md](lint/uc-01-lint-project.md) |
| UC-02 | Install tools with doctor | `pkg/tools` | Implemented | [uc-02-doctor-install.md](doctor/uc-02-doctor-install.md) |
| UC-03 | Generate a compilation database | `pkg/compdb` | Implemented | [uc-03-generate-compdb.md](compdb/uc-03-generate-compdb.md) |
| UC-04 | Suppress an issue inline | `pkg/result/processors` | Implemented | [uc-04-suppress-issue.md](lint/uc-04-suppress-issue.md) |
| UC-05 | Lint only new code | `pkg/result/processors` | Implemented | [uc-05-lint-new-code.md](lint/uc-05-lint-new-code.md) |
| UC-06 | Add a new linter | `pkg/cclinters` | Implemented | [uc-06-add-linter.md](contrib/uc-06-add-linter.md) |
| UC-07 | Check a project against a coding standard | `pkg/standards` | Implemented | [uc-07-standard-coverage.md](standards/uc-07-standard-coverage.md) |
| UC-08 | Verify the configuration | `pkg/config` | Implemented | [uc-08-verify-config.md](config/uc-08-verify-config.md) |
| UC-09 | List linters | `pkg/lint/lintersdb` | Implemented | [uc-09-list-linters.md](lint/uc-09-list-linters.md) |
| UC-10 | Select files to lint | `pkg/fsutils` | Implemented | [uc-10-select-files.md](lint/uc-10-select-files.md) |
| UC-11 | Format the code | `pkg/ccformatters` | Implemented | [uc-11-format-code.md](format/uc-11-format-code.md) |
| UC-12 | Fix issues automatically | `pkg/result/processors` | Implemented | [uc-12-fix-issues.md](lint/uc-12-fix-issues.md) |
| UC-13 | Filter issues by config | `pkg/result/processors` | Implemented | [uc-13-filter-issues.md](lint/uc-13-filter-issues.md) |
| UC-14 | Use a style preset | `pkg/config` | Implemented | [uc-14-use-preset.md](config/uc-14-use-preset.md) |
| UC-15 | Write reports for other tools | `pkg/printers` | Implemented | [uc-15-report-formats.md](lint/uc-15-report-formats.md) |
| UC-16 | Install cci-lint | `install.sh` | Implemented | [uc-16-install.md](install/uc-16-install.md) |
| UC-17 | Run in Docker | `Dockerfile` | Implemented | [uc-17-docker.md](install/uc-17-docker.md) |
| UC-18 | Publish a release | `scripts/release` | Implemented | [uc-18-publish-release.md](contrib/uc-18-publish-release.md) |
| UC-19 | Build a binary with plugins | `pkg/customcci` | Implemented | [uc-19-build-custom-binary.md](contrib/uc-19-build-custom-binary.md) |
| UC-20 | Write a process plugin | `pkg/cclinters/processplugin` | Implemented | [uc-20-write-process-plugin.md](contrib/uc-20-write-process-plugin.md) |
| UC-21 | Reuse results of earlier runs | `pkg/cache` | Implemented | [uc-21-reuse-results.md](lint/uc-21-reuse-results.md) |
| UC-22 | Check a C code style | `pkg/cclinters` | Implemented | [uc-22-c-code-style.md](lint/uc-22-c-code-style.md) |
| UC-23 | Find text that misleads the reader | `pkg/cclinters` | Implemented | [uc-23-confusing-text.md](lint/uc-23-confusing-text.md) |
| UC-24 | Add the agent skill to a project | `skills/cci-lint` | Implemented | [uc-24-agent-skill.md](install/uc-24-agent-skill.md) |
| UC-25 | Upgrade cci-lint with the agent skill | `skills/cci-lint` | Implemented | [uc-25-upgrade-with-skill.md](install/uc-25-upgrade-with-skill.md) |
| UC-26 | Use a check of clang-tidy as a linter | `pkg/cclinters/clangtidy` | Implemented | [uc-26-named-clang-tidy-linters.md](lint/uc-26-named-clang-tidy-linters.md) |
| UC-27 | Use messages of cppcheck as a linter | `pkg/cclinters/cppcheck` | Implemented | [uc-27-named-cppcheck-linters.md](lint/uc-27-named-cppcheck-linters.md) |
| UC-28 | Enable a rule that several tools check | `pkg/lint/linter` | Implemented | [uc-28-rules-of-several-tools.md](lint/uc-28-rules-of-several-tools.md) |
| UC-29 | Use a database at another path | `pkg/compdb` | Implemented | [uc-29-move-compdb.md](compdb/uc-29-move-compdb.md) |
| UC-30 | Lint cross-compiled code | `pkg/toolrun` | Implemented | [uc-30-cross-compiler.md](lint/uc-30-cross-compiler.md) |
| UC-31 | Complete commands in the shell | `pkg/commands` | Implemented | [uc-31-shell-completion.md](install/uc-31-shell-completion.md) |
| UC-32 | Set the layout in the config | `pkg/ccformatters/layout` | Implemented | [uc-32-set-layout.md](format/uc-32-set-layout.md) |
| UC-33 | Give editors the layout | `pkg/ccformatters/layout` | Implemented | [uc-33-export-clang-format.md](format/uc-33-export-clang-format.md) |
| UC-34 | Keep old code in a cleanup | `pkg/gitdiff` | Implemented | [uc-34-keep-old-code.md](lint/uc-34-keep-old-code.md) |
