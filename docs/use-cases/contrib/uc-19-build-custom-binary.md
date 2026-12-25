# UC-19: Build a binary with Go plugins

**Module:** `pkg/customcci`
**Status:** Implemented
**Actors:** Developer, CI
**Goal:** A cci-lint binary that contains the team's own linters
**Preconditions:** Go and a C compiler; the plugins are Go modules

## Main scenario (happy path)

1. User writes `.custom-cci.yml`: a version and a list of plugins.
2. User runs `cci-lint custom`.
3. The system generates a temporary module that imports the plugins.
4. The system builds it with the user's Go.
5. It writes `custom-cci` into the destination and prints the path.
6. User declares the plugin in `linters.custom` with `type: module`.
7. User enables it and runs `./custom-cci run`.

## Alternative scenarios and errors

* **1a. A plugin on this machine:** `path` replaces `version`.
* **1b. A checkout of cci-lint:** The top-level `path` replaces `version`.
* **2a. No config file:** Exit code 6.
* **2b. Unknown key or bad value:** Exit code 3 and the name of the key.
* **2c. Flags:** `--version`, `--name`, `--destination` win over the file.
* **3a. No Go or no C compiler:** Exit code 3 with a hint.
* **4a. The build fails:** Exit code 3 with the output of Go.
* **4b. A plugin needs a newer cci-lint:** Exit code 3 with that version.
* **4c. Ctrl+C:** Temporary files are removed.
* **7a. The stock binary reads this config:** It names `cci-lint custom`.
* **7b. A typo in the plugin's settings:** The plugin reports it.

## Postconditions

* An older binary is replaced only after a successful build.
* `version` shows the mark `-custom-<name>`.
