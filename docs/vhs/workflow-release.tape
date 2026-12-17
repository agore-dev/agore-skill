# docs/vhs/workflow-release.tape — records a snapshot-only `agore-skill release`.
#
# What it shows:
#   1. `agore-skill release --skill demo-skill --snapshot --clean`
#      — SNAPSHOT ONLY, nothing is published anywhere
#   2. `ls dist/` with the archives, checksums and changelog
#
# The workspace setup (git init, `init --yes`, a scaffolded demo-skill)
# happens in the hidden section; the recording starts at the empty `$ `
# prompt. Render from the REPOSITORY ROOT (mise run docs:vhs does this) —
# see docs/vhs/README.md.
#
# Syntax note: vhs 0.12 has no `$ command` shorthand — every keystroke is
# `Type "..."` followed by `Enter`. Strings that must contain quotes use
# backtick literals, because the lexer cannot escape quotes.

Output "docs/public/demos/workflow-release.gif"

# --- Recording settings -------------------------------------------------

Set Width 1280
Set Height 460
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
# Shared workspace: every workflow-*.tape wipes and rebuilds the same
# directory, so clips can be rendered in any order. This clip needs an
# initialized workspace with a scaffolded demo-skill.

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type "rm -rf /tmp/agore-vhs-workflow && mkdir -p /tmp/agore-vhs-workflow"
Enter
Type "cd /tmp/agore-vhs-workflow && git init -q -b main"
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

Type "agore-skill release --skill demo-skill --snapshot --clean"
Enter
Wait+Screen /CHANGELOG/
Sleep 1s

Type "ls dist/"
Enter
Sleep 800ms
