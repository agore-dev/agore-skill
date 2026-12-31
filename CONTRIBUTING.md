# Contributing to agore-skill

Thanks for your interest in contributing. This document covers the local setup, the quality gates a pull request must pass, and the conventions the project uses. The deeper engineering context lives in the developer docs under [`docs/dev/`](docs/dev/):

- [Architecture](docs/dev/architecture.md) — repository structure, the eleven internal packages, `App` / `ui.Renderer` state ownership, injectable git seams, and the deterministic offline-first design.
- [Dev setup](docs/dev/dev-setup.md) — the pinned mise toolchain, test layers, the 90% coverage gate, and running CI locally with `act`.
- [Extending commands & rules](docs/dev/extending.md) — how to add a Cobra command or a lint rule with a safe auto-fix.
- [Maintenance & releases](docs/dev/maintainers.md) — the mise task catalog, CI workflows, docs site & VHS demo upkeep, dual-track releases, and the OpenSSF security baseline.

By participating you agree to the [Code of Conduct](CODE_OF_CONDUCT.md).

## Setup

Everything is pinned in [`mise.toml`](mise.toml): Go, Node, pnpm, golangci-lint, actionlint, shellcheck, goreleaser, govulncheck, act and VHS. Install mise first, then:

```bash
git clone https://github.com/agore-dev/agore-skill
cd agore-skill
mise install      # installs every pinned tool
mise run setup    # go mod download + docs and action pnpm install --frozen-lockfile
```

## Build, test, coverage

```bash
mise run build    # go build -trimpath -o bin/agore-skill ./cmd/agore-skill
mise run vet      # go vet ./...
mise run test     # go test ./...
mise run test:race
mise run cover    # race tests with coverage; fails below 90.0%
```

The coverage gate (`scripts/coverage.sh`) enforces a 90.0% total minimum (currently ~90%) and runs the race detector. It honors `COVERAGE_PROFILE` and `COVERAGE_MIN` if you need to override either locally.

## Lint, security, e2e

```bash
mise run lint     # golangci-lint, actionlint, shellcheck, goreleaser check
mise run security # govulncheck ./...
mise run e2e      # full CLI lifecycle in a temp dir; must not write to the repo
```

The e2e script builds the binary, runs `init → create → inspect → lint --strict → release --snapshot --clean`, verifies archive contents, checksums, that `SKILL.md` was never rewritten and that nothing leaked into the repository.

## Docs development

The docs site is a Fumadocs app in [`docs/`](docs/README.md), bilingual (`en`, `zh`), with content mirrored per locale under `docs/content/docs/{en,zh}/`.

```bash
pnpm --dir docs dev     # dev server at http://localhost:3000
mise run docs:build     # production build (also type-checks)
```

Terminal demos are recorded as [VHS](https://github.com/charmbracelet/vhs) tapes in `docs/vhs/` and rendered into `docs/public/demos/`:

```bash
mise run build
mise run docs:vhs       # requires ttyd and ffmpeg on PATH
```

Conventions for new or edited pages: one page, one Diátaxis type; the audience decides the section; cross-page links use relative file paths; `zh/` mirrors `en/` paths exactly. See [docs site & VHS demo upkeep](docs/dev/maintainers.md#docs-site--vhs-demos) for maintaining pages and re-recording terminal demos.

## Local CI and release dry-run with act

Both tasks need Docker; the runner image is built locally from `.github/act/Dockerfile` (never pulled from a registry):

```bash
mise run ci:act                # the CI workflow's ubuntu Go job, locally
mise run release:act-dry-run   # release workflow as a GoReleaser snapshot, no publish/sign
```

## Versioning policy (Beta)

`agore-skill` is in Beta and ships **rolling `v0.x` minor releases** until `v1.0`. Breaking changes to CLI flags, `agore.yaml`, or JSON/SARIF output are allowed between `v0.x` minors; record them in `CHANGELOG.md` under `[Unreleased]` with a migration table so the next `v0.5.0`-style minor release is a clean, documented interface cut.

## Branch, commit and PR conventions

- **Branches**: work in a feature branch off `main`; keep it up to date.
- **CI and releases**: PRs to `main` run the fast gate only (Go vet/unit tests/build/lint, plus docs typecheck when `docs/` changes). Before a release, batch `main` into a PR targeting the `release` branch: that PR runs the full gate (race + coverage, security, e2e, full docs build, Windows/macOS matrix). Tag releases only from validated `release` commits; the release workflow verifies the tag is reachable from `release` before publishing.
- **Commits**: conventional-commit prefixes, matching the GoReleaser changelog groups — `feat:`, `fix:`, `refactor:`, `docs:`, `test:`, `chore:`. Dependency PRs from Dependabot use `chore(deps)` and workflow updates `chore(ci)`.
- **Pull requests**: use the [pull request template](.github/PULL_REQUEST_TEMPLATE.md); keep one logical change per PR; all checklist items must pass.
- **Actions**: every GitHub Action is pinned to a full commit SHA with a version comment; keep that format when touching workflows.

## Code review

Every PR needs at least one review from a code owner (see [`CODEOWNERS`](.github/CODEOWNERS)) before merge. Reviewers check behavior, tests, docs impact and that the hard invariants hold: `SKILL.md` is never rewritten, git tags stay the only version source, and no new top-level command is added without an accepted proposal.

## Tests are required

- User-facing behavior changes need unit tests (table-driven where possible) and, where they touch the lifecycle, coverage in `scripts/e2e.sh`.
- A new lint rule needs rule-level tests plus a check that the built-in templates still lint clean.
- Statement coverage must stay at or above **90%** — `mise run ci` fails otherwise.
- Docs-only changes skip the Go gates; run `mise run docs:build` locally, and the `release` branch gate still enforces the full docs build before release.

## Security reporting

Do not open public issues for security vulnerabilities. Follow the coordinated-disclosure process in [SECURITY.md](SECURITY.md) (GitHub private security advisories).

## Code of Conduct

See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) (Contributor Covenant 2.1).

---

Copyright 2026 Agore. Licensed under [Apache-2.0](LICENSE).
