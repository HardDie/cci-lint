# UC-17: Run in Docker

**Module:** `Dockerfile`
**Status:** Implemented
**Actors:** CI job, developer
**Goal:** Lint without installing anything
**Preconditions:** Docker; a release exists

## Main scenario (happy path)

1. User mounts the project to `/src`.
2. User runs `cci-lint run` in `ghcr.io/harddie/cci-lint`.
3. All default linters run with the tools of the image.
4. Issues go to stdout; the exit code is the one of `cci-lint`.

## Alternative scenarios and errors

* **2a. No network:** Nothing is downloaded, so it works.
* **2b. Another user, `docker run -u`:** The tools are readable for all.
* **2c. Diff mode:** git is in the image and trusts the mounted project.
* **1a. The database is from the host:** It needs relative paths: [UC-29](../compdb/uc-29-move-compdb.md).
* **3a. The code needs a library:** User builds an image on top with its headers.

## Postconditions

* A plain run changes no files of the project.
