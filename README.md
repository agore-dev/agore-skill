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
[![Release CLI](https://img.shields.io/github/actions/workflow/status/agore-dev/agore-skill/release.yml?style=flat-square&logo=githubactions&logoColor=white&label=Release%20CLI)](https://github.com/agore-dev/agore-skill/actions/workflows/release.yml)
[![CodeQL](https://img.shields.io/badge/CodeQL-enabled-0B6B4B?style=flat-square&logo=github&logoColor=white)](.github/workflows/codeql.yml)
[![OpenSSF Scorecard](https://img.shields.io/badge/OpenSSF%20Scorecard-configured-5146B8?style=flat-square)](.github/workflows/scorecard.yml)
[![OpenSSF Best Practices](https://img.shields.io/badge/OpenSSF%20Best%20Practices-ready-0B6B4B?style=flat-square)](OPENSSF.md)
[![Dependabot](https://img.shields.io/badge/Dependabot-enabled-025E8C?style=flat-square&logo=dependabot&logoColor=white)](.github/dependabot.yml)
[![Sigstore Cosign](https://img.shields.io/badge/Signed-Sigstore%20Cosign-152D4F?style=flat-square)](.github/workflows/release.yml)
[![Security Policy](https://img.shields.io/badge/Security-SECURITY.md-0B6B4B?style=flat-square)](SECURITY.md)

[![Latest Release](https://img.shields.io/github/v/release/agore-dev/agore-skill?style=flat-square&logo=github&label=Release&color=0B6B4B)](https://github.com/agore-dev/agore-skill/releases/latest)
[![Latest Tag](https://img.shields.io/github/v/tag/agore-dev/agore-skill?style=flat-square&logo=git&logoColor=white&label=Tag&color=5146B8)](https://github.com/agore-dev/agore-skill/tags)
[![Release Date](https://img.shields.io/github/release-date/agore-dev/agore-skill?style=flat-square&label=Released&color=152D4F)](https://github.com/agore-dev/agore-skill/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/agore-dev/agore-skill/total?style=flat-square&logo=github&label=Downloads&color=0B6B4B)](https://github.com/agore-dev/agore-skill/releases)
[![Go Version](https://img.shields.io/github/go-mod/go-version/agore-dev/agore-skill?style=flat-square&logo=go&logoColor=white&label=Go)](go.mod)
[![Platforms](https://img.shields.io/badge/Platforms-macOS%20%7C%20Linux%20%7C%20Windows-152D4F?style=flat-square&logo=linux&logoColor=white)](.goreleaser.yaml)
[![Architectures](https://img.shields.io/badge/Arch-amd64%20%7C%20arm64-334A6B?style=flat-square)](.goreleaser.yaml)
[![Agent Skills Spec](https://img.shields.io/badge/Spec-Agent%20Skills-0B6B4B?style=flat-square)](https://agentskills.io)
[![SARIF](https://img.shields.io/badge/SARIF-2.1.0-5146B8?style=flat-square)](https://skill.agore.dev/en/docs/guides/lint-and-budgets)

[![License](https://img.shields.io/github/license/agore-dev/agore-skill?style=flat-square&color=152D4F)](LICENSE)
[![Top Language](https://img.shields.io/github/languages/top/agore-dev/agore-skill?style=flat-square&logo=go&logoColor=white)](https://github.com/agore-dev/agore-skill)
[![Languages](https://img.shields.io/github/languages/count/agore-dev/agore-skill?style=flat-square&color=334A6B)](https://github.com/agore-dev/agore-skill)
[![Code Size](https://img.shields.io/github/languages/code-size/agore-dev/agore-skill?style=flat-square&color=334A6B)](https://github.com/agore-dev/agore-skill)
[![Repo Size](https://img.shields.io/github/repo-size/agore-dev/agore-skill?style=flat-square&color=334A6B)](https://github.com/agore-dev/agore-skill)
[![Last Commit](https://img.shields.io/github/last-commit/agore-dev/agore-skill?style=flat-square&color=0B6B4B)](https://github.com/agore-dev/agore-skill/commits/main)
[![Commit Activity](https://img.shields.io/github/commit-activity/m/agore-dev/agore-skill?style=flat-square&color=5146B8)](https://github.com/agore-dev/agore-skill/graphs/commit-activity)
[![Contributors](https://img.shields.io/github/contributors/agore-dev/agore-skill?style=flat-square&color=152D4F)](https://github.com/agore-dev/agore-skill/graphs/contributors)
[![Stars](https://img.shields.io/github/stars/agore-dev/agore-skill?style=flat-square&logo=github&color=D97706)](https://github.com/agore-dev/agore-skill)
[![Forks](https://img.shields.io/github/forks/agore-dev/agore-skill?style=flat-square&logo=github&color=5146B8)](https://github.com/agore-dev/agore-skill/forks)
[![Watchers](https://img.shields.io/github/watchers/agore-dev/agore-skill?style=flat-square&logo=github&color=0B6B4B)](https://github.com/agore-dev/agore-skill)

[![Open Issues](https://img.shields.io/github/issues/agore-dev/agore-skill?style=flat-square)](https://github.com/agore-dev/agore-skill/issues)
[![Closed Issues](https://img.shields.io/github/issues-closed/agore-dev/agore-skill?style=flat-square&color=0B6B4B)](https://github.com/agore-dev/agore-skill/issues?q=is%3Aissue+is%3Aclosed)
[![Open PRs](https://img.shields.io/github/issues-pr/agore-dev/agore-skill?style=flat-square)](https://github.com/agore-dev/agore-skill/pulls)
[![Closed PRs](https://img.shields.io/github/issues-pr-closed/agore-dev/agore-skill?style=flat-square&color=5146B8)](https://github.com/agore-dev/agore-skill/pulls?q=is%3Apr+is%3Aclosed)
[![Website](https://img.shields.io/website?url=https%3A%2F%2Fskill.agore.dev&style=flat-square&logo=cloudflarepages&logoColor=white&label=Website)](https://skill.agore.dev/en)
[![Docs](https://img.shields.io/badge/Docs-EN%20%2F%20%E4%B8%AD%E6%96%87-0B6B4B?style=flat-square&logo=readthedocs&logoColor=white)](https://skill.agore.dev/en/docs)
[![llms.txt](https://img.shields.io/badge/AI%20Docs-llms.txt-5146B8?style=flat-square&logo=markdown&logoColor=white)](https://skill.agore.dev/llms.txt)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-0B6B4B?style=flat-square)](CONTRIBUTING.md)
[![Contributor Covenant](https://img.shields.io/badge/Contributor%20Covenant-2.1-152D4F?style=flat-square)](CODE_OF_CONDUCT.md)

<br />

**`agore-skill`** is the production-side SDLC CLI for [Agent Skills](https://agentskills.io) — unifying `init`, `create`, `inspect`, `lint`, and `release` in one deterministic, offline tool. Measure L1/L2/L3 context budgets, catch defects with 10 static lint rules and atomic `--fix`, and ship reproducible bundles versioned purely by independent Git tags. Strictly orthogonal to consumption installers like `npx skills`: `agore-skill` builds and ships skills like software.

<br />

[![Website](https://img.shields.io/badge/Website-skill.agore.dev-0B6B4B?style=for-the-badge&logo=cloudflarepages&logoColor=white)](https://skill.agore.dev/en)
[![Documentation](https://img.shields.io/badge/Documentation-Read%20the%20Docs-5146B8?style=for-the-badge&logo=readthedocs&logoColor=white)](https://skill.agore.dev/en/docs)
[![Quickstart](https://img.shields.io/badge/Quickstart-5%20Min%20Guide-152D4F?style=for-the-badge&logo=gnubash&logoColor=white)](https://skill.agore.dev/en/docs/quickstart)
[![CLI Reference](https://img.shields.io/badge/CLI%20Reference-All%20Commands-1F2937?style=for-the-badge&logo=go&logoColor=white)](https://skill.agore.dev/en/docs/reference/cli)

[Website](https://skill.agore.dev/en) · [Documentation](https://skill.agore.dev/en/docs) · [Quickstart](https://skill.agore.dev/en/docs/quickstart) · [CLI Reference](https://skill.agore.dev/en/docs/reference/cli) · [Releases](https://github.com/agore-dev/agore-skill/releases) · [agore.dev](https://agore.dev)

</div>
