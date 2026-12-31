package ui

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"regexp"
	"strings"
	"unicode"
)

var ansiSequenceRe = regexp.MustCompile(`\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[PX^_][^\x1b]*\x1b\\)`)

// Renderer encapsulates per-application UI state (color mode and progress
// bar model) so rendering does not rely on mutable package globals.
type Renderer struct {
	noColor bool
	bar     progressModel
}

// NewRenderer constructs a Renderer with default styling.
func NewRenderer() *Renderer {
	return &Renderer{bar: newProgressModel()}
}

// SetNoColor toggles ANSI color output for this renderer.
func (r *Renderer) SetNoColor(v bool) { r.noColor = v }

// NoColor reports whether color output is disabled.
func (r *Renderer) NoColor() bool { return r != nil && r.noColor }

// StripANSI removes ANSI escape sequences when no-color mode is active.
func (r *Renderer) StripANSI(s string) string {
	if r != nil && r.noColor {
		return ansiSequenceRe.ReplaceAllString(s, "")
	}
	return s
}

// SanitizeText strips all ESC sequences (CSI/OSC/DCS/APC) and illegal control
// characters from untrusted text before rendering.
func SanitizeText(s string) string {
	s = ansiSequenceRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\x1b", "")
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\t' {
			b.WriteRune(r)
			continue
		}
		if r == '\r' {
			continue
		}
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// TitleStyle and the other exported styles define the UI palette.
var (
	TitleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#C4A7F5"))
	MutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#9B9B9B"))
	PanelStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("#555555")).Padding(0, 1)
	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#2F9E44")).Bold(true)
	WarningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E8A000")).Bold(true)
	ErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#D63B3B")).Bold(true)
	AccentStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#66D9E8"))
	ErrorBadge   = lipgloss.NewStyle().Foreground(lipgloss.Color("#D63B3B")).Bold(true)
	WarningBadge = lipgloss.NewStyle().Foreground(lipgloss.Color("#E8A000")).Bold(true)
)

func (r *Renderer) render(style lipgloss.Style, s string) string {
	if r != nil && r.noColor {
		return s
	}
	return style.Render(s)
}

// Title renders a title.
func (r *Renderer) Title(s string) string { return r.render(TitleStyle, s) }

// Muted renders muted text.
func (r *Renderer) Muted(s string) string { return r.render(MutedStyle, s) }

// Success renders success text.
func (r *Renderer) Success(s string) string { return r.render(SuccessStyle, s) }

// Warning renders warning text.
func (r *Renderer) Warning(s string) string { return r.render(WarningStyle, s) }

// Error renders error text.
func (r *Renderer) Error(s string) string { return r.render(ErrorStyle, s) }

// Accent renders accent text.
func (r *Renderer) Accent(s string) string { return r.render(AccentStyle, s) }

// FormTheme returns the form theme for this renderer.
func (r *Renderer) FormTheme() huh.Theme {
	if r == nil || !r.noColor {
		return huh.ThemeFunc(huh.ThemeBase)
	}
	return huh.ThemeFunc(func(isDark bool) *huh.Styles {
		styles := huh.ThemeBase(isDark)
		plain := lipgloss.NewStyle()
		styles.Focused.FocusedButton = plain
		styles.Focused.BlurredButton = plain
		styles.Focused.TextInput.Placeholder = plain
		styles.Blurred.FocusedButton = plain
		styles.Blurred.BlurredButton = plain
		styles.Blurred.TextInput.Placeholder = plain
		return styles
	})
}
