# Architecture

Repository structure, the ten internal packages, `App` dependency injection, pure Charm v2 UI, lazy lint fixers, and why agore-skill is offline-first and deterministic.

`agore-skill` has one entry point (`cmd/agore-skill/main.go`) and ten strictly layered `internal/` packages. All side effects sit behind `cli.App`, keeping domain packages pure, offline-first, and reproducible. The UI is built on pure Charm v2 (`charm.land/lipgloss/v2`, `bubbles/v2`, `huh/v2`, `bubbletea/v2`) with no Charm v1 surfaces.

## Repository & package layout

```text
agore-skill
├── cmd/agore-skill            # entry point: fang.Execute over the command tree
│   ├── main.go
│   └── main_test.go
├── internal                   # ten packages of the CLI
│   ├── cli                    # five cobra commands + App dependency surface
│   ├── config                 # agore.yaml model, defaults, loader, validation
│   ├── workspace              # skill discovery and changed-file filtering
│   ├── git                    # git CLI adapter: diff, tags, clean tree, remote
│   ├── skill                  # SKILL.md/skill.md parser + embedded scaffold templates
│   ├── filefilter             # shared file funnel: dotfiles, dist/, .gitignore, skill.exclude
│   ├── inspect                # token estimation, L1/L2/L3 analysis, reachability, version badge
│   ├── lint                   # ten deterministic rules, Diagnostic, lazy fix.go auto-fix
│   ├── release                # tag parsing, bundling, changelog, GitHub & ClawHub publishers
│   └── ui                     # pure Charm v2 lipgloss theme and terminal renderers
├── docs                       # Fumadocs + native shadcn documentation site
├── scripts                    # coverage, e2e and act helper scripts
├── .github                    # workflows, act environment, dependabot, templates
├── mise.toml                  # pinned toolchain and task definitions
└── .goreleaser.yaml           # CLI binary release config
```

The docs site is a native shadcn setup (`docs/components.json` with the `base-nova` style) layered on Fumadocs, consuming the shared `docs/styles/agore-tokens.css` and Agore components from the `@agore` registry (`docs/components/agore/*`).

## Dependency direction & data flow

Dependencies flow strictly one way: `cli` orchestrates the domain packages and `ui`; no domain package imports `cli` or `ui`. `filefilter` is a leaf imported by both `inspect` and `release`, guaranteeing that what you inspect is what you publish. `internal/git` is the single adapter over the `git` binary, consumed by `workspace`, `inspect`, `release`, and `cli`.

```text
cmd/agore-skill
  └── cli  ── config / workspace / skill / inspect / lint / release / ui / git
       workspace ── skill / git
       release   ── skill / lint / filefilter / git
       inspect   ── skill / filefilter / git
       lint      ── skill

dependency direction is one-way: domain packages never import cli or ui
```

Tracing `agore-skill inspect --changed`:

1. **Dispatch (`internal/cli`)**: Cobra parses flags; any returned error is rendered as an `ERROR` banner via `charmbracelet/fang` with exit code `1`.
2. **Config (`internal/config`)**: loads `agore.yaml` or built-in defaults, tolerating unknown top-level domains; there is no legacy exclude alias.
3. **Discovery (`internal/workspace`)**: expands `skill.paths` to directories directly containing `SKILL.md` or `skill.md` (`SKILL.md` wins; root first, then sorted), and filters `--changed` via `App.Git.ChangedFiles` backed by `internal/git` (`git diff --name-only <base>...HEAD` + `git status --porcelain`).
4. **Parsing (`internal/skill`)**: selects the entry file (`SKILL.md` preferred over `skill.md`), splits frontmatter/body, extracts local references (`./` prefixes and trailing punctuation handled), and records unknown top-level frontmatter fields for `SPEC-001`.
5. **Analysis (`internal/inspect` + `internal/filefilter` + `internal/git`)**: filters files through the shared funnel, runs offline token estimation, performs cycle-safe BFS across `references/*.md`, detects binary files (NUL byte in first 512 bytes), and reads latest tag / unreleased commits from `internal/git`.
6. **Rendering (`internal/ui`)**: prints pure Charm v2 lipgloss panels or raw `--json`.

## Package responsibilities

