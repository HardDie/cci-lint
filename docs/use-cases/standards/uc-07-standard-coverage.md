# UC-07: Check a project against a coding standard

**Module:** `pkg/standards`
**Status:** Planned
**Actors:** Safety or security engineer
**Goal:** Issues are mapped to standard rule IDs, and unchecked rules are listed
**Preconditions:** UC-02 done; for MISRA, a licensed rule texts file

## Main scenario (happy path)

1. User sets `presets: [misra-c-2012]` in `.cci-lint.yml`.
2. User runs `cci-lint run`.
3. Each issue shows its rule ID, e.g. `[MISRA C:2012 10.4]`.
4. User runs `cci-lint standards coverage misra-c-2012`.
5. cci-lint prints each rule: covering linter and check, coverage status.
6. Rules with status `none` are listed for manual review.

## Alternative scenarios and errors

* **3a. No rule texts file:** Issues show rule IDs only, without rule text.
* **1a. `presets: [cert-c]`:** IDs like `[CERT EXP33-C]`; recommendations off unless enabled.
* **1b. `presets: [linux-kernel]`:** Style preset; `checkpatch` runs only if Perl and the script exist.
* **4a. Unknown standard name:** Exit 3 with the list of known names.

## Postconditions

* Output never states compliance, only checked rules.
