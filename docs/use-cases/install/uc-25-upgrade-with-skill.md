# UC-25: Upgrade cci-lint with the agent skill

**Module:** `skills/cci-lint`
**Status:** Implemented
**Actors:** Developer, coding agent
**Goal:** The skill, cci-lint and its tools are the newest ones
**Preconditions:** The skill is installed; network access

## Main scenario (happy path)

1. User asks the agent to upgrade cci-lint.
2. The agent runs `scripts/upgrade.sh` of the skill in the project.
3. The script replaces the skill with the one from `main`.
4. It installs the latest release of cci-lint over the old one.
5. It downloads the tools that this release pins.
6. The agent verifies the config and runs the linters.
7. It tells the old version, the new version and the new issues.

## Alternative scenarios and errors

* **2a. Only one part is wanted:** `upgrade.sh skill` or `upgrade.sh tools`.
* **3a. The skill is the newest:** The script says so and changes nothing.
* **3b. `npx skills` or Claude Code installed it:** That manager upgrades it.
* **3c. The skill is in a checkout of cci-lint:** Exit 1; use `git pull`.
* **3d. The skill can't be upgraded:** The tools still are; exit 1.
* **4a. Homebrew or Scoop installed cci-lint:** That manager upgrades it.
* **4b. The program is a link of another manager:** Exit 1; nothing changes.
* **4c. cci-lint is not installed:** The script installs it.
* **4d. The program is a build with plugins:** Exit 1; use `cci-lint custom`.
* **6a. The project pins versions:** They stay; the agent offers to raise them.

## Postconditions

* The old copy of a replaced skill is kept, and its path is printed.
* CI files and `.cci-lint.yml` are not changed.
