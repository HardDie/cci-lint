# UC-07: Check a project against a coding standard

**Module:** `pkg/standards`
**Status:** Implemented
**Actors:** Safety or security engineer
**Goal:** Issues are mapped to standard rule IDs, and unchecked rules are listed
**Preconditions:** UC-02 done; for MISRA, Python 3

## Main scenario (happy path)

1. User sets `presets: [misra-c-2012]` in `.cci-lint.yml`.
2. User runs `cci-lint run`.
3. Each issue shows its rule ID, e.g. `[MISRA C:2012 10.4]`.
4. User runs `cci-lint standards coverage misra-c-2012`.
5. cci-lint prints each rule: covering linter and check, coverage status.
6. Rules with status `none` are listed for manual review.

## Alternative scenarios and errors

* **3a. No rule texts file:** Issues show rule IDs only, without rule text.
* **1a. `presets: [cert-c]`:** IDs like `[CERT EXP33-C]`; recommendations need `cert-c-recommendations`.
* **1b. `presets: [linux-kernel]`:** Style preset; `checkpatch` runs only if `enable` names it.
* **4a. Unknown standard name:** Exit 3 with the list of known names.
* **2a. MISRA without Python:** Exit 3 with a hint.
* **2b. `checkpatch` without Perl or its script:** Exit 3 with a hint.
* **3b. `rule-texts` is set:** Issues show the texts of the user's file.
* **3c. SARIF output:** Rules are also written as taxa.
* **4b. `--status`, `--category`:** Only some rules are printed.
* **4c. `--format json` or `markdown`:** For scripts and audit documents.
* **4d. `cci-lint standards list`:** Prints the standards and their presets.

## Postconditions

* Output never states compliance, only checked rules.
