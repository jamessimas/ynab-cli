// Package picker is the fuzzy picker popup used for payees, categories and
// accounts: a query line over the best matches.
package picker

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/fuzzy"
)

// MaxResults is the number of matches shown.
const MaxResults = 8

// Item is one choice.
type Item struct {
	ID, Label string
}

// Choice is what the user picked. When Create is set, the user typed a new
// name (in Label) to be created; ID is empty.
type Choice struct {
	Item
	Create bool
}

// Action is what a key press did to the picker.
type Action int

// Actions.
const (
	None     Action = iota // still picking
	Done                   // enter: chosen, leave
	DoneNext               // tab: chosen, move to the next cell
	Canceled               // esc
)

var keys = struct {
	down, up, done, next, cancel key.Binding
}{
	down:   key.NewBinding(key.WithKeys("ctrl+n", "down")),
	up:     key.NewBinding(key.WithKeys("ctrl+p", "up")),
	done:   key.NewBinding(key.WithKeys("enter")),
	next:   key.NewBinding(key.WithKeys("tab")),
	cancel: key.NewBinding(key.WithKeys("esc")),
}

var (
	boxStyle    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63"))
	cursorStyle = lipgloss.NewStyle().Reverse(true)
	createStyle = lipgloss.NewStyle().Italic(true)
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

// Model is the picker state.
type Model struct {
	items   []Item
	labels  []string
	noun    string // "payee" offers to create a new one; "" does not
	input   textinput.Model
	results []Choice
	cursor  int
	moved   bool
}

// New returns a picker over items. With a non-empty noun, a query that is
// not exactly an item's label offers "Create <noun> '<query>'".
func New(items []Item, noun string) Model {
	in := textinput.New()
	in.Prompt = "› "
	s := in.Styles()
	s.Cursor.Blink = false
	in.SetStyles(s)
	in.Focus()
	m := Model{items: items, noun: noun, input: in}
	for _, it := range items {
		m.labels = append(m.labels, it.Label)
	}
	return m.match()
}

// Query returns the typed text.
func (m Model) Query() string { return m.input.Value() }

// Choice returns the highlighted choice. It reports false when nothing was
// picked: no results, or an empty query with the cursor never moved.
func (m Model) Choice() (Choice, bool) {
	if len(m.results) == 0 || (m.Query() == "" && !m.moved) {
		return Choice{}, false
	}
	return m.results[m.cursor], true
}

// Update handles a key press and reports what it did.
func (m Model) Update(k tea.KeyPressMsg) (Model, Action) {
	switch {
	case key.Matches(k, keys.done):
		return m, Done
	case key.Matches(k, keys.next):
		return m, DoneNext
	case key.Matches(k, keys.cancel):
		return m, Canceled
	case key.Matches(k, keys.down):
		m.cursor, m.moved = min(m.cursor+1, max(0, len(m.results)-1)), true
	case key.Matches(k, keys.up):
		m.cursor, m.moved = max(m.cursor-1, 0), true
	default:
		q := m.Query()
		m.input, _ = m.input.Update(k)
		if m.Query() != q {
			m = m.match()
		}
	}
	return m, None
}

// match recomputes the results for the query and puts the cursor on the
// best one.
func (m Model) match() Model {
	q := strings.TrimSpace(m.Query())
	m.results, m.cursor, m.moved = nil, 0, false
	exact := false
	for _, r := range fuzzy.Match(q, m.labels) {
		if len(m.results) == MaxResults {
			break
		}
		it := m.items[r.Index]
		exact = exact || strings.EqualFold(it.Label, q)
		m.results = append(m.results, Choice{Item: it})
	}
	if m.noun != "" && q != "" && !exact {
		if len(m.results) == MaxResults {
			m.results = m.results[:MaxResults-1]
		}
		m.results = append(m.results, Choice{Item: Item{Label: q}, Create: true})
	}
	return m
}

// View renders the popup, width cells wide: a border around the query line
// and the results.
func (m Model) View(width int) string {
	inner := max(4, width-2)
	m.input.SetWidth(max(1, inner-lipgloss.Width(m.input.Prompt)-1))
	lines := []string{m.input.View()}
	_, picked := m.Choice()
	for i, r := range m.results {
		label := r.Label
		if r.Create {
			label = fmt.Sprintf("Create %s '%s'", m.noun, r.Label)
		}
		line := fit(label, inner)
		switch {
		case i == m.cursor && picked:
			line = cursorStyle.Render(line)
		case r.Create:
			line = createStyle.Render(line)
		}
		lines = append(lines, line)
	}
	if len(m.results) == 0 {
		lines = append(lines, mutedStyle.Render(fit("no matches", inner)))
	}
	return boxStyle.Width(inner + 2).Render(strings.Join(lines, "\n"))
}

// Height returns the rendered height of the popup.
func (m Model) Height() int { return max(1, len(m.results)) + 3 }

// fit pads or cuts s to exactly w cells, ending a cut string with "…".
func fit(s string, w int) string {
	if n := lipgloss.Width(s); n <= w {
		return s + strings.Repeat(" ", w-n)
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if used+rw > w-1 {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	return b.String() + "…" + strings.Repeat(" ", max(0, w-1-used))
}
