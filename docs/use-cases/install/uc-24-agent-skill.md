# UC-24: Add the agent skill to a project

**Module:** `skills/cci-lint`
**Status:** Implemented
**Actors:** Developer, coding agent
**Goal:** The agent uses cci-lint as the linter of the project
**Preconditions:** An agent that reads skills; network access

## Main scenario (happy path)

1. User runs `npx skills add HardDie/cci-lint` in the project.
2. User asks the agent to set up cci-lint.
3. The agent runs `scripts/install.sh` of the skill.
4. It gets the compiler flags as `compdb detect` says.
5. It writes `.cci-lint.yml` and verifies it.
6. It adds a `lint` target to the build.
7. It adds the lint rules to `AGENTS.md` or `CLAUDE.md`.
8. It explains the files, the commands and the open issues.
9. Later it lints each change of C or C++ code.

## Alternative scenarios and errors

* **1a. Claude Code:** The skill comes as the plugin `cci-lint@cci-lint`.
* **1b. No Node.js:** User copies the directory `skills/cci-lint`.
* **3a. cci-lint is installed:** The script prints its path and changes nothing.
* **3b. Another version is wanted:** The script installs the named version.
* **3c. The directory is not in `PATH`:** The script says so and prints the full path.
* **3d. The download fails:** The agent shows the error.
* **6a. User wants lint in every build:** The agent adds it with a switch.
* **8a. Hooks or CI are wanted:** The agent adds them from the recipes.
* **9a. A changed file has legacy code style:** The agent fixes only its own lines, by hand.
  It does not run `fmt` or `--fix` there.

## Postconditions

* The project has a config and a `lint` target.
* Old code is not changed by the setup.
