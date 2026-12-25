# UC-18: Publish a release

**Module:** `scripts/release`
**Status:** Implemented
**Actors:** Maintainer
**Goal:** Users can install a new version from every channel
**Preconditions:** `LICENSE` exists; green CI on `main`

## Main scenario (happy path)

1. Maintainer runs the `release` workflow by hand on `main`.
2. All six archives and the Docker images are built and tested.
3. Maintainer pushes the tag `v<version>`.
4. The workflow builds and tests all again.
5. It publishes the GitHub release with checksums and attestations.
6. It publishes the Docker tags.
7. It commits the Homebrew formula and the Scoop manifest to `main`.

## Alternative scenarios and errors

* **3a. No `LICENSE`, or a malformed tag:** The first job fails.
* **3b. Prerelease, `v1.0.0-rc.1`:** Homebrew, Scoop and `latest` stay as they are.
* **4a. One build or test fails:** Nothing is published.
* **5a. The upload fails:** Maintainer runs the job again; the draft is replaced.
* **5b. The release is public already:** The job fails and changes nothing.
* **1a. Local check:** `mise run release:snapshot` builds one archive.

## Postconditions

* A published release is never changed.
