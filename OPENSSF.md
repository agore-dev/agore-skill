# OpenSSF readiness

This repository targets two OpenSSF programs — **OpenSSF Best Practices** and the **OpenSSF Scorecard**. All prerequisites that can be satisfied by files and workflows in the repository are in place; the remaining items are administrative and cannot be done until the repository becomes public. This page is the readiness snapshot and the exact activation checklist.

Current status: **workflows and policy files complete; no public results published.** Both `publish_results` in `.github/workflows/scorecard.yml` and the CodeQL upload depend on GitHub-side settings/visibility, so nothing here claims a live Scorecard score, a Best Practices badge ID, or public code-scanning results.

## Required files checklist

| File | Where it lives | State |
| --- | --- | --- |
| `LICENSE` | [`LICENSE`](LICENSE) — Apache-2.0, Copyright 2026 Agore | ✅ |
| `README.md` | [`README.md`](README.md) | ✅ |
| `CONTRIBUTING.md` | [`CONTRIBUTING.md`](CONTRIBUTING.md) | ✅ |
| `CODE_OF_CONDUCT.md` | [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) — Contributor Covenant 2.1 | ✅ |
| `SECURITY.md` | [`SECURITY.md`](SECURITY.md) — private reporting via Security Advisories | ✅ |
| `SECURITY-INSIGHTS.yml` | [`SECURITY-INSIGHTS.yml`](SECURITY-INSIGHTS.yml) — schema 2.2.0 | ✅ |
| `CHANGELOG.md` | [`CHANGELOG.md`](CHANGELOG.md) — Keep a Changelog format | ✅ |
| `SUPPORT.md` | [`SUPPORT.md`](SUPPORT.md) | ✅ |
| `GOVERNANCE.md` | [`GOVERNANCE.md`](GOVERNANCE.md) | ✅ |
| `OPENSSF.md` | this file | ✅ |
| `.github/CODEOWNERS` | [`.github/CODEOWNERS`](.github/CODEOWNERS) | ✅ |
| `.github/dependabot.yml` | [`.github/dependabot.yml`](.github/dependabot.yml) | ✅ |
| Issue/PR templates | [`.github/ISSUE_TEMPLATE/`](.github/ISSUE_TEMPLATE), [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md) | ✅ |
| CI workflow | [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | ✅ |
| SAST workflow | [`.github/workflows/codeql.yml`](.github/workflows/codeql.yml) | ✅ |
| Scorecard workflow | [`.github/workflows/scorecard.yml`](.github/workflows/scorecard.yml) | ✅ (`publish_results: false`) |
| Release workflow | [`.github/workflows/release.yml`](.github/workflows/release.yml) — GoReleaser + cosign | ✅ |
| Dependency review | [`.github/workflows/dependency-review.yml`](.github/workflows/dependency-review.yml) | ✅ |

## Scorecard checks

The check set below is what the Scorecard analyzes. Evidence points at what exists in this repository today; **Pending means the repository needs an admin action or a first public/release event**, not that work is missing.

| Check | State | Evidence |
| --- | --- | --- |
| Binary-Artifacts | ✅ Implemented | No binaries or large artifacts committed; `bin/`, `dist/` and `coverage.out` are gitignored. |
| Branch-Protection | ⏳ Pending | Requires an admin to enable branch protection on `main`; recommendations are in [GOVERNANCE.md](GOVERNANCE.md). |
| CI-Tests | ✅ Implemented | `.github/workflows/ci.yml` builds and tests on ubuntu/macos/windows with race detection, plus lint, govulncheck and docs-build jobs; also run locally via `mise run ci` / `mise run ci:act`. |
| CII-Best-Practices | ⏳ Pending | Requires registration at [bestpractices.dev](https://www.bestpractices.dev/) (see below). |
| Code-Review | ⏳ Pending | Owner review is the rule ([CODEOWNERS](.github/CODEOWNERS)), but the Scorecard only credits it once branch protection requires PR review on `main`. |
| Contributors | ⏳ Pending | Single-maintainer project so far; the check needs several distinct contributors on recent commits. |
| Dangerous-Workflow | ✅ Implemented | No untrusted-checkout, script-injection or `pull_request_target`-with-write patterns; every action is pinned to a commit SHA; minimal token permissions at workflow and job level. |
| Dependency-Update-Tool | ✅ Implemented | `.github/dependabot.yml` covers `gomod`, docs `npm` and `github-actions`, weekly and grouped. |
| Fuzzing | ⏳ Pending | No fuzz targets wired into CI yet (`go test -fuzz` integration is a possible follow-up). |
| License | ✅ Implemented | Apache-2.0 `LICENSE`, declared in `SECURITY-INSIGHTS.yml` and the README. |
| Maintained | ⏳ Pending | Needs commit history on GitHub (the repository has no pushed commits yet). |
| Packaging | ⏳ Pending | GoReleaser publishes on `v*` tags (`.github/workflows/release.yml`), but the check credits actual releases; the first `v*` tag closes it. |
| Pinned-Dependencies | ✅ Implemented | Every GitHub Action pinned by full SHA with a version comment; mise pins golangci-lint, actionlint, shellcheck, goreleaser, govulncheck, act and VHS by version; `go.mod` pins all modules. |
| SAST | ✅ Implemented | CodeQL analyzes Go and javascript-typescript on push/PR to `main` plus a weekly cron (`.github/workflows/codeql.yml`). Results appear in code scanning only when the repository has GitHub Advanced Security; see caveats below. |
| Security-Policy | ✅ Implemented | `SECURITY.md` plus `SECURITY-INSIGHTS.yml` (`vulnerability-reporting.reports-accepted: true`, reports via private advisories). |
| Signed-Releases | ⏳ Pending | cosign signs release checksums (`.goreleaser.yaml` `signs` section), but the check requires actual signed releases; closes with the first `v*` release. |
| Token-Permissions | ✅ Implemented | Top-level `permissions: contents: read` (or `read-all` on Scorecard) with per-job elevation only; `persist-credentials: false` on checkouts. |
| Vulnerabilities | ✅ Implemented | `govulncheck ./...` runs in CI against the pinned, security-patched Go toolchain (1.26.11) with zero reachable findings; Dependabot and dependency review run continuously. |
| Webhooks | ⏳ Pending | No webhooks are intentionally configured, but the check is verified by Scorecard itself; nothing to do in-repo. |

Legend: ✅ Implemented — evidence exists in-repo today. ⏳ Pending — needs an admin action, a first release, public visibility, or community history.

## Best Practices registration

Do this once the repository is public (the survey requires a public repository):

1. Open <https://www.bestpractices.dev/en/registration> and sign in with GitHub.
2. Register the project with the repository URL `https://github.com/agore-dev/agore-skill`.
3. Fill the self-assessment survey — most answers follow directly from the files table above (`CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, the coverage gate, the release pipeline).
4. Achieve the `passing` tier (and work toward `silver` where it is cheap: branch protection, review requirements).
5. Once submitted, the project gets an ID (for example `/en/projects/1234`).
6. Replace the README's static Best Practices badge (see below) with the official dynamic badge.
7. Update `SECURITY-INSIGHTS.yml` → `project.security.assessments.self.comment` to record the registration (the comment currently says registration is planned).

## Scorecard activation

Do these, in order, once repository administration is possible:

1. **Make the repository public** (Settings → General → Danger Zone). Everything else in this section assumes public visibility.
2. **Branch protection on `main`** (Settings → Rules → Rulesets, or branch protection): require PR review, required status checks (`go`, `quality`, `lint`, `security`, `docs`, `CodeQL`, `Dependency review`), up-to-date branches, linear history, no force pushes; protect `v*` and `<skill>/v*` tags. Closes Branch-Protection and Code-Review.
3. **Scorecard publishing** in `.github/workflows/scorecard.yml`: change `publish_results: false` → `publish_results: true`, commit, and re-run the workflow (the TODO markers `TODO(public-activation)` / `TODO(best-practices)` in that file point at exactly this). This populates the public API and enables the badge.
4. **Verify code scanning**: with public visibility, CodeQL results appear under the Security tab → Code scanning without extra settings. On the private repository, code scanning requires GitHub Advanced Security; that is why no public results are claimed today.
5. **Confirm the first Scorecard run** at <https://scorecard.dev/viewer/?uri=github.com/agore-dev/agore-skill> (or <https://api.securityscorecards.dev/projects/github.com/agore-dev/agore-skill>).
6. **Tag the first release** (`vX.Y.Z`) so Signed-Releases and Packaging close.

## Badge URLs

Current badges (all static, chosen because the dynamic services cannot yet see this repository):

| Badge | shields.io URL | Links to |
| --- | --- | --- |
| CodeQL | `https://img.shields.io/badge/CodeQL-enabled-brightgreen?logo=github` | `.github/workflows/codeql.yml` |
| Go Reference | `https://img.shields.io/badge/go.dev-reference-007d9c?logo=go&logoColor=white` | <https://pkg.go.dev/github.com/agore-dev/agore-skill> |
| Go Report Card | `https://img.shields.io/badge/go%20report%20card-pending-yellow` | <https://goreportcard.com/report/github.com/agore-dev/agore-skill> |
| OpenSSF Scorecard | `https://img.shields.io/badge/OpenSSF%20Scorecard-pending-yellow` | <https://scorecard.dev/viewer/?uri=github.com/agore-dev/agore-skill> |
| OpenSSF Best Practices (ready) | `https://img.shields.io/badge/OpenSSF%20Best%20Practices-ready-brightgreen` | [`OPENSSF.md`](OPENSSF.md) |

The **CI badge is already dynamic** (`https://github.com/agore-dev/agore-skill/actions/workflows/ci.yml/badge.svg`) and starts rendering status with the first pushed commit.

### Replacing the badges after activation

- **Best Practices**: replace the shields URL in `README.md` with the official badge, using the project ID from registration (`<project-id>`):

  ```markdown
  [![OpenSSF Best Practices](https://www.bestpractices.dev/projects/<project-id>/badge)](https://www.bestpractices.dev/en/projects/<project-id>)
  ```

  Once the project passes, `?category=passing` is the conventional variant: `https://www.bestpractices.dev/projects/<project-id>/badge?category=passing`. After this replacement the badge links the official project page, not [`OPENSSF.md`](OPENSSF.md).

- **Scorecard**: replace the shields URL in `README.md` with the official badge (step 3 above must be done first):

  ```markdown
  [![OpenSSF Scorecard](https://api.securityscorecards.dev/badge?org_id=agore-dev&repo=agore-skill)](https://scorecard.dev/viewer/?uri=github.com/agore-dev/agore-skill)
  ```

- **Go Report Card**: after the repository is public and indexed, replace the shields URL with the dynamic badge:

  ```markdown
  [![Go Report Card](https://goreportcard.com/badge/github.com/agore-dev/agore-skill)](https://goreportcard.com/report/github.com/agore-dev/agore-skill)
  ```

- **Go Reference**: no change is required for the badge image; it becomes truthful once the module is public and a tag exists (pkg.go.dev indexes tagged versions).

---

Copyright 2026 Agore. Licensed under [Apache-2.0](LICENSE).
