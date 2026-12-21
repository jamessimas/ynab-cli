package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/ui/plan"
)

// planScreen is the Plan screen: the read-only month view.
type planScreen struct{ m plan.Model }

func newPlanScreen(keys KeyMap, now func() time.Time) planScreen {
	return planScreen{plan.New(plan.Keys{
		Left: keys.Left, Right: keys.Right, Down: keys.Down, Up: keys.Up,
		Top: keys.Top, Bottom: keys.Bottom, HalfDown: keys.HalfDown, HalfUp: keys.HalfUp,
		Toggle: keys.EditSave,
	}, now)}
}

func (p planScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	var cmd tea.Cmd
	p.m, cmd = p.m.Update(msg)
	return p, cmd
}

func (p planScreen) View(width, height int) string { return p.m.View(width, height) }
func (p planScreen) CapturesInput() bool           { return false }
