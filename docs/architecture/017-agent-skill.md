# 17. Skill for coding agents

* **Status:** Accepted
* **Date:** 2026-12-25
* **Authors:** @HardDie

---

## Context

1. Coding agents write C and C++ code and should lint it.
2. They don't know cci-lint: its commands, flags and config.
3. Setting up a project needs several steps.
   1. Install, compiler flags, config, build target, CI.
4. Agents read skills: a directory with `SKILL.md`.
   1. The format is open: <https://agentskills.io/specification>.
5. Adding the skill to a project must take one command.

## Considered options

1. **One skill in this repo, open format**
   1. Won. It changes together with the code; all agents read it.
2. **Separate repo for the skill**
   1. Lost. It would drift from the commands and the config.
3. **Command `cci-lint skill install`**
   1. Lost. The skill installs cci-lint, so it must come first.
4. **MCP server**
   1. Lost. Agents can already run the command line.

## Decision

Use option 1.

1. The skill is `skills/cci-lint/`.
   1. `SKILL.md`: install, lint, set up.
   2. `references/`: recipes for config, build and CI, read on demand.
   3. `scripts/install.sh`: finds cci-lint or installs it.
2. The frontmatter has only keys of the open format.
3. `scripts/install.sh` runs the `install.sh` of this repo.
   1. Checksums and mirrors work as in [014](014-distribution-channels.md).
   2. The default directory is `~/.local/bin`.
4. Ways to add it.
   1. `npx skills add HardDie/cci-lint`, for all agents.
   2. Claude Code plugin: `.claude-plugin/marketplace.json`.
   3. A copy of the directory.
5. The plugin has no version: users follow the commits of `main`.
6. The plugin source is `skills/`, not the whole repo.
7. The setup writes a few lines into `AGENTS.md` or `CLAUDE.md`.
   1. A skill loads only when it seems to fit; these lines always load.
8. Linting inside every build is off unless the user asks.
9. Tests: `scripts/skillcheck` and `test/skill_e2e_test.go`.
10. `scripts/upgrade.sh` upgrades the skill, cci-lint and its tools.
    1. The skill comes from `main`, cci-lint from the latest release.
    2. The release pins the tools; `doctor --install` gets them.
    3. A package manager upgrades what it installed.
    4. `npx skills` has a hash of the skill in a lock file.
    5. A replaced copy of the skill is kept: it may have edits.
    6. It runs only when the user asks.
11. Docs name paths for all agents first, then those of one agent.
    1. `.agents/skills` before `.claude/skills`.
    2. `AGENTS.md` before `CLAUDE.md`.

## Consequences

### Positive

1. A project gets cci-lint with one request to its agent.
2. Tests check the config examples against the schema.

### Negative and risks

1. The recipes for build systems have no automatic tests.
2. The skill shows `main`, which can be ahead of the last release.
   1. It tells agents to trust `--help` of the installed version.
3. A copy in a project does not update itself.
   1. `scripts/upgrade.sh` does it on request.

### Neutral

1. The skill has the license of the repo.
