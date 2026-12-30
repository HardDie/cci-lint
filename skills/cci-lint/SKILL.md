---
name: cci-lint
description: Lint and format C and C++ code with cci-lint, one runner for clang-tidy, cppcheck, clang-format, compiler warnings and native linters. Use it after changing any .c, .cc, .cpp, .h or .hpp file, when the user asks to lint, format, statically analyze or check C or C++ code (also against MISRA C, CERT C, Google or Linux kernel style), when a project has a .cci-lint.yml, and to install cci-lint or add linting to a C or C++ project, its build (CMake, Make, Meson, MSBuild), git hooks or CI. Also use it to upgrade cci-lint, its tools or this skill.
license: GPL-3.0-only
compatibility: Needs a POSIX shell (Git Bash on Windows), curl or wget, and network access for installs and upgrades. Linux, macOS and Windows on amd64 and arm64.
---

# cci-lint

cci-lint is the main linter of the project. Run it instead of calling clang-tidy, cppcheck or clang-format directly: it picks the files, the compiler flags and the pinned tool versions.

Choose the part you need:

1. `cci-lint` is not installed: [Install](#install).
2. The project has no `.cci-lint.yml`: [Set up a project](#set-up-a-project), if the user wants linting there. Otherwise lint without changing the project.
3. Both exist: [Lint your changes](#lint-your-changes).
4. The user asks for an upgrade or the newest version: [Upgrade](#upgrade).

## Install

Run the script next to this file. `<skill-dir>` is the directory of this `SKILL.md`:

```sh
sh <skill-dir>/scripts/install.sh
```

It does nothing if cci-lint is there already. Otherwise it puts the latest release into `~/.local/bin` and checks its SHA-256. The last line of its output is the path of the program: use that path if `cci-lint` is not on `PATH`, and tell the user how to add the directory.

- If the CI of the project pins a version, install the same one: `install.sh <version>`.
- `CCI_LINT_BIN_DIR` sets another directory.
- Tell the user what was installed and where. If it fails, show the error; do not switch to another linter silently.
- The user may prefer a package manager: Homebrew, Scoop and Docker are in the [install guide](https://harddie.github.io/cci-lint/install.html).

The first `cci-lint run` also downloads the pinned clang-tidy, cppcheck and others into the user's cache. `cci-lint doctor` shows them.

## Lint your changes

After you change C or C++ code, and before you say that the work is done:

```sh
cci-lint run --new                              # uncommitted changes
cci-lint run --new-from-merge-base=origin/main  # the whole branch; use the main branch of the project
cci-lint run                                    # everything
```

The first two need git. If the project has a `lint` target, prefer it for full runs.

1. Fix the issues that your change caused, then run again until the exit code is 0.
   - In a project with old code, also check that your fixes did not touch it. Take a snapshot of the finished work before the first fix; it changes neither files nor branches:

     ```sh
     git stash create  # prints a commit, or nothing if all is committed: then use HEAD
     cci-lint run --new-from-merge-base=origin/main --keep-old-code=<that commit>  # after the fixes
     ```

   - An `old-code` issue means that you changed or removed lines that are older than the branch. Restore exactly the lines that it names, from `git show <commit>:<file>`. New lines are fine, and so is moving old lines to a new function without editing them.
   - If restoring a line brings back an issue that only an edit of old code can fix, keep the old code and tell the user.
2. Do not run `cci-lint fmt` or `run --fix`, not even with `--new`, on a file with legacy code style: they also rewrite lines that your task did not touch, and the real change gets lost in the diff.
   - Check first with `cci-lint fmt --diff <files you changed>`. If it changes lines that are not yours, the file has legacy style: fix your own lines by hand, in the style of the config, and leave the others.
   - If it changes only your lines, or you created the file, use `cci-lint run --new --fix <files>` and `cci-lint fmt <files>`. Always name the files: without paths `fmt` rewrites the whole project.
   - If no formatter is enabled, `fmt` fails and there is no preview: fix by hand in files that you did not create.
   - Reformat a legacy file only if the user asks for it, in a commit of its own.
3. Issues in old code are not part of your task. Mention them; do not fix them unasked.
4. Fix the cause. Silence an issue only if it is a false positive, for one linter and with a reason:

   ```c
   strcpy(a, b); // nolint:banned-api // the length is checked above
   ```

5. Never disable linters, widen exclusions or raise limits in `.cci-lint.yml` to get a clean run. Propose it to the user instead.

By default only 3 equal issues and 50 per linter are shown. Add `--max-same-issues=0 --max-issues-per-linter=0` before you count issues or say that all are fixed.

| Exit code | Meaning | What to do |
|---|---|---|
| 0 | No issues | Done |
| 1 | Issues found | Fix them |
| 3 | Failure: config, tool or flags | Read stderr, run again with `-v`, check `cci-lint doctor` |
| 4 | Timeout | Lint fewer paths, or raise `--timeout` |
| 5 | No source files | Check the paths and `run.skip-dirs` |
| 6 | No config file | Set up the project |

Many "file not found" or "unknown type" errors mean wrong compiler flags, not bad code: see step 2 below.

## Set up a project

Work through these steps. Keep what the project already has: its build system, `.clang-tidy`, `.clang-format`, hooks and CI.

1. **Look.** Find the build system, existing linter configs and CI files. Try the native linters, which need no flags and no downloads:

   ```sh
   cci-lint run --default=fast
   ```

2. **Compiler flags.** clang-tidy, cppcheck and compiler warnings need `compile_commands.json`.

   ```sh
   cci-lint compdb detect
   ```

   It names the build system and prints the commands to run. Add the file to `.gitignore`: it depends on the machine and the build. `compdb wrap`, `merge` and `synth` write paths below the project relative, so the file also works in a container that mounts the project elsewhere. CMake and Meson write absolute paths: convert their file, where it was written, with `cci-lint compdb merge build/compile_commands.json`. clangd needs `--absolute`. It is found in the project root, `build`, `out`, `cmake-build-*` and `builddir`; for another place set `run.compile-commands`. If the project can't be built here, use `run.fallback`.

3. **Config.** Write a small `.cci-lint.yml` in the project root:

   ```yaml
   # yaml-language-server: $schema=https://raw.githubusercontent.com/HardDie/cci-lint/main/jsonschema/cci-lint.jsonschema.json
   version: "1"
   ```

   This already enables clang-tidy, cppcheck, compiler warnings and line length. Add only what the project needs; [references/config.md](references/config.md) has presets, formatting, C++ headers, exclusions and old code bases. Do not guess keys, the schema is strict. Then:

   ```sh
   cci-lint config verify
   cci-lint run
   ```

4. **Build.** Add a `lint` target to the build system, so that everyone runs the same command. Read [references/build.md](references/build.md) for CMake, Make, Meson, MSBuild and others. Linting inside every build is optional and off by default: ask the user before you turn it on.

5. **Hooks and CI.** Offer them, and add them if the user agrees: [references/ci.md](references/ci.md). For old code, lint only changed lines there.

6. **Agent instructions.** Add this to the `AGENTS.md` of the project, so that every later session uses cci-lint. If the project has only a file of one agent, such as `CLAUDE.md`, use that one. Name the real commands:

   ```markdown
   ## Linting

   - cci-lint is the linter for C and C++ here. Config: `.cci-lint.yml`.
   - After changing C or C++ code run `cci-lint run --new` and fix what it reports.
   - Lint everything: `make lint`.
   - Do not run `cci-lint fmt` or `run --fix` on files with legacy code style: they rewrite lines outside of the task. Fix your own lines by hand.
   - Do not weaken `.cci-lint.yml` or add `nolint` without a reason.
   ```

7. **Explain.** Tell the user, briefly:
   - which files you added or changed, and why;
   - the commands: lint, lint only new code, fix, format;
   - how the compiler flags get to cci-lint, and when to refresh `compile_commands.json`;
   - how many issues there are now and the plan for them. Do not mass-fix old code unasked.

   Leave committing to the user unless they asked for it.

## Upgrade

Only when the user asks for it. Run it in the project:

```sh
sh <skill-dir>/scripts/upgrade.sh        # everything
sh <skill-dir>/scripts/upgrade.sh skill  # only the directory of this skill
sh <skill-dir>/scripts/upgrade.sh tools  # only cci-lint and its tools
```

It replaces this skill with the newest one, installs the latest release of cci-lint and downloads the clang-tidy, cppcheck and others that this release pins. What `npx skills`, a Claude Code plugin, Homebrew or Scoop installed is upgraded with that manager.

1. If it fails, show the error. If it names a command to run instead, run that one.
2. Read this `SKILL.md` again: it may have changed.
3. Look for versions that the project pins: cci-lint in CI, and `tools.<name>.version` in `.cci-lint.yml`. The script leaves them alone. Offer to raise them.
4. Run `cci-lint config verify` and `cci-lint run`. A new release can report new issues: tell the user how many, do not mass-fix them unasked.
5. Tell the user the old and the new version, and where the old copy of the skill is if the script kept one: edits of the user are only there. To go back, use `install.sh <old version>`.

## More

- `cci-lint <command> --help` is the truth for the installed version.
- `cci-lint linters` lists all linters with what they check.
- User guide: <https://harddie.github.io/cci-lint/>. All config keys: <https://raw.githubusercontent.com/HardDie/cci-lint/main/.cci-lint.reference.yml>.
