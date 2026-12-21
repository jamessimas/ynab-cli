// Package accounts is the accounts pane: "All accounts", then open accounts
// grouped as in YNAB (on-plan, then tracking), each with its working
// balance.
package accounts

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
)

// Entry is one account in the pane. The "All accounts" entry has ID "".
type Entry struct {
	ID       string
	Name     string
	OnBudget bool
	Balance  money.Milli
}

// Keys are the bindings the pane reacts to.
type Keys struct {
	Down, Up, Top, Bottom key.Binding
}

// SelectedMsg reports that the selection moved to the account ID ("" for
// all accounts).
type SelectedMsg struct{ ID string }

var (
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	cursorStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	selectedStyle = lipgloss.NewStyle().Bold(true)
)

// Model is the pane state. Entries are kept in display order: all accounts,
// on-plan accounts, then tracking accounts.
type Model struct {
	keys    Keys
	entries []Entry
	cursor  int
	focused bool
}

// New returns an empty pane.
func New(keys Keys) Model { return Model{keys: keys} }

// SetEntries replaces the accounts, keeping the selection on the same ID
// when it still exists, and on all accounts otherwise. all is the "All
// accounts" entry; accounts are shown in the order given within each group.
func (m Model) SetEntries(all Entry, accts []Entry) Model {
	id := m.Selected()
	all.ID = ""
	m.entries = []Entry{all}
	for _, onBudget := range []bool{true, false} {
		for _, a := range accts {
			if a.OnBudget == onBudget {
				m.entries = append(m.entries, a)
			}
		}
	}
	return m.Select(id)
}

// Select moves the cursor to the account ID, or to all accounts when it is
// not listed.
func (m Model) Select(id string) Model {
	m.cursor = 0
	for i, e := range m.entries {
		if e.ID == id {
			m.cursor = i
		}
	}
	return m
}

// Selected returns the ID of the selected account; "" is all accounts.
func (m Model) Selected() string {
	if m.cursor < len(m.entries) {
		return m.entries[m.cursor].ID
	}
	return ""
}

// SelectedName returns the name of the selected entry.
func (m Model) SelectedName() string {
	if m.cursor < len(m.entries) {
		return m.entries[m.cursor].Name
	}
	return ""
}

// SetFocused sets whether the pane has keyboard focus.
func (m Model) SetFocused(f bool) Model {
	m.focused = f
	return m
}

// Update moves the selection. A move to another account returns a command
// that yields SelectedMsg.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || len(m.entries) == 0 {
		return m, nil
	}
	prev := m.cursor
	switch {
	case key.Matches(k, m.keys.Down):
		m.cursor = min(m.cursor+1, len(m.entries)-1)
	case key.Matches(k, m.keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(k, m.keys.Top):
		m.cursor = 0
	case key.Matches(k, m.keys.Bottom):
		m.cursor = len(m.entries) - 1
	}
	if m.cursor == prev {
		return m, nil
	}
	id := m.Selected()
	return m, func() tea.Msg { return SelectedMsg{ID: id} }
}

// View renders the pane's content into width x height cells, without a
// border. Group headers sit above the on-plan and tracking accounts.
func (m Model) View(width, height int) string {
	var lines []string
	group, cursorLine := "", 0
	for i, e := range m.entries {
		if g := groupName(e); i > 0 && g != group {
			group = g
			lines = append(lines, headerStyle.Render(fit(g, width)))
		}
		if i == m.cursor {
			cursorLine = len(lines)
		}
		lines = append(lines, m.row(i, e, width))
	}
	// Keep the cursor in view by dropping lines from the top.
	if extra := len(lines) - height; extra > 0 {
		lines = lines[min(extra, max(0, cursorLine-height+1)):]
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	return lipgloss.NewStyle().Width(width).Height(height).Render(strings.Join(lines, "\n"))
}

func groupName(e Entry) string {
	if e.OnBudget {
		return "Plan"
	}
	return "Tracking"
}

// row renders one entry: a marker, the name and the balance right-aligned.
func (m Model) row(i int, e Entry, width int) string {
	marker := "  "
	if i == m.cursor {
		marker = "> "
	}
	bal := money.Format(e.Balance)
	nameW := max(0, width-len(marker)-len(bal)-1)
	s := marker + fit(e.Name, nameW) + " " + bal
	switch {
	case i == m.cursor && m.focused:
		return cursorStyle.Render(s)
	case i == m.cursor:
		return selectedStyle.Render(s)
	}
	return s
}

// fit pads or cuts s to exactly w cells, ending a cut string with "…".
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	sw := lipgloss.Width(s)
	if sw <= w {
		return s + strings.Repeat(" ", w-sw)
	}
	r := []rune(s)
	for lipgloss.Width(string(r))+1 > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
