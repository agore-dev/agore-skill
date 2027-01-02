# Maintenance & releases

The mise task catalog, GitHub Actions workflows, docs site and VHS recording upkeep, the dual CLI & skill release tracks, and the OpenSSF security baseline.

Day-to-day repository maintenance lives in `mise.toml` and `.github/workflows/`. Use this reference for tasks, CI workflows, docs & VHS upkeep, binary vs. skill releases, and supply-chain hardening.

## `mise` tasks

`mise.toml` pins Go 1.26.12 (above the `go 1.26.0` module floor to keep `govulncheck` stdlib findings at zero), Node 24.14.0, pnpm 10.32.1, golangci-lint 2.15.0, actionlint 1.7.12, shellcheck 0.12.0, GoReleaser 2.20.3, govulncheck 1.10.0, act 0.2.87, and VHS 0.12.1 (`activate_aggressive`, `NEXT_TELEMETRY_DISABLED=1`). Always run through `mise` rather than global Homebrew/pip tools.

| Task | Depends on | Runs |
| --- | --- | --- |
| `setup` | — | `go mod download`, `pnpm --dir docs install --frozen-lockfile` |
| `build` | — | `go build -trimpath -o bin/agore-skill ./cmd/agore-skill` |
| `vet` | — | `go vet ./...` |
| `test` | — | `go test ./...` |
| `test:race` | — | `go test -race ./...` |
| `cover` | — | `sh scripts/coverage.sh` (fails below 90.0%; `COVERAGE_MIN` / `COVERAGE_PROFILE`) |
| `lint` | — | `golangci-lint run ./...`, `actionlint`, `shellcheck scripts/*.sh`, `goreleaser check` |
| `security` | — | `govulncheck ./...` |
| `docs:install` | — | `pnpm --dir docs install --frozen-lockfile` |
| `docs:build` | — | `pnpm --dir docs build` |
| `docs:vhs` | — | Renders `docs/vhs/*.tape` into `docs/public/demos/` |
| `e2e` | — | `sh scripts/e2e.sh` |
| `ci` | `build`, `vet`, `test`, `test:race`, `cover` | CI-equivalent Go gate |
| `check` | `ci`, `lint`, `security`, `docs:build`, `e2e` | Full local PR gate |
| `ci:act` | — | `sh scripts/act-ci.sh` (Docker + act) |
| `release:act-dry-run` | — | `sh scripts/act-release-dry-run.sh` (GoReleaser snapshot via act) |

## Repository conventions & CI workflows

- **Branching & commits**: `go.mod` sets the language floor to `go 1.26.0`; the docs package is versioned independently in `docs/package.json`. PRs target `main`, with commit prefixes `feat:`, `fix:`, `docs:`, `test:`, `chore:` (Dependabot uses `chore(deps)` and `chore(ci)`).
- **Six GitHub Actions workflows** (all third-party Actions pinned to commit SHAs):

| Workflow | Triggers | Key permissions & jobs |
| --- | --- | --- |
| `ci.yml` | push/PR to `main`, `workflow_dispatch` | `contents: read`; fast gate with changed-path detection via `env:` (no inline `${{ github.* }}` in `run:`), vet/unit/build/lint and docs typecheck |
| `release-gate.yml` | PR to `release`, `workflow_dispatch` | Full gate: race+coverage, lint, security, e2e, docs build + site verification, Windows/macOS matrix; all checkouts use `persist-credentials: false` |
| `codeql.yml` | push/PR to `main`, Monday `03:24 UTC` | `timeout-minutes: 30`, `persist-credentials: false`; analyzes Go and `javascript-typescript` |
| `dependency-review.yml` | PR to `main` | `fail-on-severity: high`, posts summary comment |
| `release.yml` | `v*` tag push, `workflow_dispatch` (`dry_run` default `true`) | Top-level `contents: read`; separate read-only `dry-run`, `verify-tag` (tag push **and** `dry_run=false` dispatch must be an ancestor of `release`/`main`), and `publish` job with scoped `contents: write` + `id-token: write`; `timeout-minutes: 30` |
| `scorecard.yml` | Monday `04:40 UTC`, `workflow_dispatch` | Uploads `results.sarif` with `publish_results: true`; `persist-credentials: false` |

Trigger map: push/PR to `main` runs `ci.yml` (fast gate) plus `dependency-review.yml` on PRs and `codeql.yml` on push/PR; `scorecard.yml` runs Mondays 04:40 UTC; pushing a `v*` tag (never skill tags) or dispatching `dry_run=false` runs `verify-tag` then `publish` with cosign keyless signing, while a default `workflow_dispatch` runs only the read-only snapshot dry run.

## Docs site & VHS demos

