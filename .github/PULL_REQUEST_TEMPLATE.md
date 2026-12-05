## Summary

<!-- What changed and why. Link the issue this resolves. -->

## Type of change

- [ ] Bug fix (behavior-preserving)
- [ ] New feature
- [ ] Refactor or tooling
- [ ] Documentation
- [ ] CI, release or infrastructure

## Verification

- [ ] `mise run ci` passes (build, vet, test, race, coverage >= 90.0%)
- [ ] `mise run lint` passes (golangci-lint, actionlint, shellcheck, goreleaser check)
- [ ] `mise run security` passes (govulncheck)
- [ ] `mise run e2e` passes and leaves no artifacts in the repository
- [ ] Docs still build (`mise run docs:build`) when `docs/` changed

## Behavior and compatibility

- [ ] `SKILL.md` is never rewritten and git tags remain the only version source
- [ ] No new top-level command was added without an accepted proposal
- [ ] User-facing behavior changes are covered by tests and documented

## Notes for reviewers

<!-- Screenshots, migration notes, follow-ups. Redact private data. -->
