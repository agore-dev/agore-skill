// Package ui holds the lipgloss theme and terminal renderers.
package ui

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

var (
	// TitleStyle is used for panel and section titles.
	TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#5A3E8E", Dark: "#C4A7F5"})
	// MutedStyle renders secondary information.
	MutedStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#6B6B6B", Dark: "#9B9B9B"})
	// PanelStyle is the bordered card used by inspect.
	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.AdaptiveColor{Light: "#B8B8B8", Dark: "#555555"}).
			Padding(0, 1)
	// SuccessStyle marks a clean result.
	SuccessStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#2F9E44")).Bold(true)
	// WarningStyle marks warnings.
	WarningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#E8A000")).Bold(true)
	// ErrorStyle marks errors.
	ErrorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#D63B3B")).Bold(true)
	// AccentStyle highlights values.
	AccentStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.AdaptiveColor{Light: "#0B7285", Dark: "#66D9E8"})
	// ErrorBadge styles the error label in the lint table.
	ErrorBadge = lipgloss.NewStyle().Foreground(lipgloss.Color("#D63B3B")).Bold(true)
	// WarningBadge styles the warning label in the lint table.
	WarningBadge = lipgloss.NewStyle().Foreground(lipgloss.Color("#E8A000")).Bold(true)
)

// FormTheme returns the huh theme used by the interactive init and create
// forms. It derives from huh's base theme and applies the brand palette:
// purple titles, cyan accents, green success states.
func FormTheme() *huh.Theme {
	t := huh.ThemeBase()
	purple := lipgloss.AdaptiveColor{Light: "#5A3E8E", Dark: "#C4A7F5"}
	accent := lipgloss.AdaptiveColor{Light: "#0B7285", Dark: "#66D9E8"}
	muted := lipgloss.AdaptiveColor{Light: "#6B6B6B", Dark: "#9B9B9B"}
	border := lipgloss.AdaptiveColor{Light: "#B8B8B8", Dark: "#555555"}
	green := lipgloss.AdaptiveColor{Light: "#2F9E44", Dark: "#40C057"}
	red := lipgloss.Color("#D63B3B")

	t.Focused.Base = t.Focused.Base.BorderForeground(border)
	t.Focused.Card = t.Focused.Base
	t.Focused.Title = t.Focused.Title.Foreground(purple).Bold(true)
	t.Focused.Description = t.Focused.Description.Foreground(muted)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(red)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(red)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(accent)
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(accent)
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(accent)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(green)
	t.Focused.SelectedPrefix = lipgloss.NewStyle().Foreground(green).SetString("✓ ")
	t.Focused.UnselectedPrefix = lipgloss.NewStyle().Foreground(muted).SetString("• ")
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(lipgloss.Color("#FFFFFF")).Background(green)
	t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(muted).Background(lipgloss.AdaptiveColor{Light: "#E8E8E8", Dark: "#3A3A3A"})
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(green)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(accent)
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(muted)

	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description
	return t
}
