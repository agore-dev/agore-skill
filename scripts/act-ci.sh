#!/bin/sh
# Run the fast CI workflow locally with act, without secrets or GitHub writes.
#
# The fast gate is a single Ubuntu job (static checks, unit tests, build and
# docs typecheck). The expensive release gate (race+coverage, security, e2e,
# full docs build, Windows/macOS) runs on the `release` branch only.
#
# act copies the local checkout into the container instead of bind-mounting it,
# so generated files (coverage.out, bin/, dist/) never appear in the repository
# owned by root.
#
# GOFLAGS=-buildvcs=false is an act-only workaround: this checkout snapshot has
# no git metadata in copy mode, so Go's automatic VCS stamping would fail.
set -eu

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

sh scripts/act-image.sh

echo "act: running CI fast gate"
act workflow_dispatch \
  --workflows .github/workflows/ci.yml \
  --eventpath .github/act/ci.json \
  --job fast \
  --env ACT=true \
  --env GOFLAGS=-buildvcs=false

echo "act: fast CI gate passed"
