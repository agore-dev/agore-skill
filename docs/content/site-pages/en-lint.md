# Lint — deterministic quality gates for Agent Skills

> Turn Skill quality and context budgets into deterministic gates. Static checks, offline token budgets and GitHub SARIF integration — fully offline, never rewriting the semantics of your SKILL.md.

## L1 / L2 / L3 context model

- **L1 metadata** (frontmatter `name` + `description`): always resident in context, default budget 120 tokens.
- **L2 body** (`SKILL.md` Markdown body): loaded on trigger, default budget 2500 tokens / 300 lines.
- **L3 on-demand extras** (`references/`, `scripts/`, `assets/`): consumed only when explicitly read, never squeezing the entry budget.

Budget overruns are `Warning` (rule `CTX-001`), not hard errors: context getting expensive is not a logic failure. Tune thresholds in `agore.yaml` and promote them to a CI gate with `--strict`.

## Ten deterministic rules

`agore-skill lint` runs ten rules in a fixed order, grouped by concern:

- `SPEC` — `SPEC-001` (entry/frontmatter validity, Error), `SPEC-002` (name legality & directory match, Error), `SPEC-003` (description/compatibility length, Error)
- `LAYOUT` — `LAYOUT-001` (directory nested too deeply, Error)
- `TRIG` — `TRIG-001` (trigger phrasing, Warning)
- `CTX` — `CTX-001` (budget overrun, Warning), `CTX-002` (missing referenced file, Error), `CTX-003` (orphan file, Warning)
- `SEC` — `SEC-001` (hardcoded secrets or local absolute paths, Error), `SEC-002` (script permissions/shebang, Warning)

Only provably safe repairs auto-apply under `--fix`: the `SPEC-001` `allowed_tools` → `allowed-tools` rename, `SPEC-002` name normalization, and `SEC-002` `+x` restoration for scripts that already have a shebang. See the full table at <https://skill.agore.dev/en/docs/reference/lint-rules.md>.

## In the terminal

```bash
agore-skill inspect          # L1/L2/L3 budget panel
agore-skill lint --strict    # any warning fails with exit code 1
```

## CI and GitHub code scanning

```yaml
- uses: agore-dev/setup-agore@73c087a316e80061d7a7ab9124117105a34bf3ff # v0.1.0
  with:
    plugins: skill
- run: agore skill lint --strict --changed
```

`--format sarif` emits SARIF 2.1.0; upload with `github/codeql-action/upload-sarif` (step needs `if: always()` and `security-events: write`). Skip non-mandatory rules via `skill.lint.ignore` in `agore.yaml` — keep `CTX-002` and `SEC-001` on.

Next: [Release](https://skill.agore.dev/en/release.md) · [CLI reference](https://skill.agore.dev/en/docs/reference/cli.md)
