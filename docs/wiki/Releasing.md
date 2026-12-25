# Releasing

Decisions: ADR 008 (builds) and ADR 014 (channels). The workflow is `.github/workflows/release.yml`.

## Set up once

1. Turn on the docs site: Settings → Pages → Source: GitHub Actions. Until then `docs.yml` fails.
2. After the first release, make the Docker package public: the package page → Package settings → Change visibility. GitHub creates it private.
3. If `main` gets a protection rule, let GitHub Actions push to it: the `packages` job commits there.

## Make a release

1. Run the `release` workflow by hand on `main`. It builds and tests everything and publishes nothing.
2. Push the tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

3. Pull `main` afterwards: the workflow has committed `Formula/` and `bucket/`.

A failed job can be run again. A published release is never changed: fix the problem and use the next version.

## The parts

| Part | What it does |
|---|---|
| `scripts/release build` | One archive in `dist/`. Linux builds run in Docker on Alpine, on any host; macOS and Windows builds need that OS. |
| `scripts/release smoke` | Unpacks the archive, checks that the program needs only system libraries, starts it. |
| `scripts/release checksums` | `SHA256SUMS`; fails if one of the six archives is missing. |
| `scripts/release packages` | The Homebrew formula and the Scoop manifest, from `SHA256SUMS`. |
| `scripts/release-publish.sh` | Uploads to a draft release, then publishes it. |
| `scripts/release-docker-test.sh` | Runs an image without a network and without root. |
| `scripts/release-docker.sh` | Joins the images of both architectures under the public tags. |
| `scripts/release-packages.sh` | Commits the package files to `main`. |

Locally:

```sh
mise run release:snapshot                         # this machine
mise run release:snapshot -os linux -arch arm64   # needs Docker
```

## A new Go version

Change `mise.toml`, `go.mod` and `linuxImage` in `scripts/release/build.go` together; `release build` fails if they differ. The digest comes from `docker buildx imagetools inspect golang:<version>-alpine`. Check that `macOSVersion` is still the oldest macOS that Go supports.
