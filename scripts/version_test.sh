#!/bin/bash
set -euo pipefail

source "$(dirname "$0")/version.sh"

failures=0

assert_bump() {
  local description="$1" expected="$2" commit_messages="$3"
  local actual
  actual="$(bump_version 0.1.25 "${commit_messages}")"
  if [[ "${actual}" != "${expected}" ]]; then
    echo "FAIL: ${description}: expected ${expected}, got ${actual}"
    failures=$((failures + 1))
  fi
}

assert_bump "fix bumps the patch" 0.1.26 "fix: handle expired session"
assert_bump "chore bumps the patch" 0.1.26 "chore: cleanup the README.md"
assert_bump "feat bumps the minor" 0.2.0 "feat: add certificate resource"
assert_bump "scoped feat bumps the minor" 0.2.0 "feat(ssid): enable radsec"
assert_bump "feat wins over fix" 0.2.0 $'fix: a\nfeat: b\nchore: c'
assert_bump "bang bumps the minor" 0.2.0 "fix!: rename attribute"
assert_bump "breaking footer bumps the minor" 0.2.0 $'fix: rename attribute\n\nBREAKING CHANGE: renamed'
assert_bump "a feat mentioned mid-line is ignored" 0.1.26 "fix: the feat: prefix was parsed wrongly"

exit $((failures > 0))
