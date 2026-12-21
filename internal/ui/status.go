package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
)

// Balances is the cleared and uncleared total of the account in view.
type Balances struct {
	Cleared, Uncleared money.Milli
}

// Status holds what the status bar shows. Zero values leave a slot empty.
type Status struct {
	Balances  *Balances
	Filters   string // active register filters
	Staged    int
	Info      string // a passing message, such as "syncing…"
	LastSync  time.Time
	Err       string
	Warn      string
	RateUsed  int
	RateLimit int
}

// statusBar renders the one-line status bar, cut to width.
func statusBar(st Status, active screenID, width int) string {
	tabs := make([]string, 0, len(screenNames))
	for i, name := range screenNames {
		s := fmt.Sprintf("%d %s", i+1, name)
		if screenID(i) == active {
			tabs = append(tabs, tabActiveStyle.Render(s))
		} else {
			tabs = append(tabs, tabStyle.Render(s))
		}
	}
	parts := []string{strings.Join(tabs, "  ")}
	if st.Balances != nil {
		parts = append(parts, fmt.Sprintf("Cleared %s  Uncleared %s",
			money.Format(st.Balances.Cleared), money.Format(st.Balances.Uncleared)))
	}
	// Messages come before the counters: the bar is cut at the terminal
	// width, and a prompt or error matters more than the sync time.
	if st.Info != "" {
		parts = append(parts, st.Info)
	}
	if st.Err != "" {
		parts = append(parts, errorStyle.Render(st.Err))
	}
	if st.Warn != "" {
		parts = append(parts, warnStyle.Render(st.Warn))
	}
	if st.Filters != "" {
		parts = append(parts, st.Filters)
	}
	if st.Staged > 0 {
		parts = append(parts, fmt.Sprintf("%d staged", st.Staged))
	}
	if !st.LastSync.IsZero() {
		parts = append(parts, "synced "+st.LastSync.Format("15:04"))
	}
	if st.RateLimit > 0 {
		parts = append(parts, fmt.Sprintf("API %d/%d", st.RateUsed, st.RateLimit))
	}
	line := " " + strings.Join(parts, sepStyle.Render(" │ "))
	line = statusBarStyle.Inline(true).MaxWidth(width).Render(line)
	return line + strings.Repeat(" ", max(0, width-lipgloss.Width(line)))
}

// overlay draws box centered on top of base, both width x height.
func overlay(base, box string, width, height int) string {
	x := max(0, (width-lipgloss.Width(box))/2)
	y := max(0, (height-lipgloss.Height(box))/2)
	c := lipgloss.NewCanvas(width, height)
	c.Compose(lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		lipgloss.NewLayer(box).X(x).Y(y).Z(1),
	))
	return c.Render()
}