| Package | Key files & ownership |
| --- | --- |
| `cmd/agore-skill` | `main.go` (builds `App`, executes via fang), `main_test.go` |
| `internal/cli` | `root.go` (`App`, `NewRootCmd`, target helpers), `init.go`, `create.go`, `inspect.go`, `lint.go`, `release.go`, `cli_test.go` |
| `internal/config` | `config.go` (`Config` model, default filling, loader, publisher validation), `config_test.go` |
| `internal/workspace` | `discover.go` (`Discover`, `Select`, `Target`, deterministic ordering, `ChangedFiles`), `discover_test.go` |
| `internal/git` | `git.go` (`ChangedFiles`, `DescribeTag`, `IsCleanTree`, `RemoteURL`, `SkillTagPointsAt`, `PreviousTag`, `ChangelogCommits`), `git_test.go` |
| `internal/skill` | `parser.go` (`Skill`, `Frontmatter`, reference extraction), `templates.go` + `templates/{minimal,progressive,scripted}/` (`go:embed` + `text/template` with safe `yaml` helper) |
| `internal/filefilter` | `filefilter.go` (shared funnel: dotfiles / `dist/` / `agore.yaml` → `.gitignore` → exclude globs) |
| `internal/inspect` | `analyzer.go` (`EstimateTokens`, `Analyze`/`AnalyzeWithOptions`, `Report`, `FileStat`, BFS reachability, binary detection, version badges) |
| `internal/lint` | `linter.go` (`Diagnostic`, ordered engine, cascade stop), `rules.go` (ten rules & exact templates), `fix.go` (lazy `FixFunc` repairs with `ApplyFixes` planning), `sarif.go` |
| `internal/release` | `tag.go` (`ParseReleaseTag`, `IsSemver`, `PreviousTag`, `ChangelogCommits`, `RepoSlug`), `bundle.go` (`BuildBundle`, zip/tar.gz/checksums/changelog, direct streaming file collection), `github.go`, `clawhub.go` |
| `internal/ui` | `theme.go` (pure Charm v2 lipgloss palette), `render.go` (`RenderReports`, `RenderLint`) |

## Testability & dependency injection (`cli.App`)

To keep command code from scattering `os.Getenv`, `exec.Command`, or direct terminal and network access, every effectful capability is concentrated into fields of the `App` struct in `internal/cli/root.go`:

| `App` field | Real effect replaced |
| --- | --- |
| `Out`, `Err` | stdout / stderr writers (`IsTTY` gates interactive forms) |
| `WorkDir` | working directory for config and target resolution |
| `Git` (`GitOps`) | `ChangedFiles`, `DescribeTag`, `WorkingTreeClean`, `RemoteURL`, `SkillTagPointsAt` over `internal/git` |
| `PromptInit`, `PromptCreate` | `huh` v2 interactive forms |
| `PublishGitHub` | GitHub REST publisher (`GITHUB_TOKEN`) |
| `PublishClawhub` | ClawHub direct streaming publisher (`CLAWHUB_TOKEN`) |

Production wires real implementations via `NewApp()`; `cli_test.go` only has to construct an `App` with fakes to run every happy path and error branch in milliseconds — no TTY, no network, no real Git repository — which is what sustains the 90.0%+ statement coverage gate.

## Deterministic & offline-first design

Every check and bundling output is a statement about the content itself — it should not drift with the machine, the clock, or the network:

- **Templates are compiled into the binary**: all three templates ship via `go:embed` in `internal/skill/templates/`, so `create` never fetches a template repo online.
- **Pure-arithmetic token estimation**: ASCII at 1/4, non-ASCII at 1.5 — exact model tokenizers are traded away for zero dependencies and absolute cross-machine consistency.
- **Fixed ordering and pinned timestamps**: discovery order is deterministic (root skill first, then lexicographic) and archive timestamps are locked to `1980-01-01 00:00:00 UTC` with permission bits preserved, so repeated bundling yields identical hashes.
- **A fixed rule set**: ten built-in pure-function rules instead of open third-party plugins keep `lint` output a function of the skill directory and `agore.yaml` alone.
- **A single network boundary**: apart from the online `github` / `clawhub` publishers in real (non-snapshot) mode, the CLI makes no network requests at all.

## Related

- How to extend commands and rules: [Extending commands & rules](./extending.md)
- Local testing and the coverage gate: [Dev setup](./dev-setup.md)
