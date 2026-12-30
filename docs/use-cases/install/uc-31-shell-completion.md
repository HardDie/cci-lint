# UC-31: Complete commands in the shell

**Module:** `pkg/commands`
**Status:** Implemented
**Actors:** Developer
**Goal:** Tab finishes commands and flags of `cci-lint`
**Preconditions:** `cci-lint` is on `PATH`

## Main scenario (happy path)

1. User runs `cci-lint completion <shell>`.
2. The script for that shell goes to stdout.
3. User saves it where the shell looks for completions.
4. User opens a new shell and presses Tab after `cci-lint`.
5. The shell shows commands and flags with descriptions.

## Alternative scenarios and errors

* **1a. Homebrew:** The formula installs the scripts.
* **1b. `--no-descriptions`:** The script shows names only.
* **4a. After `standards coverage`:** Tab shows names of standards.

## Postconditions

* New commands and flags appear without a new script.
