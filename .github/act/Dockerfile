# Minimal runner image for local `act` runs.
#
# The official catthehacker runner images are 1.1-1.6 GB. CI only needs Node
# (to execute JavaScript actions such as jdx/mise-action), git for GoReleaser's
# repository inspection, and a C toolchain for `go test -race`. Basing on the
# slim Node image keeps the local image a few hundred MB while still providing
# everything the Go, quality, lint and security jobs need.
FROM node:24-bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        build-essential \
        ca-certificates \
        curl \
        git \
        git-lfs \
        gzip \
        tar \
        unzip \
        xz-utils \
    && rm -rf /var/lib/apt/lists/*

# act executes JavaScript actions itself; a predictable non-interactive shell
# keeps composite actions (mise-action) well behaved.
SHELL ["/bin/bash", "-e", "-o", "pipefail", "-c"]
