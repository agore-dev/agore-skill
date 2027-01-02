# Changelog

All notable changes to `agore-skill` are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **ClawHub organization publishing**: `skill.release.publishers[].owner` is a new optional field on the `clawhub` publisher. Surrounding whitespace and an optional leading `@` are stripped (`@agore-dev` → `agore-dev`), and the normalized handle must match `^[A-Za-z0-9][A-Za-z0-9_-]*$` (1..64 characters). When set, the ClawHub `POST /api/v1/skills` payload includes `"ownerHandle"` to publish into that organization's namespace; when omitted, `ownerHandle` is not sent and publishing stays on the token owner's personal account. Configuring `owner` on the `github` publisher fails validation.
- **Per-skill lint overrides**: `skill.lint.overrides` in `agore.yaml` accepts overrides keyed by Skill name or workspace-relative path. Non-zero budget fields override only the selected Skill, `ignore` entries append to the global ignore list, and optional `strict` overrides warning blocking for that Skill in `lint` and `release`. Configs without `overrides` keep the previous behavior unchanged.
- **Modern secret detection and placeholder filtering**: `SEC-001` now detects OpenAI `sk-proj-` / `sk-svcacct-` / `sk-admin-`, Anthropic `sk-ant-`, and GitHub Fine-grained `github_pat_` credentials in addition to its existing patterns, while skipping common placeholders and repeated-character fixture values.

### Changed (clean-break refactor)

- **Unified installation action**: removed the unreleased standalone Node 24 `agore-skill` GitHub Action (`action.yml` and `action/`), its CI/release-gate jobs, mise tasks, Dependabot entry, and docs references. The `agore-skill init` workflow template, README/docs examples, and generated CI now use `agore-dev/setup-agore@v0` with `plugins: skill` and invoke `agore skill inspect` / `agore skill lint` / `agore skill release`.
- **Five-command SDLC surface**: the top-level CLI is now exactly `init`, `create`, `inspect`, `lint` and `release`. The `eval` command, `ui.EvalHint` and the generated workflow's evaluation step were removed; evaluation is provided by the standalone `agore-eval` CLI. The CLI uses the pure Charmbracelet v2 stack (`charm.land/lipgloss/v2`, `charm.land/bubbles/v2`, `charm.land/huh/v2`, `github.com/charmbracelet/fang`) with a unified `--no-color` flag and automatic plain-text output for non-TTY stdout and `NO_COLOR`.
- **Clear SDLC invariants**: Git tags remain the single version source of truth and `release` never rewrites `SKILL.md` to bump a version. `lint --fix` / `--fix-dry-run` is the first-class, lazy, deterministic repair path.
- **Simplified `agore.yaml`**: removed the fake `type: bundle` publisher (bundling is always a fixed release phase) and the pre-1.0 `skill.release.exclude` compatibility field. `publishers` now lists only `github` and `clawhub`, defaults to `[github]`, and `release --snapshot` works without an `agore.yaml`.
- **Lazy atomic autofix**: rewrote fix handling around optional per-rule `Fix` hooks in the lint registry. Normal `lint` never re-reads `SKILL.md` or computes patches. Frontmatter/body isolation preserves comments and body bytes exactly, all changed `SKILL.md` files are re-parsed before writing, and same-file patches are merged into one atomic write with symlink/path-escape refusal. `--fix-dry-run` prints a concise line-level unified diff and returns `ErrFixDiff` without writing. JSON diagnostics no longer carry eager `fixable`/`fix` payloads and now carry `skill_dir`.
- **Release slimmed and hardened**: GitHub assets are uploaded as raw binary streams (`application/octet-stream`, exact `Content-Length`, never multipart); ClawHub streams the filtered skill directory directly without zip extraction (eliminating Zip Slip); `--clean` runs only after tag/clean-tree checks and the lint gate pass; strict lint warnings now block the bundle; release shared archive traversal/writers and version/tag queries now live in `internal/git`.
- **Shared core slimmed**: added `internal/git` unifying `LatestTag`, `PreviousTag` (including single-skill plain `v*` tags), `ChangedFiles` (with `origin/<base>` fallback), `IsCleanTree`, `DescribeTag` and remotes; exported `skill.NormalizeRef` and switched the parser to a single `yaml.Node` parse; precompiled all file-filter regexps; inspect now skips binary tokenization and caches file content for `SEC-001`; config loads directly over defaults; CLI `App` dependencies were reduced to narrow `Git`/prompt/publisher seams and test mocks.
- **Lint/SARIF correctness fixes**: SARIF 2.1.0 now emits the required `message` field (never `msg`), `ruleIndex`, sorted rules, `columnKind: utf16CodeUnits`, relative POSIX URIs built from `Diagnostic.SkillDir`, 1-based regions and `partialFingerprints`. `LAYOUT-001` accepts depth <= 2 (`<name>` and `skills/<name>`); `SPEC-003`/`TRIG-001` count UTF-8 runes, trigger matching uses word boundaries, and SPEC-003 reports the actual over-limit field length.
- **Docs and workflow**: generated CI uses `--changed` on pull requests and full `inspect` + `lint --strict` on pushes to `workspace.base`, substitutes the configured base branch, pins action SHAs, and drops the eval step. README, bilingual docs content and config/reference examples now describe the five commands, separate `agore-eval`, git-tag SSOT, lazy autofix and direct ClawHub upload.

