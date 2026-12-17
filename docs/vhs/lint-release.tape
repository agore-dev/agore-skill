# docs/vhs/lint-release.tape — records lint + snapshot release + artifacts.
#
# What it shows:
#   1. `agore-skill lint --strict`                            (clean pass)
#   2. `agore-skill release --skill demo-skill --snapshot --clean`
#      — SNAPSHOT ONLY, nothing is published anywhere
#   3. `ls dist/` and the SHA-256 checksum file
#
# The workspace setup (git init, `init --yes`, a scaffolded demo-skill)
# happens in the hidden section; the recording starts at the empty `$ `
# prompt. Render from the REPOSITORY ROOT (mise run docs:vhs does this) —
# see docs/vhs/README.md.
#
# Syntax note: vhs 0.12 has no `$ command` shorthand — every keystroke is
# `Type "..."` followed by `Enter`. Strings that must contain quotes use
# backtick literals, because the lexer cannot escape quotes.

Output "docs/public/demos/lint-release.gif"

# --- Recording settings -------------------------------------------------

Set Width 1280
Set Height 570
Set FontSize 18
Set Framerate 24
Set TypingSpeed 20ms
Set Theme { "background": "#1e1e2e", "foreground": "#cdd6f4", "black": "#45475a", "red": "#f38ba8", "green": "#a6e3a1", "yellow": "#f9e2af", "blue": "#89b4fa", "magenta": "#f5c2e7", "cyan": "#94e2d5", "white": "#bac2de", "brightBlack": "#585b70", "brightRed": "#f38ba8", "brightGreen": "#a6e3a1", "brightYellow": "#f9e2af", "brightBlue": "#89b4fa", "brightMagenta": "#f5c2e7", "brightCyan": "#94e2d5", "brightWhite": "#a6adc8" }
Set CursorBlink false

# Charm TUIs (huh, lipgloss) pick their color profile from these.
Env COLORTERM "truecolor"
Env TERM "xterm-256color"
# The render host may export NO_COLOR; clear it so lipgloss renders colors.
Env NO_COLOR ""

# --- Hidden setup -------------------------------------------------------
# Deterministic temp workspace, wiped first so re-renders start clean.
# The scaffold uses the same non-interactive flags as the docs tutorial.

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type "rm -rf /tmp/agore-vhs-release && mkdir -p /tmp/agore-vhs-release"
Enter
Type "cd /tmp/agore-vhs-release && git init -q -b main"
Enter
Type "agore-skill init --yes"
Enter
Type `agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."`
Enter
Type "export PS1='$ '"
Enter
Type "clear"
Enter
Show

# --- The demo -----------------------------------------------------------

Type "agore-skill lint --strict"
Enter
Wait+Screen /No lint issues/
Sleep 1s

Type "agore-skill release --skill demo-skill --snapshot --clean"
Enter
Wait+Screen /CHANGELOG/
Sleep 1.2s

Type "ls dist/"
Enter
Sleep 800ms

Type "cat dist/demo-skill_v0.0.0-snapshot_checksums.txt"
Enter
Sleep 1.2s
