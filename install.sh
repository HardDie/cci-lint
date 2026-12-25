#!/bin/sh
# Installs a released cci-lint binary. Needs curl or wget, and tar (unzip on Windows).
#
#   curl -sSfL https://raw.githubusercontent.com/HardDie/cci-lint/main/install.sh | sh -s -- -b ~/.local/bin v0.1.0
#
# CCI_LINT_RELEASES_URL replaces https://github.com/HardDie/cci-lint/releases, for a mirror.
set -eu

usage() {
  cat <<USAGE
Usage: install.sh [-b <dir>] [<version>]
  -b <dir>    where to put the program (default: ./bin)
  <version>   a release such as v0.1.0 (default: the latest one)
USAGE
}

die() {
  echo "install.sh: $*" >&2
  exit 1
}

has() {
  command -v "$1" >/dev/null 2>&1
}

# download <url> <file>
download() {
  if has curl; then
    curl -fsSL --retry 3 -o "$2" "$1"
  elif has wget; then
    wget -q -O "$2" "$1"
  else
    die "curl or wget is needed"
  fi
}

# latest prints the version that <releases>/latest redirects to.
latest() {
  if has curl; then
    url=$(curl -fsSL --retry 3 -o /dev/null -w '%{url_effective}' "$releases/latest")
  elif has wget; then
    # The headers of every hop; the last Location is the one that counts.
    url=$(wget -S -O /dev/null "$releases/latest" 2>&1 | sed -n 's/^ *[Ll]ocation: *\([^ ]*\).*/\1/p' | tail -n 1)
  else
    die "curl or wget is needed"
  fi
  url=$(printf '%s' "$url" | tr -d '\r')
  case "$url" in
    */tag/*) echo "${url##*/tag/}" ;;
    *) return 1 ;;
  esac
}

sha256() {
  if has sha256sum; then
    sha256sum "$1"
  elif has shasum; then
    shasum -a 256 "$1"
  else
    die "sha256sum or shasum is needed"
  fi | sed 's/^\\//; s/ .*//'
}

# The body is a function, so that a script cut off by the network does nothing.
main() {
  releases=${CCI_LINT_RELEASES_URL:-https://github.com/HardDie/cci-lint/releases}
  bindir=./bin

  while getopts b:h opt; do
    case "$opt" in
      b) bindir=$OPTARG ;;
      h) usage && exit 0 ;;
      *) usage >&2 && exit 2 ;;
    esac
  done
  shift $((OPTIND - 1))
  [ $# -le 1 ] || { usage >&2 && exit 2; }

  program=cci-lint
  ext=tar.gz
  case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    MINGW* | MSYS* | CYGWIN*) os=windows program=cci-lint.exe ext=zip ;;
    *) die "no build for $(uname -s)" ;;
  esac
  case "$(uname -m)" in
    x86_64 | amd64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) die "no build for $(uname -m)" ;;
  esac
  # A shell under Rosetta sees an Intel machine.
  if [ "$os-$arch" = darwin-amd64 ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null)" = 1 ]; then
    arch=arm64
  fi

  version=${1:-}
  if [ -z "$version" ]; then
    version=$(latest) || die "can't find the latest release at $releases"
  fi
  case "$version" in
    v*) ;;
    *) version=v$version ;;
  esac

  name=cci-lint-${version#v}-$os-$arch
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM

  echo "Downloading cci-lint $version for $os-$arch"
  download "$releases/download/$version/$name.$ext" "$tmp/$name.$ext" ||
    die "can't download $releases/download/$version/$name.$ext"
  download "$releases/download/$version/SHA256SUMS" "$tmp/SHA256SUMS" ||
    die "can't download $releases/download/$version/SHA256SUMS"

  want=$(awk -v f="$name.$ext" '$2 == f { print $1 }' "$tmp/SHA256SUMS")
  [ -n "$want" ] || die "SHA256SUMS has no line for $name.$ext"
  got=$(sha256 "$tmp/$name.$ext")
  [ "$got" = "$want" ] || die "checksum mismatch for $name.$ext: want $want, got $got"

  case "$ext" in
    zip) unzip -q "$tmp/$name.$ext" -d "$tmp" ;;
    *) tar -xzf "$tmp/$name.$ext" -C "$tmp" ;;
  esac

  mkdir -p "$bindir"
  # A copy next to the target and a rename: a running cci-lint can be replaced.
  cp "$tmp/$name/$program" "$bindir/.$program.$$"
  chmod 755 "$bindir/.$program.$$"
  mv -f "$bindir/.$program.$$" "$bindir/$program"
  echo "Installed $bindir/$program"
}

main "$@"
