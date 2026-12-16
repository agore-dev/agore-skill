# Local act environment

These files let the CI and release workflows run on a workstation without
secrets, GitHub API writes, or a hosted runner.

## Image

`Dockerfile` builds `agore-skill/act-runner:local` from
`node:24-bookworm-slim` plus `build-essential`, `git`, `git-lfs`, `curl`, and
archive tools. It is ~570 MB, versus 1.1-1.6 GB for the catthehacker runner images,
and it is built natively for the host architecture (arm64 on Apple Silicon), so
there is no amd64 emulation. Node is needed for JavaScript actions,
`build-essential` for `go test -race`, and `git` for GoReleaser.

The image is local-only and tagged by `scripts/act-image.sh`; it is never
pushed.

## Commands

```sh
mise run ci:act             # fast CI gate (Ubuntu fast job, docs typecheck included)
mise run release:act-dry-run # workflow_dispatch with dry_run=true
```

act reads `.actrc` for the `ubuntu-latest` image and keeps the local checkout
in a container copy, so `bin/`, `coverage.out`, and `dist/` never appear in the
repository owned by root. The artifact server uses a temporary directory that
is removed on exit.

## Known act limitations

- act's copy mode omits `.git`. The Go jobs therefore set
  `GOFLAGS=-buildvcs=false` (the checkout snapshot has no commits); the lint
  job uses `--bind` because `goreleaser check` requires a repository. GitHub
  Actions checks out real history and keeps the default behavior.
- act's artifact server does not implement the `upload-artifact@v7` protocol
  (`mime_type`). The coverage upload step is guarded with `!env.ACT`; GitHub CI
  still uploads it.
- Local runs use linux/arm64 (native) rather than GitHub's linux/amd64
  `ubuntu-latest`. The workflows are architecture-independent, but the macOS
  and Windows matrix legs remain GitHub-only.
- The fast gate runs docs typecheck as well when dispatched manually (empty diff runs all scopes). Full docs build and the release gate remain GitHub/release-branch concerns.
- act emulates `actions/checkout` by copying the local working tree into the
  container, so the `lfs: true` option is inert locally and the copied
  `docs/public/demos/*.gif|mp4` files are already real media. GitHub Actions
  runs the real checkout and pulls the LFS objects.
- The image ships `git-lfs` so the checkout action and any `git lfs` command
  behave the same way locally as on a hosted runner.
