# docs/vhs/help.tape — records the CLI help surface.
#
# What it shows:
#   1. `agore-skill --help`        (top-level commands and global flags)
#   2. `agore-skill create --help` (one subcommand's flags)
#
# Render from the REPOSITORY ROOT (mise run docs:vhs does this):
# the tape prepends $PWD/bin to PATH and renders relative Output paths,
# so a different cwd breaks both. See docs/vhs/README.md.
#
# Syntax note: vhs 0.12 has no `$ command` shorthand — every keystroke is
# `Type "..."` followed by `Enter`. Strings that must contain quotes use
# backtick literals, because the lexer cannot escape quotes.

Output "docs/public/demos/help.gif"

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
# Clean temp workspace, binary on PATH, neutral `$ ` prompt. Nothing here
# is captured, so no home-directory paths ever appear in the recording.

Hide
Type `export PATH="$PWD/bin:$PATH"`
Enter
Type "mkdir -p /tmp/agore-vhs-help && cd /tmp/agore-vhs-help"
Enter
Type "export PS1='$ '"
Enter
Type "clear"
Enter
Show

# --- The demo -----------------------------------------------------------

Type "agore-skill --help"
Enter
Sleep 1.8s

Type "clear"
Enter
Sleep 300ms

Type "agore-skill create --help"
Enter
Sleep 2.2s
