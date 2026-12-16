#!/bin/sh
# Run the test suite with the race detector and coverage, failing when total
# statement coverage drops below COVERAGE_MIN (default 90.0%). A single
# race+coverage run replaces separate test/test:race/cover passes.
set -eu

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

profile=${COVERAGE_PROFILE:-coverage.out}
minimum=${COVERAGE_MIN:-90.0}

go test -race -covermode=atomic -coverprofile="$profile" ./...

total=$(go tool cover -func="$profile" | awk '/^total:/ { gsub(/%/, "", $3); print $3 }')

if [ -z "$total" ]; then
  echo "coverage: could not read total coverage from $profile" >&2
  exit 1
fi

echo "coverage: ${total}% (minimum ${minimum}%)"

awk -v total="$total" -v minimum="$minimum" 'BEGIN {
  if (total + 0 < minimum + 0) {
    printf "coverage gate failed: %.1f%% < %.1f%%\n", total, minimum > "/dev/stderr"
    exit 1
  }
}'
