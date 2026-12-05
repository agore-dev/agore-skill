#!/bin/sh
# Run the CI workflow locally with act, without secrets or GitHub writes.
#
# Only the ubuntu-latest leg of the Go matrix is executed, and the docs job is
# intentionally skipped until docs v2 lands (the documentation tree is owned by
# a separate session). The remaining jobs are Go, quality, lint and security.
#
# act copies the local checkout into the container instead of bind-mounting it,
# so generated files (coverage.out, bin/, dist/) never appear in the repository
# owned by root. The artifact server writes to a temporary directory that is
# removed on exit.
#
# GOFLAGS=-buildvcs=false is an act-only workaround: this checkout currently
# has no git commits (and act does not copy .git), so Go's automatic VCS
# stamping would fail. GitHub Actions checks out a real commit, so the workflow
# itself is unchanged and keeps default VCS stamping.
set -eu

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

sh scripts/act-image.sh

artifacts=$(mktemp -d "${TMPDIR:-/tmp}/agore-skill-act-artifacts.XXXXXX")
trap 'rm -rf "$artifacts"' EXIT INT TERM

run_job() {
  job=$1
  shift

  echo "act: running CI job $job"
  act workflow_dispatch \
    --workflows .github/workflows/ci.yml \
    --eventpath .github/act/ci.json \
    --job "$job" \
    --artifact-server-path "$artifacts" \
    --env ACT=true \
    --env GOFLAGS=-buildvcs=false \
    "$@"
}

# The matrix is reduced to Ubuntu for local runs; macOS and Windows remain
# covered by GitHub-hosted runners.
run_job go --matrix os:ubuntu-latest
run_job quality

# act's default copy mode does not include .git, but `goreleaser check` needs a
# repository to validate the SCM release configuration. The lint job only reads
# the checkout, so bind-mount it (including .git) for that job alone.
run_job lint --bind

run_job security

# Docs are owned by a separate session and are being refactored. Set
# ACT_INCLUDE_DOCS=1 once docs v2 lands to exercise that job too.
if [ "${ACT_INCLUDE_DOCS:-0}" = "1" ]; then
  run_job docs
else
  echo "act: docs job skipped (set ACT_INCLUDE_DOCS=1 to include it)"
fi

echo "act: CI jobs passed (go ubuntu-only, quality, lint, security)"
