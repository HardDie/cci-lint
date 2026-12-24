# UC-12: Fix issues automatically

**Module:** `pkg/result/processors`
**Status:** Implemented
**Actors:** Developer
**Goal:** Simple issues are repaired without manual work
**Preconditions:** UC-01 reports issues that have a fix

## Main scenario (happy path)

1. User runs `cci-lint run --fix`.
2. Linters report issues, some with a fix.
3. cci-lint changes the files.
4. Fixed issues are not reported; the others are.

## Alternative scenarios and errors

* **2a. Issue is excluded or suppressed:** Its fix is not made.
* **2b. Diff mode is on:** Only issues in the changes are fixed.
* **2c. Text moves between places, such as a sorted include:** All places of the move change.
* **2d. An include looks unused, but others are missing or it is in a header:** No fix.
* **3a. Two fixes overlap:** The first is made; the other issue stays for the next run.
* **3b. File changed in the meantime or is read-only:** It is left alone, with a warning.

## Postconditions

* Only files that were linted have changed.