The docs app under `docs/` runs **Next.js 16 (App Router, static `output: 'export'`) + Fumadocs + Tailwind CSS v4 + React 19**. `docs/content/docs/en/` and `docs/content/docs/zh/` stay structurally identical (same paths, headings, and verified facts) while written natively in each language.

```bash
pnpm --dir docs dev                # http://localhost:3000
pnpm --dir docs types:check        # next typegen && tsc --noEmit
pnpm --dir docs build              # static export + postbuild-export.mjs (.md twins)
node docs/scripts/verify-site.mjs  # validates sitemap, .md twins, canonicals, hreflang, links
```

Global MDX components registered in `docs/components/mdx.tsx` (usable without imports): `FileTree`, `Terminal`/`TerminalLine`, `CommandTabs`, `Mermaid`, `VhsDemo`, plus Fumadocs built-ins (`Callout`, `Card`/`Cards`, `Steps`/`Step`, `Tabs`/`Tab`, `TypeTable`).

### Re-rendering VHS recordings

Whenever CLI help text or output changes, re-render from the **repository root** (requires pinned VHS 0.12.1, `ttyd`, `ffmpeg`):

```bash
mise run build
mise run docs:vhs
```

Eight tapes live in `docs/vhs/` (`workflow-init`, `workflow-create`, `workflow-inspect`, `workflow-lint`, `workflow-release`, `help`, `create`, `lint-release`) and output into `docs/public/demos/` (`create.tape` outputs both GIF and MP4). Tape conventions:

- Rebuild an isolated `/tmp/agore-vhs-*` workspace inside `Hide` / `Show`; never leak home-directory paths.
- Set `export PATH="$PWD/bin:$PATH"`, `export PS1='$ '`, `Env COLORTERM "truecolor"`, `Env TERM "xterm-256color"`, and `Env NO_COLOR ""`.
- Use `Theme "Catppuccin Mocha"`, `Width 1280` with a per-tape `Height` sized to the recorded output (see `docs/vhs/README.md`), `FontSize 18`, `Framerate 24`, `TypingSpeed 20ms`, `CursorBlink false`.
- Keep GIFs under 6 MB (currently ~50–200 KB) and spot-check frames with `ffmpeg -ss 5 -i docs/public/demos/create.gif -vframes 1 /tmp/frame.png`.

## Dual-track releases

Two independent tag namespaces coexist:

| Namespace | Format | Pipeline |
| --- | --- | --- |
| **CLI binary** | `vX.Y.Z` (e.g. `v0.5.1`) | `.github/workflows/release.yml` + GoReleaser 2.20.3 |
| **Skills** | `<skill>/vX.Y.Z` (e.g. `diataxis/v1.2.0`) | `agore-skill release` |

### Cutting a CLI binary release

1. Verify `mise run check` is green on `main`, the working tree is clean, and rehearse with `mise run release:act-dry-run`.
2. Tag and push:

```bash
git tag vX.Y.Z
git push origin vX.Y.Z
```

3. `.goreleaser.yaml` runs `go mod verify`, compiles 12 static binaries for darwin/linux/windows × amd64/arm64 with `CGO_ENABLED=0`, `-trimpath`, and `-s -w -X main.version={{.Version}}`, packages them as `tar.gz` (`zip` for Windows), generates the SHA-256 `checksums.txt` and a changelog grouped by `feat:` / `fix:`, and finally signs keylessly via `cosign sign-blob` over OIDC (`id-token: write`), publishing the `.sig` / `.pem` files.

### Cutting a skill release

Rehearse with `agore-skill release --skill <skill> --snapshot --clean`, then tag `<skill>/vX.Y.Z`, push, and run `agore-skill release` (see the Release feature page at <https://skill.agore.dev/en/release>).

## OpenSSF security & Dependabot

- **OpenSSF Scorecard**: keep `publish_results: false` while the repository is private; flip it to `true` once public, re-run the workflow to generate the badge, and register at [bestpractices.dev](https://www.bestpractices.dev/).
- **Supply-chain hardening**: all third-party Actions are pinned to commit SHAs; GoReleaser artifacts are signed keylessly with cosign; the CI `security` job runs `govulncheck ./...` on the pinned Go toolchain to keep reachable standard-library findings at zero.
- **Dependabot (`.github/dependabot.yml`)**: weekly checks on Mondays, staggered (`06:00` / `06:15` / `06:30 UTC`) across `gomod` (repository root, label `go`), `npm` (`docs/`), and `github-actions`, up to 5 open PRs per ecosystem, with minor and patch updates grouped into a single PR.
- **Branch protection**: `main` requires PR review, up-to-date branches, and green `go`, `quality`, `lint`, `security`, and `docs` checks.