### Fixed

- **SARIF rule help URI**: `sarifRuleHelpURI` now points to `https://skill.agore.dev/en/docs/reference/lint-rules` instead of the removed `/docs/user/reference/...` path.
- **Root-skill change filtering**: `FilterChanged` treats `README.zh-CN.md` like `README.md` and `README.zh.md`, so editing the Chinese README no longer triggers root-skill CI work.


### Security hardening (v0.5.0)

- **H-01 git argument injection**: unified ref/tag/pattern validation rejects empty, `-`-prefixed, whitespace, control, and invalid revision characters; `ChangedFiles` passes `--` after the revision, tag lookups place options before `--` and patterns after it, and `ChangelogCommits` validates previous/current tags.
- **H-02 workspace path traversal and symlink escape**: `workspace.expand` rejects absolute paths and `..` segments, rejects symlinked glob matches, and verifies canonical paths stay inside the canonical root; `Select` applies the same root boundary and symlink checks. `skill.FindEntryFile` / `Load` use `os.OpenRoot` + regular-file checks and never load a symlinked `SKILL.md`.
- **H-03 secret redaction**: `SEC-001` now redacts every match before it reaches terminal, JSON, SARIF, or the release lint gate (`sk-proj-****`, `ghp_****`, `AKIA****`, `/Users/<redacted>`, `C:\Users\<redacted>`), so plaintext keys and local usernames never leak.
- **H-04 credential stripping and repo slug validation**: `git.RemoteURL`, `init`, `release`, and `RepoSlug` strip embedded `user:token@` credentials; `RepoSlug` and `GitHubPublisher.Publish` require `owner/repo` matching `^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$` without `..`.
- **H-05 generated workflow hardening**: the embedded workflow uses top-level `permissions: contents: read` with `contents: write` only on the `release` job, pins `agore-dev/setup-agore` to commit `73c087a316e80061d7a7ab9124117105a34bf3ff` (`v0.1.0`), sets `persist-credentials: false` on both checkouts, and adds `timeout-minutes: 15`. `init` validates `workspace.base` as a safe git branch name to prevent YAML injection.
- **H-06 publisher HTTP trust boundary**: GitHub and ClawHub publishers create dedicated `*http.Client` instances with a 60-second timeout, independent `http.Transport`, and `CheckRedirect` that refuses redirects. Non-test endpoints must be `https://`, and GitHub asset uploads must target `https://uploads.github.com` (default API) or the same host as `APIBase`.
- **Medium/Low hardening**: repository workflows now use least privilege (`release.yml` split into read-only `dry-run`, `verify-tag`, and scoped `publish`; `codeql.yml` runs on push/PR with `persist-credentials: false`; `ci.yml` passes `github.*` values via `env:`), Dependabot runs weekly with 5 PRs per ecosystem. Non-snapshot releases verify `<tag>^{commit}` == `HEAD`; `*_CHANGELOG.md` is included in `*_checksums.txt`; one collected file list feeds the lint gate, archives, and ClawHub upload. Atomic writes use a shared temp+Sync+Chmod+Rename helper; `SEC-002` rewrites files through a temp file to break hard links; archive temp files are cleaned on error and `zf.Close()`/`tf.Close()` errors are checked. Reads are bounded (1 MiB config, 2 MiB `SKILL.md`, 10 MiB per L3 file, 64 MiB per skill) and binary detection samples only the first 512 bytes. `git` runs with a 30-second context timeout, bounded buffers, and a sanitized environment. `ui.SanitizeText` strips ESC/control sequences; changelogs reject newline/backtick fields and sanitize commit subjects. Glob errors are surfaced, `dir/**` prunes during `WalkDir`, nested `.gitignore` and `!` negations are supported, and root ignore rules are cached across skills. `docs/public/_headers` adds baseline security headers.

