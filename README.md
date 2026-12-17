<div align="center">

<a href="https://skill.agore.dev/en">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.svg" />
    <source media="(prefers-color-scheme: light)" srcset=".github/assets/banner-light.svg" />
    <img alt="agore-skill — Ship Agent Skills like software" src=".github/assets/banner-dark.svg" width="100%" />
  </picture>
</a>

<br />

**English** | [简体中文](README.zh-CN.md)

<br />

[![CI](https://img.shields.io/github/actions/workflow/status/agore-dev/agore-skill/ci.yml?branch=main&style=flat-square&logo=githubactions&logoColor=white&label=CI)](https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/agore-dev/agore-skill?style=flat-square&logo=github&label=Release&color=0B6B4B)](https://github.com/agore-dev/agore-skill/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/agore-dev/agore-skill?style=flat-square&logo=go&logoColor=white&label=Go&color=007D9C)](go.mod)
[![Platforms](https://img.shields.io/badge/Platforms-macOS%20%7C%20Linux%20%7C%20Windows-152D4F?style=flat-square&logo=linux&logoColor=white)](.goreleaser.yaml)
[![License](https://img.shields.io/github/license/agore-dev/agore-skill?style=flat-square&color=5146B8)](LICENSE)

[![Docs](https://img.shields.io/badge/Docs-skill.agore.dev-0B6B4B?style=flat-square&logo=readthedocs&logoColor=white)](https://skill.agore.dev/en/docs)
[![Stars](https://img.shields.io/github/stars/agore-dev/agore-skill?style=flat-square&logo=github&color=D97706)](https://github.com/agore-dev/agore-skill)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-0B6B4B?style=flat-square&logo=github&logoColor=white)](CONTRIBUTING.md)
[![AAIF AgentSkills Spec](https://img.shields.io/badge/Spec-AAIF%20AgentSkills-5146B8?style=flat-square)](https://agentskills.io)
[![X @yufeiminds](https://img.shields.io/badge/X-@yufeiminds-111318?style=flat-square&logo=x&logoColor=white)](https://x.com/yufeiminds)

<p><strong>Ship Agent Skills like software — deterministic, offline, tag-versioned.</strong></p>

[Documentation](https://skill.agore.dev/en/docs) · [Quick Start](https://skill.agore.dev/en/docs/quickstart) · [Demo](#demo) · [CLI Reference](https://skill.agore.dev/en/docs/reference/cli) · [X @yufeiminds](https://x.com/yufeiminds)

</div>

---

## Overview

**`agore-skill`** is the production-side SDLC CLI for the Agentic AI Foundation (AAIF) [AgentSkills specification](https://agentskills.io). It unifies repository initialization, skill scaffolding, L1/L2/L3 context inspection, static linting with atomic autofix, and reproducible tag-based releasing in a single fast Go binary.

It stays strictly orthogonal to consumption installers such as `npx skills` (skills.sh) — those install skills, while `agore-skill` authors, validates, and ships them under two core invariants:

- **Git tags are the single source of truth for versions.** Skills are versioned via `<skill>/vX.Y.Z` (or `vX.Y.Z` in single-skill repos); `release` never mutates `SKILL.md`.
- **What you inspect is what you publish.** `inspect`, `lint`, and `release` share one offline, deterministic file funnel, and `lint --fix` atomically repairs safe frontmatter and permission issues.

## Demo

<div align="center">
  <img src="docs/public/demos/workflow-inspect.gif" alt="agore-skill inspect: L1/L2/L3 context footprint panel" width="100%" />
  <p><em><code>agore-skill inspect</code> — L1 metadata budget, L2 body budget, and the L3 progressive-disclosure tree with per-file token counts.</em></p>
</div>

<details>
<summary><strong>More recordings:</strong> interactive <code>create</code> form &amp; <code>lint --strict</code> + snapshot <code>release</code></summary>

<br />

<div align="center">
  <img src="docs/public/demos/create.gif" alt="agore-skill create interactive TUI scaffolding" width="100%" />
  <p><em><code>agore-skill create</code> — interactive TUI scaffolding for <code>minimal</code>, <code>progressive</code>, and <code>scripted</code> templates.</em></p>
  <br />
  <img src="docs/public/demos/lint-release.gif" alt="agore-skill lint --strict and release --snapshot" width="100%" />
  <p><em><code>agore-skill lint --strict</code> &amp; <code>release --snapshot</code> — static gate, reproducible archives, SHA-256 checksums, and changelog.</em></p>
</div>

</details>

> Explore all per-command VHS recordings and guides on [skill.agore.dev](https://skill.agore.dev/en).

## Key Features

- **AAIF AgentSkills specification compatible**: enforces the official [AAIF AgentSkills](https://agentskills.io) standard (`SKILL.md` entrypoints, allowed frontmatter schema `name` / `description` / `license` / `compatibility` / `allowed-tools` / `metadata`, NFKC name validation, and progressive-disclosure layout) so skills stay portable across compliant AI agents.
- **5-command SDLC**: `init`, `create`, `inspect`, `lint`, and `release` cover authoring through publishing (evaluation lives in the standalone [`agore-eval`](https://github.com/agore-dev/agore-eval) CLI).
- **L1 / L2 / L3 context budgets**: offline token estimation across metadata, `SKILL.md` body, and `references/` · `scripts/` · `assets/`, flagging broken links and orphan files.
- **10 deterministic lint rules + atomic `--fix`**: static checks (`SPEC-001` … `SEC-002`) with `--strict`, `--json`, GitHub Code Scanning SARIF 2.1.0 (`--sarif`), and `--fix-dry-run`.
- **Independent tag versioning**: monorepo-native `<skill>/vX.Y.Z` tags alongside single-skill `vX.Y.Z` tags, with zero bump commits.
- **Reproducible release bundles**: deterministic `.zip` and `.tar.gz` archives, SHA-256 checksums, path-level changelogs, zero-config `--snapshot` dry runs, and GitHub Releases / ClawHub publishers.

## Documentation & Community

Visit **[skill.agore.dev](https://skill.agore.dev/en)** for installation instructions, the 5-minute Quickstart, and complete documentation:

| Resource | Description |
| --- | --- |
| [Quickstart](https://skill.agore.dev/en/docs/quickstart) | Install the CLI and ship your first snapshot bundle in five minutes |
| [CLI Reference](https://skill.agore.dev/en/docs/reference/cli) | All five commands, flags, defaults, and exit codes |
| [Lint & Context Budgets](https://skill.agore.dev/en/docs/guides/lint-and-budgets) | L1/L2/L3 budgets, `--strict` PR gates, `--fix`, and SARIF upload |
| [Bundle & Release](https://skill.agore.dev/en/docs/guides/release) | Independent Git tag releases to GitHub Releases or ClawHub |
| [Configuration](https://skill.agore.dev/en/docs/reference/config) | Full `agore.yaml` schema, budgets, exclude filters, and publishers |
| [AI / Agent Docs (`llms.txt`)](https://skill.agore.dev/llms.txt) | Machine-readable Markdown index of every documentation page |

**Community**: [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Issues](https://github.com/agore-dev/agore-skill/issues) · [Releases](https://github.com/agore-dev/agore-skill/releases) · [X @yufeiminds](https://x.com/yufeiminds) · [agore.dev](https://agore.dev)

**License**: [Apache-2.0](LICENSE) © 2026 Agore.
