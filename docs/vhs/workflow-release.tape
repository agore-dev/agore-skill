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
Set Height 640
Set FontSize 18
Set Framerate 24
Set TypingSpeed 25ms
Set Theme "Catppuccin Mocha"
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
Sleep 1.5s

Type "ls dist/"
Enter
Sleep 1s
