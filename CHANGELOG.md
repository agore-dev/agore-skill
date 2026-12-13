# Changelog

All notable changes to `agore-skill` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Lint autofix (P0)**: `lint --fix` applies safe repairs and re-lints (at most three rounds, stopping on repeated hashes); `lint --fix-dry-run` prints a deterministic unified diff without writing. Diagnostics gain optional `line`, `column`, `fixable` and `fix` fields (`description`, `edits`) while diagnostics without a repair keep their historical JSON shape. Three repairs ship: `SPEC-001` renames a lone top-level `allowed_tools` to `allowed-tools`, `SPEC-002` lowercases `name` when the result equals the directory base name, and `SEC-002` adds execute bits to a script that already has a shebang. Writes are atomic, refuse symlinks and read-only files, validate `expected` bytes and overlapping ranges, and never cross a skill directory. `release` still never fixes; it appends a `lint --fix` hint when the gate finds a fixable error.
- **GitHub SARIF integration**: `lint --sarif` prints a SARIF 2.1.0 log with one `agore-skill` run — all ten rules declared in `tool.driver.rules` with `helpUri` links to the docs, and one result per diagnostic with `error`/`warning` levels and workspace-root-relative file URIs. The flag is mutually exclusive with `--json` and keeps the existing exit codes, so a CI job can gate on lint and upload results to GitHub code scanning with `github/codeql-action/upload-sarif` in an `if: always()` step.
- **`clawhub` release publisher**: `release` can now publish the bundled skill to ClawHub, the public OpenClaw skill registry, over pure HTTPS. Opt in with `- type: clawhub` under `skill.release.publishers`, with an optional `slug` key to override the registry skill slug. The publisher extracts the bundle zip into a temporary directory and posts it as multipart form data to `POST /api/v1/skills`, authenticated with `CLAWHUB_TOKEN` (direct publishes capped at 4MB). The release tag's leading `v` is stripped and the bundle changelog is forwarded as the version notes. The step runs after and independently of the `github` publisher and never in `--snapshot` mode. In the same refactor the `github` publisher dropped its `gh` CLI path and now always uses the GitHub REST API with `GITHUB_TOKEN`.
- Docs terminal demos are now recorded as one master tape per workflow and split per command: `docs/vhs/workflow.tape` covers `init → create → inspect → lint → release`, and `docs/vhs/split.py` cuts it at `# @segment` markers into per-command clips (each re-runs prior commands hidden, so every clip starts clean). The first-skill tutorial embeds the matching clip at every command step; the interactive create-form demo moved to the scaffold-templates how-to, and `inspect.tape` was retired. Recordings are stored per consumption site (GIF for docs pages, MP4 only for the landing-page `<video>` demo), not per format.

### Changed

- Docs site ships a Cloudflare Pages `_redirects`: the bare root redirects to `/en`, while the language chooser at `/` remains as a fallback off Cloudflare.

### Changed

- Docs homepage hero adopts the ecosystem live-terminal theme: a giant wordmark anchored left and a looping CSS terminal panel that replays `agore-skill lint --strict` with real rule IDs, replacing the static first screen.
- Docs homepage hero goes full-bleed, the navbar unifies to 用户文档 / 贡献者文档 / 生态 with a rich ecosystem dropdown (per-project accents), the brand lockup renders as inline SVG + text instead of images, and the footer converges to a single simple row.
- Docs landing page keeps the hero as an always-dark brand-night band while sections below follow the site theme in both light and dark modes, with hairline dividers, accent eyebrow labels, serif display numerals and theme-aware cards.

## [0.2.0] - 2026-12-06

Phase 2 closes the MVP loop: the CLI now reports its release version and shell completions, every command shares one file-filtering funnel, progressive disclosure is followed transitively, and version state is visible in `inspect`.

### Added

- **Version and completions (M1)**: `fang` now enables `--version` and shell completion generation, and GoReleaser injects `main.version` through `-s -w -X main.version={{.Version}}`. Local builds continue to report `dev`.
- **Transitive references (M4)**: `inspect` walks the `references/*.md` graph breadth first, resolves relative links against the referencing file, protects against cycles and reports broken reachable references. References with a `./` prefix or trailing sentence punctuation (`references/guide.md.`, ``./scripts/run.sh``) are extracted correctly.
- **Binary asset handling (M4)**: files containing a NUL byte in the first 512 bytes are marked `binary`, report zero tokens and lines, and are skipped by `SEC-001`; the L3 tree renders them as `(N B, binary)`.
- **Frontmatter strictness (M5)**: unknown top-level frontmatter keys such as `allowed_tools` are collected deterministically and fail `SPEC-001` with the agentskills.io allow-list in the message.
- **Version SSOT in reports (M6)**: `inspect` adds `latest_version` and `unreleased_commits` from git tags and `git log <tag>..HEAD`, and the report title shows `[unreleased]`, `[vX.Y.Z]` or `[vX.Y.Z · +N unreleased]`.
- **Full lifecycle `init` (M7)**: `init` detects root-only and `skills/*` layouts, ensures `.gitignore` contains `dist/`, and generates `.github/workflows/agore-skill.yml` for verify and tag-driven release jobs. `--no-ci` skips the workflow; an existing workflow is preserved unless `--force` is passed.
- **Working-tree awareness (M8)**: `--changed` merges `git diff <base>...HEAD` with uncommitted, staged, unstaged, untracked and renamed paths from `git status --porcelain`.
- **CI and multi-tag release detection (M8)**: `release` recognizes `GITHUB_REF_TYPE=tag` / `GITHUB_REF_NAME`, prefers a `<skill>/v*` tag pointing at `HEAD`, and falls back to the first SemVer tag from `git tag --points-at HEAD` before `git describe --exact-match`.

