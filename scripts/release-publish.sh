#!/usr/bin/env bash
# Uploads the archives and SHA256SUMS in dist/ to a draft release, then publishes it.
# Needs gh and GH_TOKEN. Usage: release-publish.sh <tag>
set -euo pipefail
tag=${1:?usage: release-publish.sh <tag>}

# A failed run can leave a draft behind; a published release is never touched.
if draft=$(gh release view "$tag" --json isDraft --jq .isDraft); then
  [ "$draft" = true ] || { echo "error: release $tag is already published" >&2; exit 1; }
  gh release delete "$tag" --yes
fi

flags=(--verify-tag --draft --title "$tag" --generate-notes)
publish=(--draft=false)
case "$tag" in
  *-*) flags+=(--prerelease) ;;
  *) publish+=(--latest) ;;
esac

gh release create "$tag" "${flags[@]}" dist/cci-lint-*.tar.gz dist/cci-lint-*.zip dist/SHA256SUMS
gh release edit "$tag" "${publish[@]}"
