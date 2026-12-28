#!/bin/sh
# Makes sure that cci-lint is installed. The last line of the output is the path of the program.
#
#   sh install.sh            # any installed version will do; otherwise installs the latest release
#   sh install.sh v1.2.3     # exactly this version
#   sh install.sh latest     # the latest release, also over an installed one
#
# CCI_LINT_BIN_DIR       where to install (default: ~/.local/bin)
# CCI_LINT_INSTALLER     installer to run: a URL or a file (default: the one of the project)
# CCI_LINT_RELEASES_URL  mirror of the releases, read by the installer
set -eu

die() {
  echo "cci-lint skill: $*" >&2
  exit 1
}

# fits <program>: it runs, and it has the wanted version.
fits() {
  out=$("$1" version 2>/dev/null) || return 1
  [ -z "$want" ] && return 0
  case "$out " in
    *" version $want "*) return 0 ;;
    *) return 1 ;;
  esac
}

main() {
  [ $# -le 1 ] || die "usage: install.sh [<version>|latest]"
  want=${1:-}
  force=
  case "$want" in
    latest) want='' force=1 ;;
    "" | v*) ;;
    *) want=v$want ;;
  esac

  bindir=${CCI_LINT_BIN_DIR:-$HOME/.local/bin}
  installer=${CCI_LINT_INSTALLER:-https://raw.githubusercontent.com/HardDie/cci-lint/main/install.sh}
  program=$bindir/cci-lint
  case "$(uname -s)" in
    MINGW* | MSYS* | CYGWIN*) program=$program.exe ;;
  esac

  found=$(command -v cci-lint || true)
  for p in "$found" "$program"; do
    if [ -z "$force" ] && [ -n "$p" ] && fits "$p"; then
      echo "cci-lint is installed already"
      echo "$p"
      return
    fi
  done

  # To a file first: "curl | sh" would hide a failed download.
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM

  if [ -f "$installer" ]; then
    cp "$installer" "$tmp/install.sh"
  elif command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 -o "$tmp/install.sh" "$installer" || die "can't download $installer"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$tmp/install.sh" "$installer" || die "can't download $installer"
  else
    die "curl or wget is needed"
  fi

  if [ -n "$want" ]; then
    sh "$tmp/install.sh" -b "$bindir" "$want"
  else
    sh "$tmp/install.sh" -b "$bindir"
  fi
  fits "$program" || die "$program does not run"

  if [ "$(command -v cci-lint || true)" != "$program" ]; then
    echo "\"cci-lint\" does not start this program: put $bindir first in PATH, or use the path below"
  fi
  echo "$program"
}

main "$@"
