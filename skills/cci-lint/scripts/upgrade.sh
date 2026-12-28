#!/bin/sh
# Upgrades this skill, cci-lint and the tools that cci-lint runs. Run it in the project.
#
#   sh upgrade.sh          # everything
#   sh upgrade.sh skill    # only the directory of this skill
#   sh upgrade.sh tools    # only cci-lint and its tools
#
# What a package manager installed is upgraded with that manager.
#
# CCI_LINT_SKILL_ARCHIVE  archive of the repository: a URL or a file (default: the main branch)
# The variables of install.sh work here too.
set -eu

die() {
  echo "cci-lint skill: $*" >&2
  exit 1
}

# manager <command> [<argument>...] runs a package manager, or names the command if it is missing.
manager() {
  command -v "$1" >/dev/null 2>&1 || die "$1 is not on PATH; run this where it is: $*"
  echo "Running $*"
  "$@"
}

# lists <lock file>: the file exists and has this skill.
lists() {
  [ -f "$1" ] && grep -q '"cci-lint"' "$1"
}

upgrade_skill() {
  case "$dir/" in
    */.claude/plugins/* | */plugins/cache/*)
      manager claude plugin marketplace update cci-lint
      manager claude plugin update cci-lint@cci-lint
      return
      ;;
  esac
  if grep -qs '^module github.com/HardDie/cci-lint$' "$dir/../../go.mod"; then
    die "$dir is in a checkout of cci-lint: use git pull there"
  fi

  # <root>/.agents/skills/cci-lint; "npx skills" keeps a hash of the directory in a lock file.
  root=$(cd "$dir/../../.." && pwd -P)
  if lists "$root/skills-lock.json"; then
    cd "$root"
    manager npx --yes skills update cci-lint --project --yes
    return
  fi
  if [ "$root" = "$(cd "$HOME" && pwd -P)" ]; then
    if lists "$root/.agents/.skill-lock.json" || lists "${XDG_STATE_HOME:-$root/.local/state}/skills/.skill-lock.json"; then
      manager npx --yes skills update cci-lint --global --yes
      return
    fi
  fi

  archive=${CCI_LINT_SKILL_ARCHIVE:-https://github.com/HardDie/cci-lint/archive/refs/heads/main.tar.gz}
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM

  if [ -f "$archive" ]; then
    cp "$archive" "$tmp/archive.tar.gz"
  elif command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 3 -o "$tmp/archive.tar.gz" "$archive" || die "can't download $archive"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$tmp/archive.tar.gz" "$archive" || die "can't download $archive"
  else
    die "curl or wget is needed"
  fi

  mkdir "$tmp/repo"
  tar -xzf "$tmp/archive.tar.gz" -C "$tmp/repo" --strip-components=1 || die "can't unpack $archive"
  new=$tmp/repo/skills/cci-lint
  [ -f "$new/SKILL.md" ] || die "$archive has no skills/cci-lint"

  if diff -r "$dir" "$new" >/dev/null 2>&1; then
    echo "The skill is up to date: $dir"
    return
  fi

  # The user may have edited the skill, so the old copy stays.
  old=$(mktemp -d)
  cp -R "$dir/." "$old"
  rm -rf "$dir/SKILL.md" "$dir/references" "$dir/scripts"
  cp -R "$new/." "$dir" || die "can't write to $dir; the old copy is in $old"
  echo "Upgraded the skill: $dir"
  echo "The old copy is in $old"
}

upgrade_tools() {
  program=$(command -v cci-lint || true)
  if [ -n "$program" ] && [ -z "${CCI_LINT_BIN_DIR:-}" ]; then
    now=$("$program" version 2>/dev/null || echo "$program, which does not run")
    echo "Installed now: $now"
    case "$now" in
      *-custom-*) die "$program has plugins: build it again with \"cci-lint custom\"" ;;
    esac
    target=$program
    if [ -L "$program" ]; then
      target=$(readlink "$program")
    fi
    case "$target" in
      */Cellar/*)
        manager brew update
        manager brew upgrade HardDie/cci-lint/cci-lint
        ;;
      */scoop/*)
        manager scoop update
        manager scoop update cci-lint
        ;;
      *)
        [ ! -L "$program" ] || die "$program is a link to $target: upgrade cci-lint the way it was installed"
        CCI_LINT_BIN_DIR=$(dirname "$program")
        export CCI_LINT_BIN_DIR
        program=
        ;;
    esac
  else
    program=
  fi

  if [ -z "$program" ]; then
    out=$(sh "$dir/scripts/install.sh" latest) || die "can't install the latest cci-lint"
    echo "$out"
    program=$(echo "$out" | tail -n 1)
  fi
  "$program" version

  # A release of cci-lint pins the versions of its tools.
  "$program" doctor --install
}

main() {
  dir=$(cd "$(dirname "$0")/.." && pwd -P)

  [ $# -le 1 ] || die "usage: upgrade.sh [skill|tools]"
  case "${1:-}" in
    skill) upgrade_skill ;;
    tools) upgrade_tools ;;
    "")
      # Two processes: the second one is the upgraded script, and it runs even if the first one fails.
      status=0
      sh "$dir/scripts/upgrade.sh" skill || status=1
      sh "$dir/scripts/upgrade.sh" tools || status=1
      return "$status"
      ;;
    *) die "usage: upgrade.sh [skill|tools]" ;;
  esac
}

# One line: the script replaces itself, so the shell must not read on.
main "$@"; exit
