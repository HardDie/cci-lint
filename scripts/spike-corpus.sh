#!/usr/bin/env bash
# Fetches the Stage 2 parse corpus (ADR 002) into a gitignored cache.
#
# Each repo is shallow-fetched at a pinned commit.
# The code is untrusted data: it is only parsed, never built or run.
# No hooks, no LFS smudge, no submodules.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
dest="${CCI_LINT_CORPUS_DIR:-$root/.cache/spike/corpus}"

# name  url  commit
corpus=(
	"doom            https://github.com/id-Software/DOOM.git            a77dfb96cb91780ca334d0d4cfd86957558007e0"
	"quake           https://github.com/id-Software/Quake.git           bf4ac424ce754894ac8f1dae6a3981954bc9852d"
	"quake3          https://github.com/id-Software/Quake-III-Arena.git dbe4ddb10315479fc00086f08e25d968b4b43c49"
	"doom3bfg        https://github.com/id-Software/DOOM-3-BFG.git      8aef31523b2b259a28e1cfeb4b27481d4b40a289"
)

export GIT_LFS_SKIP_SMUDGE=1
export GIT_TERMINAL_PROMPT=0

git_safe() {
	git -c core.hooksPath=/dev/null -c protocol.file.allow=never "$@"
}

mkdir -p "$dest"

for entry in "${corpus[@]}"; do
	read -r name url commit <<<"$entry"
	dir="$dest/$name"

	if [ -d "$dir/.git" ] && [ "$(git -C "$dir" rev-parse HEAD 2>/dev/null)" = "$commit" ]; then
		echo "$name: up to date at $commit"
		continue
	fi

	echo "$name: fetching $url at $commit"
	rm -rf "$dir"
	mkdir -p "$dir"
	git_safe -C "$dir" init -q
	git_safe -C "$dir" remote add origin "$url"
	git_safe -C "$dir" fetch -q --depth 1 --no-tags origin "$commit"
	git_safe -C "$dir" -c advice.detachedHead=false checkout -q FETCH_HEAD
done

echo "corpus: $dest"
