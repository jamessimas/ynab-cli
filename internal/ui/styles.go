package ui

import "charm.land/lipgloss/v2"

// Styles used by the frame. Child screens get their own later.
var (
	accent = lipgloss.Color("63")
	muted  = lipgloss.Color("245")
	danger = lipgloss.Color("196")
	warn   = lipgloss.Color("214")

	statusBarStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	tabActiveStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	tabStyle       = lipgloss.NewStyle().Foreground(muted)
	sepStyle       = lipgloss.NewStyle().Foreground(muted)
	errorStyle     = lipgloss.NewStyle().Foreground(danger)
	warnStyle      = lipgloss.NewStyle().Foreground(warn)

	dialogStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(accent).
			Padding(0, 1)
	dialogTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
)
