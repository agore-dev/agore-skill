#!/bin/sh
# Build the local act runner image described by .github/act/Dockerfile.
#
# The image is tagged locally (never pushed) and reused across runs. Building
# is incremental, so calling this before every act run is cheap.
set -eu

root=$(cd -- "$(dirname -- "$0")/.." && pwd)
cd "$root"

image=agore-skill/act-runner:local

echo "act: building local runner image $image"
docker build --tag "$image" .github/act