### Changed

- **Promoted `skill.exclude` (M2)**: the exclusion list now lives at `skill.exclude` and drives `inspect`, `lint` and `release`. The legacy `skill.release.exclude` key is still read for compatibility; `EffectiveExclude()` merges both lists and removes duplicates.
- **Unified file funnel (M3)**: `inspect` and `release` skip dotfiles and dot-directories, the workspace-root `dist/`, `agore.yaml`, and paths matched by the workspace-root and skill-directory `.gitignore` files before applying the configured exclude globs.
- `inspect.Analyze` keeps its zero-argument form for compatibility and delegates to `AnalyzeWithOptions`; the CLI and release bundle pass the resolved workspace root and effective exclusions.

### Fixed

- The default exclusion patterns moved to `Skill.Exclude`, so a legacy configuration with only `skill.release.exclude` keeps working without losing its patterns.
- `release` resolves multiple tags on the same commit deterministically instead of relying only on `git describe`.

## [0.1.0] - 2026-12-05

This is the initial implementation baseline. The repository has not been tagged or published yet; this entry records the code and documentation that the first release will ship.

### Added

- **Six-command skill SDLC CLI** (`agore-skill`): `init`, `create`, `inspect`, `lint`, `eval` and `release`, built on Cobra and the Charm stack (`fang`, `huh`, `lipgloss` table/tree, `bubbles` progress).
- **`--version`** reports the build version, injected through `-X main.version` at release time; local builds report `dev`.
- **`init`** generates a formatted `agore.yaml` from the current directory name and the `origin` git remote, with an interactive `huh` form or `--yes` for non-interactive use. An existing file is only replaced with `--force`.
- **`create`** scaffolds skills from three embedded templates: `minimal` (SKILL.md only), `progressive` (SKILL.md plus `references/guide.md`) and `scripted` (both plus `scripts/run.sh`, written `0755` with a `#!/usr/bin/env sh` shebang). With a conforming description, all three lint with zero errors and zero warnings. `--dir` overrides the output parent directory.
- **`inspect`** reports the L1 metadata budget, the L2 body budget and the L3 progressive-disclosure tree. It renders budget progress bars, per-file token counts, `[ORPHAN]` markers for unreferenced attachments and `[MISSING]` markers for dead references. Supports `--changed` git-delta filtering and `--json` output of `[]inspect.Report`.
- **`lint`** runs ten deterministic, fully offline rules with fixed IDs, severities and messages: `SPEC-001`, `SPEC-002`, `SPEC-003`, `LAYOUT-001`, `TRIG-001`, `CTX-001`, `CTX-002`, `CTX-003`, `SEC-001` and `SEC-002`. Supports per-rule `ignore`, `--strict`, `--changed`, `--json` and the documented exit codes.
- **`eval`** transparently passes arguments, stdin, stdout and stderr to a separately distributed `agore-eval` binary when it is on `PATH`, and prints a friendly notice with exit code 0 when it is not.
- **`release`** implements independent, tag-driven skill versioning. It parses `<skill>/vX.Y.Z` tags, and plain `vX.Y.Z` only when the workspace contains exactly one skill. It lints before bundling and aborts on any Error.
- Release bundles contain a `.zip`, a `.tar.gz`, a SHA-256 `checksums.txt` and a path-scoped `_CHANGELOG.md` with a `skills.sh` install block. Archives use a `<skill-name>/` top-level directory, honor `skill.release.exclude` globs and preserve script modes.
- The GitHub publisher uses an authenticated `gh` CLI when available and otherwise the GitHub REST API with `GITHUB_TOKEN`.
- `release --snapshot` produces a local `v0.0.0-snapshot` bundle without requiring a git tag or a clean working tree and without calling the GitHub publisher. `--clean` removes `dist/` before bundling. No command rewrites `SKILL.md`.
- **Zero-config operation**: `skill.paths` defaults to `.` and `skills/*`, there is no `mode` field, and `inspect` and `lint` run without an `agore.yaml`. Unknown top-level config domains (for example a future `eval:`) are tolerated.
- **Deterministic offline token estimator** for mixed Latin/CJK text: four ASCII bytes per token, 1.5 tokens per non-ASCII rune, minimum one token for non-empty text.
- **Bilingual documentation site v2** with 65 pages per locale (English `/en`, Chinese `/zh`, 130 pages total), organized for two audiences (User and Contributor) across the four Diátaxis quadrants (tutorials, how-to guides, reference and explanation). It contains 13 Mermaid diagrams per locale, four VHS-recorded terminal demos (GIF and MP4), and builds 403 static pages. The site also provides `llms.txt`, `llms-full.txt`, per-page OpenGraph images and a search API.
- **Engineering and CI**: `mise.toml` pins the Go, Node, pnpm and tooling versions and defines the local `ci`, `lint`, `security`, `e2e`, `docs:build`, `docs:vhs`, `ci:act`, `release:act-dry-run` and `check` tasks.
- GitHub Actions run the Go build/test matrix on ubuntu, macos and windows, plus race detection, a coverage gate, lint, `govulncheck`, docs build, CodeQL for Go and javascript-typescript, OpenSSF Scorecard, dependency review, and a GoReleaser/cosign release workflow.
- A local `act` setup (`scripts/act-*.sh`, `.github/act/`) runs CI and release dry runs without writing to GitHub. Dependabot covers `gomod`, docs `npm` and `github-actions`.
- **Bilingual README and brand lockup**: the README is titled "Agore SKILL" with a centered header, a language switcher and theme-aware `<picture>` artwork (`docs/public/brand/agore-skill-light.svg` / `agore-skill-dark.svg`, a lockup of the Agore logo and the word SKILL built from the Agore brand artwork), plus a structure-mirrored Simplified Chinese translation in `README.zh.md` with `/zh` docs links.
- **Community and policy files**: `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `SECURITY-INSIGHTS.yml`, `CODE_OF_CONDUCT.md` (Contributor Covenant 2.1), `SUPPORT.md`, `GOVERNANCE.md`, `OPENSSF.md`, issue templates, a pull-request template and `CODEOWNERS`.
- **Apache-2.0 license**.

### Changed

- Documentation was restructured into the v2 bilingual information architecture, with structurally mirrored English and Chinese navigation and shared MDX components (`FileTree`, `Terminal`, `CommandTabs`, `Mermaid`, `VhsDemo`).
- The docs site builds as a Next.js static export (`output: 'export'`) into `docs/out/`, deployable to Cloudflare Pages with no server runtime. Search is fully client-side: the `/api/search` route is pre-rendered at build time (`staticGET`) and queried in the browser via Fumadocs' static client. The `proxy.ts` middleware and runtime `rewrites()` were removed (unsupported in a static export); the LLM-friendly markdown URLs (`/en/docs/**.md`, `/zh/docs/**.md`) are reproduced as static files by a postbuild step, while Accept-header markdown negotiation (serving markdown for extensionless URLs) is dropped.
- CLI releases are triggered by `v*` tags while skill releases use `<skill>/vX.Y.Z`, so the two version namespaces remain independent.
- Release execution is deterministic: bundle entries are sorted and archive timestamps are pinned, so repeated bundles of unchanged inputs are reproducible.

### Fixed

- CRLF `SKILL.md` files are normalized before frontmatter parsing, so Windows-style line endings parse the same way as LF files.
- Generated scripts keep their executable bit even under a restrictive umask by applying an explicit `chmod` after writing.
- `--changed` discovery returns a descriptive error instead of failing opaquely when the configured base or `HEAD` cannot be resolved.
- The release lint gate runs before any archive is written, so a skill with blocking diagnostics cannot leave partial bundle artifacts.
- Inspect and lint tolerate a missing `agore.yaml` and still apply the built-in defaults.
- The `mise run build` task quotes its ldflags value, so the version-injected build also works under PowerShell on Windows.
- The CodeQL and Scorecard jobs wait for public visibility instead of failing on a private repository, where code scanning and Scorecard data are unavailable.

### Security

- The module floor is **Go 1.25** rather than 1.24: Go 1.24 is end-of-life and the security-patched `golang.org/x/text` release requires the newer language version. `mise.toml` pins the build toolchain to a patched Go 1.26 release, and `govulncheck ./...` reports no vulnerabilities.
- `SEC-001` detects hardcoded credentials and local absolute paths, and `SEC-002` requires executable scripts under `scripts/` to carry both the executable bit and a shebang.
- GitHub Actions are pinned to full commit SHAs, workflow permissions are least-privilege, the release, dependency-review and Scorecard checkouts use `persist-credentials: false`, CLI release checksums are signed with keyless cosign, and Scorecard runs with `publish_results: false`.
- Dependabot and dependency review continuously surface vulnerable dependency changes, and `SECURITY.md` / `SECURITY-INSIGHTS.yml` document private vulnerability reporting.
