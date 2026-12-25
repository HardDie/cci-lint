#!/usr/bin/env bash
# Joins the images <image>:<tag>-amd64 and <image>:<tag>-arm64 under the public tags.
# Prints "digest=sha256:..." for GITHUB_OUTPUT. Usage: release-docker.sh <image> <tag>
set -euo pipefail
image=${1:?usage: release-docker.sh <image> <tag>}
tag=${2:?usage: release-docker.sh <image> <tag>}

tags=(-t "$image:$tag")
# A prerelease does not move the short tags.
case "$tag" in
  *-*) ;;
  *) tags+=(-t "$image:${tag%.*}" -t "$image:latest") ;;
esac

docker buildx imagetools create "${tags[@]}" "$image:$tag-amd64" "$image:$tag-arm64" >&2
digest=$(docker buildx imagetools inspect "$image:$tag" --format '{{.Manifest.Digest}}')
echo "digest=$digest"
