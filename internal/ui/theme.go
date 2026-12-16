package ui

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"regexp"
	"sync/atomic"
)

var noColor atomic.Bool
var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// SetNoColor is part of the public package API.
func SetNoColor(v bool) { noColor.Store(v) }
// StripANSI is part of the public package API.
func StripANSI(s string) string {
	if noColor.Load() {
		return ansiRe.ReplaceAllString(s, "")
	}
	return s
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

func render(style lipgloss.Style, s string) string {
	if noColor.Load() {
		return s
	}
	return style.Render(s)
}
// Title is part of the public package API.
func Title(s string) string   { return render(TitleStyle, s) }
// Muted is part of the public package API.
func Muted(s string) string   { return render(MutedStyle, s) }
// Success is part of the public package API.
func Success(s string) string { return render(SuccessStyle, s) }
// Warning is part of the public package API.
func Warning(s string) string { return render(WarningStyle, s) }
// Error is part of the public package API.
func Error(s string) string   { return render(ErrorStyle, s) }
// Accent is part of the public package API.
func Accent(s string) string  { return render(AccentStyle, s) }
// FormTheme is part of the public package API.
func FormTheme() huh.Theme {
	return huh.ThemeFunc(huh.ThemeBase)
}
