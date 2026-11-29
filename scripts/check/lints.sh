#!/usr/bin/env bash
# The check's lints step: lint-context and lint-references, built from marathon/ by
# scripts/build.sh, pass on the repository.
set -uo pipefail
source "$(dirname "$0")/lib.sh"

tools=$(mktemp -d)
trap 'rm -rf "$tools"' EXIT
if ! command -v go >/dev/null; then
  err "go is not on PATH, so lint-context and lint-references did not run; run 'mise install'" \
    "and activate mise, then rerun"
elif scripts/build.sh "$tools"; then
  "$tools/lint-context" || err "lint-context failed; fix the lines above, then rerun"
  "$tools/lint-references" || err "lint-references failed; fix the lines above, then rerun"
else
  err "the marathon/ commands do not build, so lint-context and lint-references did not run;" \
    "fix the lines above, then rerun"
fi

finish
