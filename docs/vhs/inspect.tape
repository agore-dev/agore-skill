# docs/vhs/inspect.tape — records the `agore-skill inspect` context panel.
#
# What it shows:
#   `agore-skill inspect` — the colorful L1/L2/L3 budget panel with progress
#   bars and the progressive-disclosure tree for skills/demo-skill.
#
# The workspace setup (git init, `init --yes`, a scaffolded demo-skill)
# happens in the hidden section; the recording starts at the empty `$ `
# prompt. Render from the REPOSITORY ROOT (mise run docs:vhs does this) —
# see docs/vhs/README.md.
#
# Syntax note: vhs 0.12 has no `$ command` shorthand — every keystroke is
# `Type "..."` followed by `Enter`. Strings that must contain quotes use
# backtick literals, because the lexer cannot escape quotes.

Output "docs/public/demos/inspect.gif"
Output "docs/public/demos/inspect.mp4"

# --- Recording settings -------------------------------------------------

Set Width 1280
Set Height 640
Set FontSize 18
Set Framerate 24
Set TypingSpeed 50ms
Set Theme "Catppuccin Mocha"
Set CursorBlink false

# Charm TUIs (huh, lipgloss) pick their color profile from these.
Env COLORTERM "truecolor"
Env TERM "xterm-256color"

# --- Hidden setup -------------------------------------------------------
# Deterministic temp workspace, wiped first so re-renders start clean.
# A progressive demo-skill is scaffolded off-camera; inspect is the demo.

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type "rm -rf /tmp/agore-vhs-inspect && mkdir -p /tmp/agore-vhs-inspect"
Enter
Type "cd /tmp/agore-vhs-inspect && git init -q -b main"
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

Type "agore-skill inspect"
Enter
Wait+Screen /Progressive/
Sleep 4s