### Fixed

- **`lint` parse-blocked cascade**: only frontmatter-dependent rules (`SPEC-002`, `SPEC-003`, `TRIG-001`, `CTX-001`) are skipped when frontmatter is missing/unparsable; `SEC-001`, `SEC-002`, `LAYOUT-001`, `CTX-002`, and `CTX-003` still run.
- **`lint` swallowed analyzer errors**: `inspect.AnalyzeWithOptions` failures are returned instead of being silently ignored.
- **`inspect` per-skill budgets**: rendered bars now resolve `skill.lint.overrides` per skill.
- **Publisher order**: `release` executes publishers strictly in `skill.release.publishers` declaration order.
- **Performance**: `inspect.Options.SkipVersion` avoids `git` version lookups in `lint` and the release lint gate; `FilterChanged` cleans paths once; `lint --fix` re-lints only modified skills; `SEC-001` tracks line numbers with a cursor; `ParseContent` stores field line numbers from the YAML node; ClawHub's 4 MiB guard includes multipart overhead and drains its writer goroutine on error paths.
- **State cleanup**: `cli.Version`/`LookupEnv` moved onto `App`, UI color/bar state moved into `ui.Renderer`, `ToSARIF` returns isolated rule copies, and `inspect`/`release` use injectable git interfaces instead of bypassing `App.Git`.

### Breaking changes and migration (v0.5.0, rolling minor Beta)

| Surface | Before | v0.5.0 |
| --- | --- | --- |
| `inspect` output | `--json` | `--format text\|json` (default `text`) |
| `lint` output | `--json` / `--sarif` (mutually exclusive) | `--format text\|json\|sarif` (default `text`) |
| `lint --format json` severity | `"Error"` / `"Warning"` | lowercase `"error"` / `"warning"` |
| `lint --format json` skill field | `"skill"` | `"skill_name"` (matches `inspect --format json`) |
| `lint --strict=false` | ignored when config had `strict: true` | explicitly overrides config `strict: true` |
| `release --tag` + `--snapshot` / `--skill` | ambiguous / unchecked | mutually exclusive / rejected conflict |
| `agore.yaml` nested typos / `skill.release.exclude` | silently ignored | strict `KnownFields(true)` error for owned subtrees; unknown top-level siblings such as `eval:` still allowed and preserved by `init --force` |
| `agore.yaml` validation | first error only / `ignore` unknown IDs ignored | aggregated errors; only 10 known lint rule IDs accepted; negative budgets, duplicate publishers, `github`+`slug`, invalid `workspace.base` and invalid `skill.exclude` globs rejected |
| `agore.yaml` overrides budgets | zero values could serialize | separate `BudgetOverride` (`*int` + `omitempty`) |
| Skill names | lint allowed Unicode; `create`/`release` used ASCII regex | single `skill.ValidateName` lowercase ASCII kebab-case rule everywhere; `SPEC-002` reports all naming errors |
| `SEC-001` output | full match printed | secrets/local paths redacted |
| Release tag check | tag could point elsewhere | non-snapshot requires tag commit == `HEAD` |
| Checksums | zip + tar.gz | zip + tar.gz + `_CHANGELOG.md` |
| `.gitignore` negation / nested files | ignored | supported (last match wins); nested `.gitignore` loaded during traversal |
| Publisher ordering | hard-coded GitHub then ClawHub | declaration order in `skill.release.publishers` |
| `agore-skill init` workflow | `contents: write` globally, `setup-agore@v0`, credentials persisted | read-only default, release-scoped write, SHA-pinned action, `persist-credentials: false`, 15-minute timeouts |
| `docs` Beta policy | pre-1.0 mixed signals | rolling `v0.x` minor releases until `v1.0`; breaking changes documented here with migration table |

