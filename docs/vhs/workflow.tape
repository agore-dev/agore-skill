# docs/vhs/workflow.tape — the full workflow end to end:
# init → create → inspect → lint → release (snapshot).
#
# This is the MASTER tape. docs/vhs/split.py cuts it into one recording per
# command (workflow-init, workflow-create, …) at the `# @segment <name>`
# markers; each generated tape re-runs the previous commands hidden, so every
# clip starts at a clean `$ ` prompt with the workspace in the right state.
# The tutorial embeds the per-command clips. Rendering the master itself
# (vhs docs/vhs/workflow.tape) yields workflow-full.* — the whole flow in one
# take — but `mise run docs:vhs` only renders the segments.
#
# The commands are exactly the ones the first-skill tutorial teaches. If a
# command line or its output changes, re-render and eyeball the frames.
#
# Render from the REPOSITORY ROOT (mise run docs:vhs does this) — see
# docs/vhs/README.md for the conventions (PATH pattern, prompt, colors).

Output "docs/public/demos/workflow-full.gif"
Output "docs/public/demos/workflow-full.mp4"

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
# `init` is a visible segment here, so setup stops at a bare git repo.

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type "rm -rf /tmp/agore-vhs-workflow && mkdir -p /tmp/agore-vhs-workflow"
Enter
Type "cd /tmp/agore-vhs-workflow && git init -q -b main"
Enter
Type "export PS1='$ '"
Enter
Type "clear"
Enter
Show

# --- The workflow ---------------------------------------------------------
# One `# @segment <name>` marker per command; split.py cuts here.

# @segment init
Type "agore-skill init --yes"
Enter
Wait+Screen /Created/
Sleep 1.5s

# @segment create
Type `agore-skill create demo-skill -t progressive -d "Use when testing agore-skill lifecycle tools and progressive disclosure."`
Enter
Wait+Screen /Created/
Sleep 1.5s

# @segment inspect
Type "agore-skill inspect"
Enter
Wait+Screen /Progressive Disclosure/
Sleep 2.5s

# @segment lint
Type "agore-skill lint --strict"
Enter
Wait+Screen /No lint issues/
Sleep 1.5s

# @segment release
Type "agore-skill release --skill demo-skill --snapshot --clean"
Enter
Wait+Screen /CHANGELOG/
Sleep 2s
Type "ls dist/"
Enter
Sleep 1.5s
