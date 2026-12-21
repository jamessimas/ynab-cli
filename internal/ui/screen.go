package ui

import (
	tea "charm.land/bubbletea/v2"
)

// Screen is a child view of the root model, such as Transactions or Plan.
type Screen interface {
	// Update handles a message the root model did not consume.
	Update(msg tea.Msg) (Screen, tea.Cmd)
	// View renders the screen into exactly width x height cells.
	View(width, height int) string
	// CapturesInput reports whether the screen is taking text input (an
	// edit cell, a filter). The root then forwards every key to the screen.
	CapturesInput() bool
}
