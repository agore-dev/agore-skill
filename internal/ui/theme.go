// Package ui holds the lipgloss theme and terminal renderers.
package ui

import "github.com/charmbracelet/lipgloss"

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
