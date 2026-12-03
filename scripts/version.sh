#!/bin/bash
set -euo pipefail

# Prints the next version: the latest v* tag, bumped by the conventional commits since it.
# While on 0.x a breaking change bumps the minor, a feat bumps the minor, anything else the patch.
bump_version() {
  local current_version="$1"
  local commit_messages="$2"
  local major minor patch
  IFS=. read -r major minor patch <<< "${current_version}"

  if grep -qE '^[a-z]+(\([^)]*\))?!:|^BREAKING CHANGE' <<< "${commit_messages}" ||
    grep -qE '^feat(\([^)]*\))?:' <<< "${commit_messages}"; then
    echo "${major}.$((minor + 1)).0"
  else
    echo "${major}.${minor}.$((patch + 1))"
  fi
}

latest_version() {
  git describe --tags --abbrev=0 --match 'v[0-9]*' | sed 's/^v//'
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  current_version="$(latest_version)"
  bump_version "${current_version}" "$(git log "v${current_version}..HEAD" --format=%B)"
fi
