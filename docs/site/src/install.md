# Install

There are builds for Linux, macOS and Windows, for amd64 and arm64.
The Linux program is static: it runs on any distribution.

## Script

For Linux, macOS and Git Bash on Windows. This installs the latest release:

```sh
curl -sSfL https://raw.githubusercontent.com/HardDie/cci-lint/main/install.sh | sh -s -- -b ~/.local/bin
```

Without `-b` it installs into `./bin`.
To stay on one version, put its tag from the [releases page](https://github.com/HardDie/cci-lint/releases) at the end of the command.
The script checks the SHA-256 of the archive.

## Homebrew

```sh
brew tap HardDie/cci-lint https://github.com/HardDie/cci-lint
brew install HardDie/cci-lint/cci-lint
```

## Scoop

```powershell
scoop bucket add cci-lint https://github.com/HardDie/cci-lint
scoop install cci-lint/cci-lint
```

## Docker

```sh
docker run --rm -v "$PWD:/src" ghcr.io/harddie/cci-lint:latest cci-lint run
```

The image has the pinned tools, gcc and git, so it downloads nothing.
Libraries that your code includes are not in it: build your own image on top.

```dockerfile
FROM ghcr.io/harddie/cci-lint:latest
RUN apt-get update && apt-get install -y --no-install-recommends libsdl2-dev
```

## Go

This needs Go and a C compiler:

```sh
go install github.com/HardDie/cci-lint/cmd/cci-lint@latest
```

## By hand

Archives and `SHA256SUMS` are on the [releases page](https://github.com/HardDie/cci-lint/releases).
The [GitHub CLI](https://cli.github.com) can prove that an archive was built from this repository:

```sh
gh attestation verify cci-lint-<version>-linux-amd64.tar.gz --repo HardDie/cci-lint
```

## Next

Set up [shell completion](completion.md), or go to the [quick start](quick-start.md).
