#!/usr/bin/env bash
# Checks an image of the Dockerfile. Usage: release-docker-test.sh <image>
set -euo pipefail
image=${1:?usage: release-docker-test.sh <image>}

# Each must find something on its own. No network, not root.
docker run --rm -i --network none --user 1234:1234 --workdir /tmp "$image" bash -s <<'IN'
set -eu
export HOME=/tmp
mkdir p && cd p
git init -q
cat >a.c <<'C'
#include <stdio.h>

int main(void) {
    int unused;
    char *p = NULL;
    printf("%s", 1);
    return *p;
}
C
git add a.c
for linter in clang-tidy cppcheck compiler-warnings; do
  code=0
  out=$(cci-lint run --staged --default=none -E "$linter") || code=$?
  echo "$out"
  if [ "$code" != 1 ] || ! grep -qF "($linter)" <<<"$out"; then
    echo "error: $linter found nothing, exit $code" >&2
    exit 1
  fi
done
IN
echo "ok: $image"
