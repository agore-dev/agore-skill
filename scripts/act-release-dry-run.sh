#!/bin/sh
# Run the release workflow locally through workflow_dispatch with dry_run=true.
#
# The workflow must only build GoReleaser snapshot artifacts: no GitHub release,
# no publish, no cosign signing and therefore no OIDC token. Artifacts live in
# the container's copy of the checkout and are listed in the job log.
set -eu

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

sh scripts/act-image.sh

echo "act: running release workflow in snapshot dry-run mode"
# act's copy mode omits .git. GoReleaser accepts that in snapshot mode, but
# Go's automatic VCS stamping does not, so disable it for this local run only.
# GitHub Actions checks out a real repository, so the workflow keeps the
# default behavior.
act workflow_dispatch \
  --workflows .github/workflows/release.yml \
  --eventpath .github/act/release-dry-run.json \
  --job goreleaser \
  --env ACT=true \
  --env GOFLAGS=-buildvcs=false
