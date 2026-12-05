# Governance

This document describes how the `agore-skill` project makes decisions, who maintains it, and how that can change. It is a working description for a pre-1.0, currently private project; expect it to be revised when the repository becomes public.

## Maintainer model

- The project currently has a **single maintainer**, the owner listed in [`CODEOWNERS`](.github/CODEOWNERS) (`* @yufeiminds`). That entry is the authoritative, machine-readable record of code ownership.
- Maintainers hold **commit rights** on `main`, own release management, and are accountable for the project's invariants: `SKILL.md` is never rewritten, git tags remain the only version source, the top-level command set stays exactly six, and the coverage/lint/security gates keep passing.
- No single maintainer may unilaterally change a published policy file (`LICENSE`, `SECURITY.md`, `SECURITY-INSIGHTS.yml`, `CODE_OF_CONDUCT.md`, `GOVERNANCE.md`) without a recorded decision (see *Decision records*).

## Lazy consensus

Day-to-day development runs on **lazy consensus**:

1. Anyone opens an issue or pull request.
2. A change is accepted when no maintainer objects within a reasonable review window, and it passes the full local gate (`mise run check`).
3. Silence is consent; an explicit objection from a maintainer restarts the discussion. Objections must state a reason and, where possible, an alternative.
4. Contested or significant changes (new commands, new lint rules, config-schema changes, release-process changes) are resolved by discussion among maintainers; the outcome is recorded in the PR.

## Release manager

Each release has a **release manager**, currently always the maintainer:

- Verifies `mise run ci`, `mise run lint`, `mise run security` and `mise run e2e` on the release commit.
- Cuts CLI releases with `vX.Y.Z` tags (GoReleaser + cosign via `.github/workflows/release.yml`) and skill releases with independent `<skill>/vX.Y.Z` tags (see [Cut a release](docs/content/docs/en/contributor/how-to-guides/cut-a-release.mdx)).
- Never publishes from an unclean tree, never bypasses the lint gate inside `release`, and never signs artifacts outside the configured pipeline.
- Confirms [CHANGELOG.md](CHANGELOG.md) and the release notes reflect what shipped.

## Decision records

Significant design decisions are recorded where they are useful, not in a bespoke bureaucracy:

- **Architecture and design rationale** lives in the contributor docs' Explanation quadrant (for example [versioning and the git-tag SSOT](docs/content/docs/en/contributor/explanation/versioning-and-ssot.mdx) and [local CI with act](docs/content/docs/en/contributor/explanation/local-ci-with-act.mdx)).
- **Process and policy decisions** are recorded in the PR that introduces them, and summarized in [CHANGELOG.md](CHANGELOG.md) under *Unreleased* when they affect contributors.
- If the project grows past a handful of maintainers, this section may be replaced with numbered ADRs; that change itself would be a recorded decision.

## Branch protection recommendations

When repository administration allows it (the project is private, so admin actions are pending), configure branch protection on `main` with:

- **Required pull-request reviews**: at least 1, dismissal of stale reviews.
- **Required status checks**: `go` (all matrix legs), `quality`, `lint`, `security`, `docs`, plus `CodeQL` and `Dependency review`.
- **Require branches to be up to date** before merging.
- **Require linear history** (no merge commits on `main`).
- No direct pushes by anyone, including admins, and no force pushes.
- Tag protection for `v*` and `<skill>/v*` namespaces so release tags come from protected commits.

This is also what closes most [OpenSSF Scorecard](OPENSSF.md) checks (Branch-Protection, Code-Review); see [OPENSSF.md](OPENSSF.md).

## Becoming a maintainer

The project is too young for formal criteria, and will not invent them retroactively. The intended path:

1. Contribute a sustained history of merged PRs across code, tests and docs — enough that the project's conventions no longer surprise you.
2. Show ownership of a whole change set: design, implementation, tests, docs, changelog.
3. Be proposed by an existing maintainer. Once the project has more than one maintainer, new maintainers are added by lazy consensus of the current maintainers and recorded in [`CODEOWNERS`](.github/CODEOWNERS) and the governance notes.
4. New maintainers get commit rights through repository administration and inherit responsibility for the invariants above.

Maintainers may step down at any time; a maintainer with no merged activity for a year may be moved to an emeritus (past) entry by lazy consensus.

---

Copyright 2026 Agore. Licensed under [Apache-2.0](LICENSE).
