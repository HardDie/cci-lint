# UC-08: Verify the configuration

**Module:** `pkg/config`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** The user knows which config file is used and that it is valid
**Preconditions:** cci-lint binary on `PATH`

## Main scenario (happy path)

1. User runs `cci-lint config path`.
2. cci-lint searches upward from the working dir.
   1. Names in order: `.cci-lint.yml`, `.yaml`, `.toml`, `.json`.
3. cci-lint prints the path of the first match.
4. User runs `cci-lint config verify`.
5. cci-lint validates the file against the embedded JSON Schema.
6. Exit code is 0.

## Alternative scenarios and errors

* **2a. No file found:** Exit 6 with `no config file found`.
* **2b. `-c <file>` given:** That file is used; a missing file exits 3.
* **2c. `--no-config` given:** Exit 6.
* **5a. Unknown key, bad value or wrong `version`:** Exit 3; the error names the JSON path, e.g. `/run/timeout`.
* **5b. Bad path regex:** Exit 3; the error names the key and the regex.

## Postconditions

* `cci-lint run` uses the same file and the same validation.
