# VHS demo tapes

Terminal recordings for the docs, rendered with
[VHS](https://github.com/charmbracelet/vhs) into `docs/public/demos/` and
embedded through the global `<VhsDemo>` MDX component.

| Tape                    | Records                                                                  |
| ----------------------- | ------------------------------------------------------------------------ |
| `workflow-init.tape`    | `agore-skill init --yes`                                                  |
| `workflow-create.tape`  | Non-interactive `agore-skill create` (flags only)                         |
| `workflow-inspect.tape` | `agore-skill inspect` budget panel and disclosure tree                    |
| `workflow-lint.tape`    | `agore-skill lint --strict` clean pass                                    |
| `workflow-release.tape` | **Snapshot-only** `agore-skill release` plus `ls dist/`                   |
| `help.tape`             | `agore-skill --help` and `agore-skill create --help`                      |
| `create.tape`           | Interactive `agore-skill create` (huh form) plus the generated tree       |
| `lint-release.tape`     | `lint --strict`, a **snapshot-only** release, `dist/` listing, checksums  |

Each tape is self-contained: its hidden section wipes and rebuilds the shared
`/tmp/agore-vhs-workflow` workspace up to the state its command needs (bare
git repo, `init --yes`, a scaffolded demo-skill), so clips can be rendered in
any order and each starts at a clean `$ ` prompt.

## Requirements

Everything is pinned and provided by `mise` when you enter the repository:

- VHS 0.12.1 and `ttyd` 1.7.7 (the `docs:vhs` task runs them; `mise exec -- vhs --version`)
- `ffmpeg` on `PATH` (VHS and `ttyd` drive it); on hosts where Chrome is not auto-detected, set `CHROME_PATH`
- The CLI binary: run `mise run build` first — every tape prepends
  `$PWD/bin` to `PATH`

## How to render

From the **repository root**:

```bash
mise run build      # produces bin/agore-skill
mise run docs:vhs   # renders every docs/vhs/*.tape
```

The task loops over `docs/vhs/*.tape` in glob order and runs `vhs` on each.
A single tape: `vhs docs/vhs/create.tape` (again: from the repository root —
see "Reproducibility" below).

`docs:vhs` exits 0 with a notice while `docs/vhs/` contains no tapes, so the
task is safe before this directory is populated.

## Recording conventions

- **Temp workspace**: each tape `rm -rf`s and rebuilds a deterministic
  `/tmp/agore-vhs-*` workspace inside its hidden section, bringing it to the
  state its command needs (git repo, `init --yes`, a scaffolded demo-skill).
  The `workflow-*.tape` clips share `/tmp/agore-vhs-workflow`, so they never
  depend on render order. All setup is wrapped in `Hide`/`Show`, so the
  recording starts at a clean `$ ` prompt and never shows a home-directory
  path. Output paths printed by the CLI are `/tmp/...` or
  workspace-relative.
- **PATH pattern**: `export PATH="$PWD/bin:$PATH"` — resolved against the
  directory `vhs` was invoked from, which must be the repository root.
- **Prompt**: `export PS1='$ '` (hidden), so frames show a neutral prompt.
- **Environment**: every tape sets `Env COLORTERM "truecolor"` and
  `Env TERM "xterm-256color"`; huh/lipgloss use them to pick the color
  profile. It also clears `NO_COLOR` with `Env NO_COLOR ""` — if the render
  host exports `NO_COLOR`, lipgloss falls back to monochrome even on a
  truecolor terminal. Do not remove these — the TUI renders monochrome
  without them.
- **Theme**: inline Catppuccin Mocha palette (`Set Theme { "background": "#1e1e2e", ... }`).
  Named `Set Theme "Catppuccin Mocha"` trips a `fillborders` empty-color bug
  in ffmpeg 9 with VHS 0.12, so every tape keeps the Catppuccin Mocha colors
  as an inline JSON palette. Colors are part of what the demos demonstrate,
  so the theme is a recording setting, not a docs setting.
- **Sizing**: `Width 1280`, `FontSize 18`, `Framerate 24`, `TypingSpeed 20ms`,
  `CursorBlink false`, and a **per-tape `Height`** sized to what the tape
  actually records: content rows + 2 margin rows (~24 px per row plus 60 px
  padding on each edge). FontSize 22 would wrap the wide help and checksum
  lines; 18px at 1280px gives a 103-column terminal, where every recorded
  line fits on one row except the two-sentence `--help` intro (wraps to a
  second line — that is why `help.tape` is the tall outlier). Current
  heights:

  | Tape                    | Height | Why                                  |
  | ----------------------- | ------ | ------------------------------------ |
  | `workflow-init.tape`    | 260    | command + 1 output line              |
  | `workflow-lint.tape`    | 260    | command + 1 output line              |
  | `workflow-create.tape`  | 300    | long command wraps to 2 rows         |
  | `workflow-inspect.tape` | 500    | 12-row budget panel                  |
  | `workflow-release.tape` | 460    | release block + `ls dist/`           |
  | `help.tape`             | 780    | full `--help` needs 27 rows          |
  | `create.tape`           | 600    | huh form needs 18 rows at its peak   |
  | `lint-release.tape`     | 640    | four commands stacked plus 3-line checksums |

  When CLI output changes, re-measure: render the tape, extract the last
  frame, and raise/lower `Height` in ~20 px steps so the prompt line sits
  about two rows above the bottom edge. Never let the recorded output
  scroll: the current `help.tape` window (22 rows at the old 640 px height)
  used to clip the top of `--help`.

## Size budget

Each GIF stays well under the 6 MB budget (currently ~13–195 KB). Growth levers, in order:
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
