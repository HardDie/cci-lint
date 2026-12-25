# 14. Distribution channels and docs site

* **Status:** Accepted
* **Date:** 2026-12-25
* **Authors:** @HardDie

---

## Context

1. A release has six archives and `SHA256SUMS` ([008](008-build-and-release.md)).
2. Users expect the install method of their platform.
3. `README.md` is short; users need a guide with search.
4. One person maintains the project.
   1. Each extra repo and secret costs upkeep.

## Considered options

1. **This repo is also the Homebrew tap and the Scoop bucket**
   1. Won. Both accept any git URL; no secret is needed.
2. **Separate `homebrew-tap` and `scoop-bucket` repos**
   1. Lost. Shorter `brew install`, but needs two repos and a token.
   2. Can come later; the generator stays the same.
3. **homebrew-core and the Scoop main bucket**
   1. Lost for now. They ask for a known project.

Docs site:

1. **mdBook**
   1. Won. One binary, search built in, plain markdown, no theme to update.
2. **MkDocs Material**
   1. Lost. Needs Python and its packages.
3. **Hugo**
   1. Lost. Needs a third-party theme for docs.

## Decision

Use option 1 in both lists.

1. Install script: `install.sh`, POSIX sh.
   1. Checks SHA-256 before it unpacks.
   2. Finds the latest version by redirect, not by the rate-limited API.
   3. `CCI_LINT_RELEASES_URL` sets a mirror.
2. Homebrew: `Formula/cci-lint.rb`. Scoop: `bucket/cci-lint.json`.
   1. `scripts/release packages` writes both.
   2. `release.yml` commits them to `main` after the release.
   3. A prerelease does not change them.
3. Docker: `ghcr.io/harddie/cci-lint`, for amd64 and arm64.
   1. Tags: `v1.2.3`, `v1.2`, `latest`.
   2. A prerelease gets only its full tag.
   3. Base: Debian slim, so users can add libraries with `apt-get`.
   4. Inside: pinned tools, g++, git, make.
   5. git trusts all directories: the mounted project has another owner.
   6. Each arch is built and tested on its own runner, without a network.
4. Docs site: `docs/site`, at `https://harddie.github.io/cci-lint/`.
   1. `docs.yml` publishes it from `main`.
   2. The list of linters comes from the registry: `scripts/linterdocs`.
   3. The reference page includes `.cci-lint.reference.yml`.
   4. CI on pull requests builds it.
5. `docs/wiki` stays for developers; `docs/site` is for users.

## Consequences

### Positive

1. No tokens besides the one GitHub gives to each job.
2. The docs can't miss a linter or a config key.

### Negative and risks

1. The release bot pushes to `main`.
   1. A branch protection rule must let it.
2. `brew tap` clones the whole repo.
3. The site shows `main`, which can be ahead of the last release.
4. The Docker image is large: it has a compiler and all tools.

### Neutral

1. Steps to do once on GitHub are in the wiki page `Releasing`.
