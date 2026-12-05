# docs/vhs/create.tape — records the interactive `agore-skill create` TUI.
#
# What it shows:
#   1. `agore-skill create` opens the huh form (name / what / when / template)
#   2. Real keystroke interaction: typed answers, Enter to advance,
#      arrow keys moving the template selection
#   3. The "✓ Created skills/demo-skill" confirmation and the generated tree
#
# The workspace setup (git init, `init --yes`) happens in the hidden section;
# the recording starts at the empty `$ ` prompt. Render from the REPOSITORY
# ROOT (mise run docs:vhs does this) — see docs/vhs/README.md.
#
# Syntax note: vhs 0.12 has no `$ command` shorthand — every keystroke is
# `Type "..."` followed by `Enter`. Strings that must contain quotes use
# backtick literals, because the lexer cannot escape quotes.

Output "docs/public/demos/create.gif"
Output "docs/public/demos/create.mp4"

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
# `init --yes` stays hidden: the demo is the create form, not init.

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type "rm -rf /tmp/agore-vhs-create && mkdir -p /tmp/agore-vhs-create"
Enter
Type "cd /tmp/agore-vhs-create && git init -q -b main"
Enter
Type "agore-skill init --yes"
Enter
Type "export PS1='$ '"
Enter
Type "clear"
Enter
Show

# --- The demo -----------------------------------------------------------

Type "agore-skill create"
Enter
Wait+Screen /Skill Name/
Sleep 1.5s

# Skill name — the input starts focused.
Type "demo-skill"
Enter
Sleep 800ms

Type "Generate review checklists from a pull request"
Enter
Sleep 800ms

Type "Use when the agent is asked to review a change"
Enter
Sleep 800ms

# Template select: move the highlight down and back so the movement is
# visible, then submit with the default `progressive` template.
Down
Sleep 400ms
Up
Sleep 400ms
Enter

Wait+Screen /Created/
Sleep 1.2s

# Show the generated tree.
Type "find skills -type f | sort"
Enter
Sleep 2s
