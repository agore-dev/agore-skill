# VHS demo tapes

Terminal recordings for the docs, rendered with
[VHS](https://github.com/charmbracelet/vhs) into `docs/public/demos/` and
embedded through the global `<VhsDemo>` MDX component.

| Tape                  | Records                                                                 |
| --------------------- | ----------------------------------------------------------------------- |
| `workflow.tape`       | Master tape: the full `init → create → inspect → lint → release` flow, cut into one clip per command by `split.py` at `# @segment` markers |
| `help.tape`           | `agore-skill --help` and `agore-skill create --help`                     |
| `create.tape`         | Interactive `agore-skill create` (huh form) plus the generated tree      |
| `lint-release.tape`   | `lint --strict`, a **snapshot-only** release, `dist/` listing, checksums  |

`workflow.tape` is never rendered directly by the task. `split.py` emits one
tape per `# @segment <name>` marker into `docs/vhs/.generated/` — each hides
the setup plus all previous commands, so every clip starts at a clean prompt
with the workspace in the right state — and renders them as
`workflow-<name>.gif`. Rendering the master by hand
(`vhs docs/vhs/workflow.tape`) produces `workflow-full.*`, the whole flow in
one take.

## Requirements

Everything is pinned and provided by `mise` when you enter the repository:

- VHS 0.12.1 (the `docs:vhs` task runs it; `mise exec -- vhs --version`)
- `ttyd` and `ffmpeg` on `PATH` (VHS drives both)
- The CLI binary: run `mise run build` first — every tape prepends
  `$PWD/bin` to `PATH`

## How to render

From the **repository root**:

```bash
mise run build      # produces bin/agore-skill
mise run docs:vhs   # splits workflow.tape per command, then renders every tape
```

The task runs `docs/vhs/split.py` on `workflow.tape` first (segments render as
`workflow-<name>.gif`), then renders each remaining `docs/vhs/*.tape` in glob
order. A single tape: `vhs docs/vhs/create.tape` (again: from the repository
root — see "Reproducibility" below).

`docs:vhs` exits 0 with a notice while `docs/vhs/` contains no tapes, so the
task is safe before this directory is populated.

## Recording conventions

- **Temp workspace**: each tape `rm -rf`s and recreates a deterministic
  `/tmp/agore-vhs-*` workspace inside its hidden section, then runs
  `git init -q -b main` and `agore-skill init --yes` there. All setup is
  wrapped in `Hide`/`Show`, so the recording starts at a clean `$ ` prompt
  and never shows a home-directory path. Output paths printed by the CLI are
  `/tmp/...` or workspace-relative.
- **PATH pattern**: `export PATH="$PWD/bin:$PATH"` — resolved against the
  directory `vhs` was invoked from, which must be the repository root.
- **Prompt**: `export PS1='$ '` (hidden), so frames show a neutral prompt.
- **Environment**: every tape sets `Env COLORTERM "truecolor"` and
  `Env TERM "xterm-256color"`; huh/lipgloss use them to pick the color
  profile. Do not remove them — the TUI renders monochrome without truecolor.
- **Theme**: `Set Theme "Catppuccin Mocha"` (list: `vhs themes`). Colors are
  part of what the demos demonstrate, so the theme is a recording setting,
  not a docs setting.
- **Sizing**: 1280×640 px, `FontSize 18`, `Framerate 24`, `TypingSpeed 50ms`,
  `CursorBlink false`. FontSize 22 is enough for the TUI demos but wraps the
  ~108-column help and checksum lines; 18px at 1280px keeps every recorded
  line on one row.

## Size budget

Each GIF stays under ~200 KB today (budget: 6 MB). Growth levers, in order:
shorter `Sleep`s, fewer keystrokes, `Framerate` 20. GIF frames only store
pixels that changed, so quiet stretches are cheap but not free. Tapes render
GIF only; the one exception is `create.tape`, which also declares an MP4
`Output` because the landing page embeds that demo as a looping muted
`<video>` — cheaper on bandwidth than a GIF. Don't add MP4 twins for tapes
that no page references: recordings are stored per consumption site, not per
format.

## Reproducibility notes / limitations

- VHS 0.12 syntax: there is **no `$ command` shorthand** — every keystroke
  is `Type "…"` followed by `Enter`. Strings that must contain quotes use
  backtick literals (`` Type `export PATH="…"` ``) because the lexer cannot
  escape quotes.
- The tape lexer reads a leading `/` as a regex, so **absolute paths in
  `Output`/`Screenshot` must be quoted**. Relative `Output` paths resolve
  against the invocation cwd (the repository root), not the tape location.
- **`Wait+Line` checks the cursor line** — after a command finishes that is
  the shell prompt, so `Wait+Line /Created/` never matches command output.
  Use `Wait+Screen /…/` (all tapes here do).
- huh's form is timing-sensitive: the tapes use generous `Sleep`s after each
  `Enter` and a `Wait+Screen` gate before the first keystroke. If a render
  ever fails at the form step, raise the sleeps rather than the typing speed.
- JetBrains Mono is VHS's built-in default font family (with a documented
  fallback chain), so tapes deliberately do not set `FontFamily`.
- Rendering is deterministic up to file mtime: same tapes + same binary →
  same frames. The recordings show `v0.0.0-snapshot` artifacts only.
