# UC-21: Reuse results of earlier runs

**Module:** `pkg/cache`
**Status:** Implemented
**Actors:** Developer, CI job
**Goal:** Only changed code is checked again
**Preconditions:** An earlier run on the same machine and directory

## Main scenario (happy path)

1. User runs `cci-lint run`.
2. cci-lint hashes each file, its headers and its settings.
3. Known results come from the cache.
4. The other files are checked, and their results are kept.
5. The report is the same as without a cache.

## Alternative scenarios and errors

* **2a. A header changed:** All sources that include it are checked again.
* **2b. The headers can't be found out:** The file is checked each time; `-v` says why.
* **3a. `--no-cache` or `run.cache: false`:** The cache is neither read nor written.
* **4a. The cache can't be written:** A warning is printed; linting goes on.
* **4b. A tool takes longer than `tools.timeout`:** It is killed; exit 4; other issues are printed.
* **1a. `cci-lint cache status`:** Prints the directory, the number of results and their size.
* **1b. `cci-lint cache clean`:** Deletes the results; installed tools stay.

## Postconditions

* Results that no run uses for 7 days are deleted.
