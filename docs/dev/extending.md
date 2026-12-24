# Extending commands & rules

Add a Cobra command following the App dependency-injection pattern, or implement deterministic lint rules with safe auto-fixes in `internal/lint`.

`agore-skill` keeps a deliberately tight surface of five core commands and ten lint rules. Adding either is a product decision first; once agreed, follow these implementation steps.

## Add a lint rule

### 1. Choose the ID and contract

Rule IDs get a prefix per concern and increment within it: `SPEC-*` (spec), `LAYOUT-*` (directory depth), `TRIG-*` (triggers), `CTX-*` (context & references), `SEC-*` (security). Decide the severity (`Error` or `Warning`), the exact trigger boundary, and the formatted message template.

### 2. Implement in `internal/lint/rules.go`

1. Rules run in fixed order (`SPEC-001` … `SEC-002`) and are skipped when listed in `skill.lint.ignore`.
2. Derive diagnostics solely from `*skill.Skill`, `*inspect.Report`, and `config.LintConfig` — no extra I/O, timestamps, or randomness.
3. Emit `lint.Diagnostic` with the rule ID, severity, affected file, and formatted message.

### 3. Attach a safe auto-fix (optional)

Attach a lazy `FixFunc` in `internal/lint/fix.go` **only** when it is provably safe (preserves author intent and clears the rule on re-parse). Register it on the rule in `linter.go` (`ruleDef.fix`); there is no embedded candidate in JSON output.

```go
func fixExample(ctx FixContext) (*FilePatch, error) {
    s := ctx.Skill
    // Derive the edit lazily from s.Raw and return s.EntryFileName() as the file.
    updated := applyExampleFix(s)
    parsed := skill.ParseContent(updated)
    if !parsed.HasFrontmatter || !ruleClears(parsed) { return nil, errors.New("fix did not clear the rule") }
    return &FilePatch{File: s.EntryFileName(), Content: updated}, nil
}
```

Requirements for safe fixers:

- Compute edits against `s.Raw`, never `s.Body` (which normalizes line endings and strips BOMs).
- Use the entry file name via `s.EntryFileName()` (never hardcode `SKILL.md`; `skill.md` is a valid entry file).
- Preserve scalar quotes, comments, CRLF, and BOM; skip ambiguous shapes (flow mappings, duplicate keys, trailing tails).
- Post-check in memory: apply the edit, re-parse, and verify the rule clears before returning the patch.
- For permission repairs, return `AddMode` on regular, non-symlinked files inside the skill directory; never invent a shebang.
- Keep decision logic in a narrow helper (e.g. `nameLowercaseCandidate`).

### 4. Add table-driven tests and guard the template invariants

In `internal/lint/rules_test.go`, cover at least the following cases:

- A positive trigger case and a boundary case that just barely doesn't trigger;
- Message text matching the template byte for byte;
- Full skip (and no fix) when the rule is listed in `skill.lint.ignore`;
- If the rule carries an auto-fix: re-lint clean after fixing, a second run with no remaining fixes, risky syntax being refused, and CRLF / BOM / quote preservation.

Run the tests and confirm the three embedded scaffold templates still hold at **0 errors and 0 warnings**:

```bash
mise run test
mise run cover
```

### 5. Sync the docs

- Add the trigger logic, template, and auto-fix boundary to the Lint rules reference on the website (<https://skill.agore.dev/en/docs/reference/lint-rules>, both Chinese and English);
- Add the corresponding fix advice to the Lint feature page (<https://skill.agore.dev/en/lint>);
- Finish with `mise run check` to confirm everything is green.

---

## Add a CLI command

### 1. Wire into `cli.App`

1. Create `internal/cli/<name>.go` returning `*cobra.Command` from a builder taking `*App`.
2. Register it in `NewRootCmd` in `internal/cli/root.go`.
3. Route all side effects (`app.workdir()`, `app.configPath(cmd)`, `app.Git`, writers) through `App` — never call `os.Getenv` or `exec.Command` directly.
4. Return errors directly so `charmbracelet/fang` renders the `ERROR` banner and exits `1`.
5. Keep commands zero-config (working without `agore.yaml`) unless policy strictly requires a config file.

### 2. Add in-process command tests

In `internal/cli/cli_test.go`, cover the following with an injected fake `App`:

- Happy-path output assertions;
- The exact error message for every error branch;
- The corresponding error return (exit path).

### 3. Sync the docs and the website

- Update the CLI reference on the website (<https://skill.agore.dev/en/docs/reference/cli>, both Chinese and English) plus the command descriptions and statistics in `docs/app/[lang]/(home)/page.tsx`;
- If the change affects the `root.go` help banner or command output, re-record the affected VHS demos (see [Maintenance & releases](./maintainers.md#docs-site--vhs-demos));
- Run `mise run check` to verify every gate passes.
