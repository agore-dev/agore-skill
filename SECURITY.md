# Security Policy

## Supported versions

The project is pre-1.0 and has not published a release yet. Support covers the `main` branch (v0.x development line) only; there is no LTS or backport policy.

| Version / line | Supported |
| --- | --- |
| `main` (v0.x, pre-1.0 development) | :white_check_mark: |
| Any tagged release | Not applicable — no releases exist yet; once releases start, only the latest one receives security fixes until a formal support policy is published |

## Reporting a vulnerability

**Please do not report vulnerabilities in public issues, discussions, or pull requests.**

Report privately through **GitHub Security Advisories** (the *Security* tab → *Report a vulnerability*):

<https://github.com/agore-dev/agore-skill/security/advisories/new>

This matches the project's [`SECURITY-INSIGHTS.yml`](SECURITY-INSIGHTS.yml) declaration (`vulnerability-reporting.reports-accepted: true`). If you cannot use GitHub Security Advisories, contact the maintainers listed in [`CODEOWNERS`](.github/CODEOWNERS) through a private channel on GitHub and say that you have a security report.

Please include what you can of the following:

- The affected component and version/commit (`main` SHA or tag).
- A minimal reproduction (commands, repository layout, `SKILL.md` sample with secrets redacted).
- Impact and, if known, a suggested fix.
- Your contact for follow-up and your disclosure intentions.

## Scope

In scope:

- The `agore-skill` CLI and its internal packages (`cmd/`, `internal/`).
- Release artifacts produced by `.goreleaser.yaml` and the skill bundle/publish pipeline (`.zip` / `.tar.gz` / checksums / changelog generation; the GitHub publisher).
- The docs site in `docs/` (build tooling and site code).
- CI workflows and pinned tooling insofar as they can affect the above.

Out of scope:

- Skills written by users (their content is their own responsibility; the `SEC-001`/`SEC-002` lint rules exist to help catch secrets and unsafe scripts inside skills, but lint findings are advisory, not a security boundary).
- Vulnerabilities in dependencies: still report them to us if they are reachable, but we also run `govulncheck` in CI and Dependabot/dependency-review continuously.

## Response expectations

- **Acknowledgement**: within 7 days.
- **Triage and severity assessment**: within 14 days, using CVSS as a guide.
- **Fix target**: high-severity issues within 30 days; medium within 90 days; low as capacity allows. Timelines are best-effort on a pre-1.0 project and we will communicate if they slip.
- **Disclosure**: coordinated. We confirm the report, develop and test a fix, publish it on `main` (and the next tagged release, once releases exist), and credit the reporter in the advisory and [CHANGELOG.md](CHANGELOG.md) unless anonymity is requested. We will not publish before a fix is available, and we ask you not to publish before we do.

## Secrets in SKILL.md

`SKILL.md` and the files bundled into a skill release are distributed to agents and end users. Never commit API keys, tokens, passwords or private endpoints to a skill's `SKILL.md`, `references/`, `scripts/` or `assets/`. The `SEC-001` lint rule flags common hardcoded-credential patterns and local absolute paths; treat its findings as errors, not suggestions.

---

Copyright 2026 Agore. Licensed under [Apache-2.0](LICENSE).
