# Quickstart — your first Skill in five minutes

> One static binary to install, scaffold from scratch or adopt an existing monorepo with zero config, then check and snapshot-release in one go.

## Install

```bash
brew install agore-dev/tap/agore-skill   # Homebrew (recommended)
agore-skill --version                     # verify
```

Build from source instead: `git clone https://github.com/agore-dev/agore-skill.git && cd agore-skill && mise install && mise run build`, then put `bin/` on `PATH`.

## From scratch

Three embedded templates — `minimal` (`SKILL.md`), `progressive` (default; adds `references/guide.md`), `scripted` (adds `scripts/run.sh`) — all lint clean out of the box.

```bash
mkdir demo-repo && cd demo-repo && git init -b main
agore-skill init --yes
agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."
agore-skill inspect
agore-skill lint --strict
agore-skill release --skill demo-skill --snapshot --clean
```

## Existing repo / monorepo

No `mode` field: any directory matching `skill.paths` (default `[".", "skills/*"]`) that directly contains `SKILL.md` or `skill.md` is a skill. `agore-skill init --yes` detects the layout and writes `agore.yaml` without touching existing code. Target precisely by name or path (`agore-skill inspect alpha`), and use `--changed` in PR pipelines to check only what changed.

## Evaluate with Agore Eval

Evaluation ships as the separate `agore-eval` CLI (`brew install agore-dev/tap/agore-eval`) — see <https://eval.agore.dev/en>.

Next: [Lint](https://skill.agore.dev/en/lint.md) · [Release](https://skill.agore.dev/en/release.md) · [Docs overview](https://skill.agore.dev/en/docs.md)
