# Dev setup

Install the pinned mise toolchain, run unit/race/coverage/e2e tests and local act CI, and open your first pull request.

Set up a complete local development environment using the pinned `mise.toml` toolchain, run the full offline quality gate, and land your first pull request.

## Prerequisites & setup

Install [mise](https://mise.run):

```bash
curl https://mise.run | sh
```

`mise.toml` at the repository root pins the full development toolchain (Go 1.26.12, Node 24.14.0, pnpm 10.32.1, golangci-lint 2.15.0, actionlint 1.7.12, shellcheck 0.12.0, GoReleaser 2.20.3, govulncheck 1.10.0, act 0.2.87, VHS 0.12.1). It activates automatically when you enter the repository; Docker is additionally required if you want to run GitHub Actions locally with `act`.

Pull down all Go, docs-site, and GitHub Action dependencies and build the binary:

```bash
mise run setup
mise run build
./bin/agore-skill --help
```

`mise run build` compiles with `-trimpath` into gitignored `bin/agore-skill`.

## Test layers & 90.0% coverage gate

Tests live beside the code in every package using table-driven cases:

| Layer | Command | What it covers |
| --- | --- | --- |
| Unit & race tests | `mise run test` / `mise run test:race` | Fast, deterministic package tests and race detection (`go test -race ./...`) |
| Command tests | `mise run test` (`internal/cli/cli_test.go`) | Injects fake Git, fake output streams, and fake publishers into `App`, driving every Cobra command in-process |
| Coverage gate | `mise run cover` | Runs `scripts/coverage.sh` (`-covermode=atomic`), failing below **90.0%** statement coverage (overridable via `COVERAGE_MIN`; the profile defaults to `coverage.out`) |
| End-to-end tests | `mise run e2e` | Runs `scripts/e2e.sh`, exercising the full lifecycle with the real compiled binary in a temp directory |
| GitHub Action | `mise run action:check` | Runs the Node 24 unit and HTTP integration tests under `action/` and verifies the committed esbuild bundle is current |

A cross-package invariant in `internal/lint/rules_test.go` asserts that all three embedded scaffold templates (`minimal`, `progressive`, `scripted`) lint with **0 errors and 0 warnings**.

### What `scripts/e2e.sh` verifies

`mise run e2e` (or `sh scripts/e2e.sh`) runs 11 stages in an isolated temp directory:

1. Compiles `./cmd/agore-skill` with `-trimpath`.
2. Runs `agore-skill --help`.
3. Runs `init --yes` (creating `agore.yaml`, `.gitignore`, and the workflow).
4. Scaffolds `skills/demo-skill` with `create -t progressive`.
5. Runs `inspect` without crashing.
6. Verifies `lint --strict` exits `0`.
7. Runs `release --snapshot --clean` to produce all four artifacts.
8. Verifies `demo-skill/SKILL.md` and `demo-skill/references/guide.md` exist in both `.tar.gz` and `.zip`.
9. Verifies `sha256sum -c` (`shasum -a 256 -c` on macOS).
10. Verifies `SKILL.md` hash is identical before and after release.
11. Confirms `dist/` never leaks into the repository.

### Full local gate in one pass

Before opening a PR, run the complete set of local checks that CI runs:

```bash
mise run vet        # go vet ./...
mise run lint       # golangci-lint, actionlint, shellcheck, goreleaser check
mise run security   # govulncheck ./...
mise run ci         # build + vet + test + test:race + cover
mise run action:check # GitHub Action tests + bundle freshness check
mise run check      # ci + lint + security + docs:build + action:check + e2e
```

## Run the real CI workflows locally with `act`

When pushing repeatedly just to verify `.github/workflows/` gets old, use the repository's built-in `act` environment to run the workflows in local containers (requires Docker; nothing is written remotely and no GitHub Secrets are consumed):

```bash
mise run ci:act                        # Go (ubuntu leg), quality, lint, security
ACT_INCLUDE_DOCS=1 mise run ci:act     # also run the docs job
mise run release:act-dry-run           # release workflow as a GoReleaser snapshot
```

The local `act` flow: `scripts/act-image.sh` builds `agore-skill/act-runner:local` from `.github/act/Dockerfile` (node 24 + build-essential, native arch, never pushed); `act` reads `.actrc` (ubuntu-latest maps to the local image, pull disabled, rm always) and picks the payload — `ci.json` (`workflow_dispatch`) runs the Go job reduced to the ubuntu leg plus quality, lint and security, while `release-dry-run.json` (`dry_run true`) runs a GoReleaser snapshot with no release, no publish, no cosign and no OIDC. The docs job runs only with `ACT_INCLUDE_DOCS=1`, and the coverage upload is skipped when `env.ACT` is set.

Relevant files for the local `act` environment are `.actrc`, `.github/act/Dockerfile`, `.github/act/ci.json`, `.github/act/release-dry-run.json`, and `scripts/act-*.sh`. Three known differences to keep in mind:

- act's copy mode has no `.git`, so Go jobs work around it with `GOFLAGS=-buildvcs=false`; only the `lint` job uses `--bind`, because `goreleaser check` needs a Git repository context.
- `act` does not support `upload-artifact@v7`, so the coverage upload step is guarded with `if: ${{ !env.ACT }}`.
- The macOS / Windows matrix and `linux/amd64` run only on GitHub Actions; running locally on an ARM machine uses the native `linux/arm64`.

## Land your first pull request

> Never commit directly to `main`; branch protection requires a pull request. Do not create release tags (`vX.Y.Z` or `<skill>/vX.Y.Z`) during feature development.

1. **Create a feature branch**

   ```bash
   git checkout -b fix/your-change
   ```

2. **Implement and add table-driven tests**

   Keep one concern per package (see [Architecture](./architecture.md)); domain packages must never import `internal/cli`. Add happy-path and boundary cases to the matching `*_test.go`, keeping statement coverage at or above 90.0%.

3. **Pass the full local gate**

   ```bash
   mise run check
   ```

4. **Commit with conventional prefixes and open a PR**

   Commit prefixes line up with the GoReleaser changelog groups: `feat:`, `fix:`, `docs:`, `test:`, `chore:` (`docs:`, `test:`, and `chore:` are filtered out of the CLI binary changelog). For example:

   ```bash
   git commit -m "test(release): cover negated character classes in MatchExclude"
   git push -u origin fix/your-change
   ```

   Open a PR against `main` and fill in `.github/PULL_REQUEST_TEMPLATE.md`. CI automatically runs the cross-platform Go matrix, the coverage gate, lint, `govulncheck`, the docs build, CodeQL, dependency review, and OpenSSF Scorecard.

## Related

- Code layering and package responsibilities: [Architecture](./architecture.md)
- Adding commands or lint rules: [Extending commands & rules](./extending.md)
- All `mise` tasks, docs upkeep, and the release process: [Maintenance & releases](./maintainers.md)