### Migration guide to `v0.5.0`

1. Replace `inspect --json` with `inspect --format json` and `lint --json`/`--sarif` with `lint --format json`/`--format sarif` in scripts and CI.
2. Update JSON consumers: read `severity` as lowercase and use `skill_name` instead of `skill`.
3. Remove `skill.release.exclude` if present; keep exclusions in `skill.exclude`. Fix any typo'd keys under `version`, `project`, `workspace`, or `skill`.
4. Move any `slug` off a `type: github` publisher (only ClawHub uses `slug`), remove duplicate publisher types, and keep at most the 10 valid lint rule IDs in `ignore` lists.
5. Rename any non-ASCII or non-ASCII-kebab skill names to lowercase ASCII kebab-case (`^[a-z0-9]+(-[a-z0-9]+)*$`, ≤64 chars).
6. Re-run `agore-skill init --force` in repositories to regenerate the hardened workflow; unknown top-level domains such as `eval:` are preserved.
7. If you rely on snapshot changelogs, note they now list commits touching the skill path on `HEAD`; release tags must point at `HEAD`.

## [0.4.0] - 2026-12-29

### Added

- **Unified setup action and per-skill lint overrides**: `agore-skill init` generates a workflow using `agore-dev/setup-agore` with `plugins: skill`; `skill.lint.overrides` supports per-skill `strict`, `ignore`, and budget overrides keyed by name or relative path, applied consistently by `inspect`, `lint`, and `release`.
- **BRAND refreshed static docs**: warm paper-ink redesign, feature pages, slim `/docs`, and unified `@agore` registry lockup.

### Changed

- Docs site navigation, bilingual feature pages, VHS recordings, and accessibility refinements.
- Repository contribution language policy added to `AGENTS.md`; English docs aligned with the Chinese source.

### Fixed

- Root-skill changed filtering and Windows-aware script mode handling; generated workflows keep the configured base branch.

## [0.3.0] - 2026-12-17

### Added

- **Lint autofix and SARIF**: `lint --fix` / `--fix-dry-run` with lazy per-rule fix hooks, `lint --sarif` for GitHub code scanning, and strict exit-code behavior.
- **HTTP publishers**: GitHub Releases and optional ClawHub direct directory upload both use pure HTTPS APIs with `GITHUB_TOKEN` / `CLAWHUB_TOKEN`; `release --snapshot` works zero-config.
- **Flattened bilingual docs**: redesigned feature pages and docs site, refreshed brand lockup, and updated VHS demos.

### Changed

- Removed the top-level `eval` command; evaluation lives in `agore-eval`.
- Reworked CI to split the fast gate from release-branch validation and added a Homebrew cask/winget-compatible GoReleaser setup.
- Hardened GitHub Actions permissions and checkout credential handling; fixed release tag validation.

### Fixed

- Skill validation aligned with skills-ref, frontmatter reference extraction handles `./` prefixes and trailing punctuation, CRLF/BOM files parse consistently, and the release lint gate runs before writing archives.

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
