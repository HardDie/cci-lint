# UC-23: Find text that misleads the reader

**Module:** `pkg/cclinters`
**Status:** Implemented
**Actors:** Developer, reviewer
**Goal:** Code reads the same for people and for the compiler
**Preconditions:** None; no compiler flags are needed

## Main scenario (happy path)

1. User enables `bidi-chars`, `ascii-names` and `repeated-words`, or the group `fast`.
2. User runs `cci-lint run`.
3. Hidden characters that change the direction of text are issues.
4. Names with characters that are not ASCII are issues, once per file.
5. Words that are written twice in a row are issues.

## Alternative scenarios and errors

* **1a. `ascii-names.strings` is set:** Strings and character literals are checked too.
* **2a. User runs with `--fix`:** The second word is removed, only in comments and only for words such as "the".
* **4a. The character is not UTF-8:** The issue shows its byte.
* **5a. The word is in `repeated-words.ignore-words`:** No issue.

## Postconditions

* Without `--fix`, no files are changed.
