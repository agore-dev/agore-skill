# Release — reproducible releases from Git tags

> Ship reproducible releases from Git tags without touching SKILL.md. Zero-config snapshot rehearsals, independent git-tag packaging, deterministic archives, checksums and multi-upstream artifacts in one build.

## Two invariants

1. **Zero body intrusion**: versions live only in independent git tags (`<skill>/vX.Y.Z`). `release` never rewrites `SKILL.md` and never creates bump commits.
2. **Offline determinism**: the same source produces byte-identical archives and checksums on any machine (pinned archive timestamps, deterministic ordering, one shared file funnel). Releases are gated on lint first.

## Two modes

- **Local snapshot (`--snapshot`)**: zero-config (no `agore.yaml` needed), no tag, dirty workspace allowed, pinned version `v0.0.0-snapshot`, never uploads.
- **Real release**: HEAD must carry an exact version tag (or `--tag`), workspace must be clean, `agore.yaml` required, publishes per `skill.release.publishers` to GitHub Releases / ClawHub.

## Four-step pipeline

1. Rehearse: `agore-skill release --skill demo-skill --snapshot --clean`
2. Tag independently: `git tag demo-skill/v1.2.0 && git push origin demo-skill/v1.2.0`
3. Lint gate + deterministic bundle: `agore-skill release`
4. Publish per `publishers` order (snapshot mode never uploads).

Four artifacts land in `dist/`: `<skill>_<version>.zip`, `.tar.gz`, `_checksums.txt` (SHA-256, `sha256sum -c` compatible) and `_CHANGELOG.md` with the consumer install command.

## Safety guardrails

The CLI aborts on: dirty working tree (`Working tree is not clean; commit or stash changes before releasing x`), missing exact tag (`No exact tag on HEAD (use --tag or --snapshot)`), malformed tag (`Tag "wrongtag" is not <skill>/vX.Y.Z or vX.Y.Z.`), unknown skill prefix, and blocking lint diagnostics.

Next: [Quickstart](https://skill.agore.dev/en/quickstart.md) · [Release format reference](https://skill.agore.dev/en/docs/reference/release-format.md)
