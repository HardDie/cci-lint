#!/usr/bin/env bash
# Commits the Homebrew formula and the Scoop manifest of a release to main.
# Needs dist/SHA256SUMS and a checkout of main. Usage: release-packages.sh <tag>
set -euo pipefail
tag=${1:?usage: release-packages.sh <tag>}

go run ./scripts/release packages -version "$tag"
git add Formula bucket
if git diff --cached --quiet; then
  echo "nothing to commit"
  exit 0
fi

git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git commit -m "chore: packages of $tag"

# main can move while the release is built.
for _ in 1 2 3; do
  git push origin HEAD:main && exit 0
  git pull --rebase origin main
done
echo "error: can't push to main" >&2
exit 1
