<div align="center">

[English](README.md) · [简体中文](README.zh.md)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/public/brand/agore-skill-dark.svg">
  <img alt="Agore SKILL" src="docs/public/brand/agore-skill-light.svg" width="640">
</picture>

# Agore SKILL

[![CI](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml/badge.svg)](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml)
[![CodeQL](https://img.shields.io/badge/CodeQL-enabled-brightgreen?logo=github)](.github/workflows/codeql.yml)
[![Go Reference](https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white)](https://pkg.go.dev/github.com/agore-dev/agore-skill)
[![Go Report Card](https://img.shields.io/badge/go%20report%20card-pending-yellow)](https://goreportcard.com/report/github.com/agore-dev/agore-skill)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![OpenSSF Scorecard](https://img.shields.io/badge/OpenSSF%20Scorecard-pending-yellow)](https://scorecard.dev/viewer/?uri=github.com/agore-dev/agore-skill)
[![OpenSSF Best Practices](https://img.shields.io/badge/OpenSSF%20Best%20Practices-ready-brightgreen)](OPENSSF.md)
[![Docs](https://img.shields.io/badge/docs-EN%20%2F%20%E4%B8%AD%E6%96%87-blue)](docs/README.md)

`agore-skill` is a production-side SDLC CLI for [Agent Skills](https://agentskills.io). It initializes a repository, scaffolds new skills, shows how much context each skill costs, enforces deterministic lint rules, and releases skills with independent git tags. It is strictly orthogonal to consumption tools such as `npx skills` (skills.sh), which install skills; this CLI builds and ships them.

</div>

Two invariants hold everywhere:

- **Git tags are the single source of truth for versions.** A skill's version lives in a git tag (`<skill-name>/vX.Y.Z` or, in a single-skill repo, `vX.Y.Z`); `release` never rewrites `SKILL.md` to bump it.
- **`lint --fix` is the one repair path.** It atomically repairs safe frontmatter and script-permission issues; no other command modifies skill files.

## Demo

![agore-skill inspect: L1/L2/L3 context footprint panel](docs/public/demos/inspect.gif)

*`agore-skill inspect` shows each skill's L1 metadata budget, L2 body budget and the L3 progressive-disclosure tree with per-file token counts.*

## Features

- **Five SDLC commands**: `init`, `create`, `inspect`, `lint`, `release` — nothing else at the top level. Evaluation is provided by the separate [`agore-eval`](https://github.com/agore-dev/agore-eval) CLI.
- **L1/L2/L3 inspection**: L1 metadata (name + description) tokens, L2 `SKILL.md` body tokens and lines, L3 progressive-disclosure tree over `references/`, `scripts/` and `assets/` with per-file token counts, orphan files and dead references marked.
- **10 deterministic lint rules** (`SPEC-001` … `SEC-002`): fully offline, fixed severity (`Error`/`Warning`), per-skill `ignore` lists, `--strict`, `--json` and SARIF 2.1.0 (`--sarif`) output. Templates scaffolded by `create` lint clean out of the box.
- **Lazy, atomic autofix**: `lint --fix` applies safe single-round fixes (frontmatter key/name normalization and script `+x`) with atomic writes and byte-preserved Markdown bodies; `--fix-dry-run` previews a concise unified diff without writing.
- **Independent tags**: every skill in a monorepo is versioned by its own tag; a single-skill root repository may use plain `vX.Y.Z`.
- **Deterministic bundles**: `.zip` + `.tar.gz` archives with a `<skill-name>/` top-level directory, `skill.exclude` filters, SHA-256 checksums and a path-level changelog always built during `release`.
- **GitHub publisher**: creates a release and uploads the raw bundle artifacts through the GitHub REST API with `GITHUB_TOKEN`. An opt-in ClawHub publisher streams the filtered skill directory directly with `CLAWHUB_TOKEN`.
- **Snapshot mode**: `release --snapshot` bundles locally as `v0.0.0-snapshot` — no git tag, no clean-tree requirement, no upload, and works without an `agore.yaml`.
- **Zero-config**: no `mode` field; skill paths default to `.` and `skills/*`, and `inspect`, `lint` and `release --snapshot` run without an `agore.yaml`. Evaluation is not part of this CLI; install `agore-eval` separately.
- **Bilingual docs**: English and Chinese, organized as two audiences (User, Contributor) × the Diátaxis four quadrants.

## Installation

```bash
brew install agore-dev/tap/agore-skill
```

For development, build from source with [mise](https://mise.jdx.dev), which pins the whole toolchain (Go, golangci-lint, goreleaser, govulncheck, VHS, act):

```bash
git clone https://github.com/agore-dev/agore-skill
cd agore-skill
mise install      # pinned Go, Node, pnpm, lint and release tooling
mise run build    # produces bin/agore-skill
export PATH="$PWD/bin:$PATH"
agore-skill --help
agore-skill --version   # local builds report "dev"
```

## Quickstart

```bash
agore-skill init --yes
agore-skill create demo-skill -t progressive \
  -d "Use when testing the agore-skill lifecycle end to end."
agore-skill inspect
agore-skill lint --strict
agore-skill release --skill demo-skill --snapshot --clean
```

What you get: `agore.yaml` in the current directory; `skills/demo-skill/` with `SKILL.md` and `references/guide.md` (the `progressive` template lints clean with zero errors and zero warnings); `lint --strict` exits `0` with `✓ No lint issues found.`; and a `dist/` directory holding `demo-skill_v0.0.0-snapshot.zip`, `demo-skill_v0.0.0-snapshot.tar.gz`, `demo-skill_v0.0.0-snapshot_checksums.txt` and `demo-skill_v0.0.0-snapshot_CHANGELOG.md`.

The full documentation is bilingual and lives in the Fumadocs site under `docs/` (English at `/en`, Chinese at `/zh`; the site root is a language chooser). For local development, run the dev server with `pnpm --dir docs dev`; a production build is `mise run docs:build`, which statically exports the site to `docs/out/` — deployable to Cloudflare Pages (see the "Deploy to Cloudflare Pages" section of `docs/README.md` for the exact wizard settings).

## Commands

| Command | Description |
| --- | --- |
| `agore-skill init` | Create an `agore.yaml` for this repository. |
| `agore-skill create [name]` | Scaffold a new Agent Skill (`minimal`, `progressive`, `scripted` templates). |
| `agore-skill inspect [target...]` | Show the context footprint of one or more skills. |
| `agore-skill lint [target...]` | Run deterministic static checks on one or more skills; `--fix`/`--fix-dry-run` apply or preview safe fixes. |
| `agore-skill release` | Lint, bundle and publish one skill release. |

Evaluation is intentionally **not** a subcommand: install and run the standalone [`agore-eval`](https://github.com/agore-dev/agore-eval) CLI directly. Every command accepts `--config` (path to `agore.yaml`), `--verbose` and `--no-color`; non-TTY output and `NO_COLOR` automatically render plain text. See the CLI reference in the [user docs](docs/content/docs/en/user/reference/cli.mdx) for the full flag matrix.

### Configuration

A minimal `agore.yaml` (what `agore-skill init --yes` generates):

```yaml
version: 1
project:
  name: my-skills
  repository: ""
workspace:
  base: main
skill:
  paths:
    - .
    - skills/*
  exclude:
    - evals/**
    - tests/**
    - '**/*_test.*'
  lint:
    strict: false
    ignore: []
    budgets:
      description_max_tokens: 120
      body_max_tokens: 2500
      body_max_lines: 300
  release:
    publishers:
      - type: github
```

### Tag formats

- **Standard**: `<skill-name>/vX.Y.Z` (for example `diataxis/v1.2.0`) — one tag per skill, independent versions in a monorepo.
- **Single-skill root repository**: plain `vX.Y.Z` (for example `v1.2.0`) is only valid when the workspace contains exactly one skill; it binds to that skill.

## Development

All tooling is pinned in [`mise.toml`](mise.toml) and used through mise tasks:

| Task | What it does |
| --- | --- |
| `mise run ci` | Build, vet, test (with race detector) and enforce the coverage gate. |
| `mise run lint` | golangci-lint, actionlint, shellcheck and `goreleaser check`. |
| `mise run security` | `govulncheck` vulnerability scan. |
| `mise run e2e` | Full CLI lifecycle (init → create → inspect → lint → snapshot release) in a temp directory. |
| `mise run docs:build` | Production build of the Fumadocs site. |
| `mise run ci:act` | Run the CI workflow locally with [act](https://github.com/nektos/act) (needs Docker). |
| `mise run release:act-dry-run` | Run the release workflow locally as a GoReleaser snapshot. |
| `mise run docs:vhs` | Render the VHS terminal recordings in `docs/vhs/` into `docs/public/demos/`. |

Current state: test coverage is above the **90.0%** gate (`scripts/coverage.sh`), the Go module floor is `go 1.26.0` and mise pins the newest security-patched toolchain (**Go 1.26.12**) so `govulncheck` has no reachable standard-library findings; the docs site uses **Node 24** and **pnpm 10**. `mise run check` runs the full local gate (ci, lint, security, docs:build, e2e). See [CONTRIBUTING.md](CONTRIBUTING.md).

## Releases

- **CLI releases** are published on `v*` tags by [GoReleaser](https://goreleaser.com) (`.goreleaser.yaml`) and signed with [cosign](https://github.com/sigstore/cosign) (`.github/workflows/release.yml`). Manual workflow dispatch defaults to a snapshot dry run that never publishes or signs.
- **Skill releases** use the independent `<skill>/vX.Y.Z` tag namespace and never trigger the CLI release workflow; the `release` command lints, bundles and (optionally) publishes them.
- **Snapshot mode** (`release --snapshot`, or a GoReleaser snapshot) produces artifacts locally without any tag or upload.
- **No real release has been performed yet**; the pipeline is in place for the first tag.

## Documentation

The Fumadocs site (`docs/`) is bilingual — English and Chinese, with the site root as a language chooser — and each locale has two audiences, **User** and **Contributor**, each organized into the Diátaxis four quadrants (tutorials, how-to guides, reference, explanation). The docs use custom MDX components (`FileTree`, `Terminal`, `Mermaid` diagrams and [VHS](https://github.com/charmbracelet/vhs) terminal recordings rendered by `mise run docs:vhs`).

- Entry points: `docs/content/docs/en/index.mdx`, `docs/content/docs/zh/index.mdx`
- User reference (commands, lint rules, release format, JSON schemas): `docs/content/docs/en/user/reference/`
- Contributor reference (architecture, CI workflows, mise tasks, release process): `docs/content/docs/en/contributor/reference/`

## Contributing

Contributions are welcome — start with [CONTRIBUTING.md](CONTRIBUTING.md) and the contributor docs. Pull requests must pass `mise run check`; tests are required for user-facing changes and statement coverage stays at or above 90%.

## Security

Report vulnerabilities through **GitHub private security advisories**, never as public issues: see [SECURITY.md](SECURITY.md). The supply-chain posture is tracked in [SECURITY-INSIGHTS.yml](SECURITY-INSIGHTS.yml) and [OPENSSF.md](OPENSSF.md).

## Support

Bug reports and feature requests go to [GitHub Issues](https://github.com/agore-dev/agore-skill/issues) and should follow the issue templates; what to include is described in [SUPPORT.md](SUPPORT.md).

## Governance

The maintainer model, lazy consensus, the release-manager role, decision records and branch-protection recommendations are described in [GOVERNANCE.md](GOVERNANCE.md).

## Changelog

All notable changes are documented in [CHANGELOG.md](CHANGELOG.md) (Keep a Changelog format; the project pre-dates its first release, so everything is under *Unreleased*).

## OpenSSF status

The repository targets the OpenSSF Best Practices program and the OpenSSF Scorecard. The workflows and policy files are already in place; the badges activate when the repository becomes public. Readiness details and the exact activation checklist live in [OPENSSF.md](OPENSSF.md).

## License

[Apache-2.0](LICENSE) — Copyright 2026 Agore. Third-party toolchains and actions are pinned in [`mise.toml`](mise.toml) and the workflow files.
