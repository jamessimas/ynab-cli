// Package reconcile is the reconcile prompt: it asks for the statement
// balance and compares it with the account's cleared balance. The caller
// stages the resulting edits.
package reconcile

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
)

// Action is what a key press decided.
type Action int

// Actions.
const (
	None      Action = iota // still in the prompt
	Canceled                // esc while typing the balance
	Reconcile               // the balance matches: reconcile cleared rows
	Adjust                  // it does not: add an adjustment, then reconcile
)

var keys = struct {
	done, cancel, back, adjust key.Binding
}{
	done:   key.NewBinding(key.WithKeys("enter")),
	cancel: key.NewBinding(key.WithKeys("esc")),
	back:   key.NewBinding(key.WithKeys("b", "esc")),
	adjust: key.NewBinding(key.WithKeys("a")),
}

var (
	boxStyle   = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63")).Padding(0, 1)
	titleStyle = lipgloss.NewStyle().Bold(true)
	errStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	mutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

// Model is the prompt state.
type Model struct {
	cleared   money.Milli
	input     textinput.Model
	statement money.Milli
	mismatch  bool // the typed balance differs; choosing back or adjust
	err       string
}

// New returns a prompt for an account whose cleared balance (reconciled
// included) is cleared.
func New(cleared money.Milli) Model {
	in := textinput.New()
	in.Prompt = "Statement balance: "
	s := in.Styles()
	s.Cursor.Blink = false
	in.SetStyles(s)
	in.Focus()
	return Model{cleared: cleared, input: in}
}

// Difference is the statement balance minus the cleared balance: the
// amount of the adjustment transaction.
func (m Model) Difference() money.Milli { return m.statement - m.cleared }

// Update handles a key press and reports what it decided.
func (m Model) Update(k tea.KeyPressMsg) (Model, Action) {
	if m.mismatch {
		switch {
		case key.Matches(k, keys.adjust):
			return m, Adjust
		case key.Matches(k, keys.back):
			m.mismatch = false
		}
		return m, None
	}
	switch {
	case key.Matches(k, keys.cancel):
		return m, Canceled
	case key.Matches(k, keys.done):
		v, err := money.Parse(strings.TrimSpace(m.input.Value()))
		if err != nil {
			m.err = err.Error()
			return m, None
		}
		m.statement, m.err = v, ""
		if v == m.cleared {
			return m, Reconcile
		}
		m.mismatch = true
		return m, None
	}
	m.input, _ = m.input.Update(k)
	return m, None
}

// View renders the prompt box, at most width cells wide.
func (m Model) View(width int) string {
	inner := max(10, min(width, 60)-4)
	lines := []string{titleStyle.Render("Reconcile"), ""}
	lines = append(lines, "Cleared balance: "+money.Format(m.cleared))
	if m.mismatch {
		lines = append(lines,
			"Statement balance: "+money.Format(m.statement),
			"Difference: "+money.Format(m.Difference()),
			"",
			mutedStyle.Render("a: add an adjustment and reconcile · b: back"))
	} else {
		m.input.SetWidth(max(1, inner-lipgloss.Width(m.input.Prompt)-1))
		lines = append(lines, m.input.View())
		if m.err != "" {
			lines = append(lines, errStyle.Render(m.err))
		}
		lines = append(lines, "", mutedStyle.Render("enter: check · esc: cancel"))
	}
	return boxStyle.Width(inner + 4).Render(strings.Join(lines, "\n"))
}
