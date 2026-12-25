# UC-16: Install cci-lint

**Module:** `install.sh`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** `cci-lint` runs on the machine
**Preconditions:** A release exists; network access

## Main scenario (happy path)

1. User runs `install.sh -b <dir> <version>` through `curl | sh`.
2. The script finds the OS and arch.
3. It downloads the archive and `SHA256SUMS`.
4. It checks the SHA-256 of the archive.
5. It puts `cci-lint` into `<dir>`.

## Alternative scenarios and errors

* **1a. No version:** The latest release is installed.
* **1b. No `-b`:** The program goes to `./bin`.
* **1c. Homebrew:** `brew tap` with the URL of the repo, then `brew install`.
* **1d. Scoop:** `scoop bucket add` with the URL of the repo, then `scoop install`.
* **2a. No build for the platform:** Exit 1 with its name.
* **3a. No such version:** Exit 1 with the URL.
* **3b. A mirror is needed:** `CCI_LINT_RELEASES_URL` replaces the releases page.
* **4a. Checksum mismatch:** Exit 1; nothing is installed.

## Postconditions

* An older `cci-lint` in `<dir>` is replaced.
* No temporary files stay.
