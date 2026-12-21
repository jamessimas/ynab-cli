// Package plan is the read-only Plan screen: one month's category groups
// and categories with Assigned, Activity and Available, and the month's
// Ready to Assign.
package plan

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/store"
)

// Keys are the bindings the screen reacts to.
type Keys struct {
	Left, Right, Down, Up         key.Binding
	Top, Bottom, HalfDown, HalfUp key.Binding
	Toggle                        key.Binding // collapse or expand a group
}

var (
	titleStyle  = lipgloss.NewStyle().Bold(true)
	headerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	groupStyle  = lipgloss.NewStyle().Bold(true)
	cursorStyle = lipgloss.NewStyle().Reverse(true)
	negStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

// row is a group (with its categories' totals) or a category.
type row struct {
	group                         bool
	id, name                      string
	assigned, activity, available money.Milli
}

// Model is the screen state.
type Model struct {
	keys      Keys
	now       func() time.Time
	store     *store.Store
	months    []string // "yyyy-mm", oldest first
	month     int      // index into months
	collapsed map[string]bool

	rows          []row // every row of the month, collapsed ones included
	vis           []int // indexes into rows that are shown
	cur, top      int
	width, height int
}

// New returns an empty screen. now picks the month shown first.
func New(keys Keys, now func() time.Time) Model {
	if now == nil {
		now = time.Now
	}
	return Model{keys: keys, now: now}
}

// SetData shows s. The month in view is kept when s still has it; the
// first time it is the current month, or the nearest month held.
func (m Model) SetData(s *store.Store) Model {
	var shown string
	if m.store != nil && m.month < len(m.months) {
		shown = m.months[m.month]
	}
	m.store, m.months = s, s.Months()
	if shown == "" {
		shown = m.now().Format("2006-01")
	}
	// The last month not after the one wanted, else the first.
	m.month = 0
	for i, ym := range m.months {
		if ym <= shown {
			m.month = i
		}
	}
	m.build()
	return m
}

// SetSize sets the size View will be given, for paging and scrolling.
func (m Model) SetSize(width, height int) Model {
	m.width, m.height = width, height
	m.scroll()
	return m
}

// Month returns the month in view ("yyyy-mm"), or "" when there is none.
func (m Model) Month() string {
	if m.month < len(m.months) {
		return m.months[m.month]
	}
	return ""
}

// build makes the rows of the month in view. Hidden groups and categories
// are left out, and so are YNAB's internal ones: Ready to Assign is in the
// header.
func (m *Model) build() {
	m.rows = nil
	mo, ok := m.store.Month(m.Month())
	if !ok {
		m.filter()
		return
	}
	groups := m.store.Categories()
	hidden := make(map[string]bool) // per the store, which may be newer
	for _, g := range groups {
		for _, c := range g.Categories {
			hidden[c.ID] = c.Hidden
		}
	}
	byGroup := make(map[string][]row)
	for _, c := range mo.Categories {
		if c.Hidden || hidden[c.ID] || c.Internal {
			continue
		}
		byGroup[c.CategoryGroupID] = append(byGroup[c.CategoryGroupID], row{
			id: c.ID, name: c.Name, assigned: money.Milli(c.Budgeted),
			activity: money.Milli(c.Activity), available: money.Milli(c.Balance),
		})
	}
	for _, g := range groups {
		cats := byGroup[g.ID]
		if g.Hidden || len(cats) == 0 { // not g.Internal: the API marks every group internal
			continue
		}
		slices.SortFunc(cats, func(a, b row) int {
			return cmp.Or(strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)), strings.Compare(a.id, b.id))
		})
		gr := row{group: true, id: g.ID, name: g.Name}
		for _, c := range cats {
			gr.assigned += c.assigned
			gr.activity += c.activity
			gr.available += c.available
		}
		m.rows = append(m.rows, gr)
		m.rows = append(m.rows, cats...)
	}
	m.filter()
}

// filter recomputes the shown rows, leaving out categories of collapsed
// groups, and keeps the cursor on the same row when it is still shown.
func (m *Model) filter() {
	id := ""
	if m.cur < len(m.vis) && m.vis[m.cur] < len(m.rows) {
		id = m.rows[m.vis[m.cur]].id
	}
	m.vis = m.vis[:0:0]
	open := true
	for i, r := range m.rows {
		if r.group {
			open = !m.collapsed[r.id]
		}
		if r.group || open {
			m.vis = append(m.vis, i)
		}
	}
	for vi, i := range m.vis {
		if m.rows[i].id == id {
			m.cur = vi
		}
	}
	m.cur = max(0, min(m.cur, len(m.vis)-1))
	m.scroll()
}

// page is the number of rows that fit below the title and column header.
func (m *Model) page() int { return max(1, m.height-3) }

func (m *Model) scroll() {
	p := m.page()
	m.top = max(0, min(m.top, m.cur, len(m.vis)-p))
	if m.cur >= m.top+p {
		m.top = m.cur - p + 1
	}
}

// Update handles a message. Only key presses do anything.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || m.store == nil {
		return m, nil
	}
	half := max(1, m.page()/2)
	switch {
	case key.Matches(k, m.keys.Down):
		m.cur++
	case key.Matches(k, m.keys.Up):
		m.cur--
	case key.Matches(k, m.keys.Top):
		m.cur = 0
	case key.Matches(k, m.keys.Bottom):
		m.cur = len(m.vis) - 1
	case key.Matches(k, m.keys.HalfDown):
		m.cur += half
	case key.Matches(k, m.keys.HalfUp):
		m.cur -= half
	case key.Matches(k, m.keys.Left) && m.month > 0:
		m.month--
		m.build()
	case key.Matches(k, m.keys.Right) && m.month < len(m.months)-1:
		m.month++
		m.build()
	case key.Matches(k, m.keys.Toggle) && m.cur < len(m.vis) && m.rows[m.vis[m.cur]].group:
		id := m.rows[m.vis[m.cur]].id
		m.collapsed = maps.Clone(m.collapsed) // models are values; don't share
		if m.collapsed == nil {
			m.collapsed = make(map[string]bool)
		}
		m.collapsed[id] = !m.collapsed[id]
		m.filter()
	}
	m.cur = max(0, min(m.cur, len(m.vis)-1))
	m.scroll()
	return m, nil
}

// View renders the month into width x height cells: a title line with the
// month and Ready to Assign, the column header, then the rows in view.
func (m Model) View(width, height int) string {
	m.width, m.height = width, height
	m.scroll()
	lines := []string{m.title(width)}
	if len(m.months) == 0 {
		lines = append(lines, "", mutedStyle.Render("  No plan months"))
		return render(lines, width, height)
	}

	amountW := len("Available")
	for _, r := range m.rows {
		for _, v := range []money.Milli{r.assigned, r.activity, r.available} {
			amountW = max(amountW, len(money.Format(v)))
		}
	}
	nameW := max(4, width-3*(amountW+2)-1)
	lines = append(lines, "", headerStyle.Render(
		" "+fit("Category", nameW)+right("Assigned", amountW+2)+right("Activity", amountW+2)+right("Available", amountW+2)))
	if len(m.vis) == 0 {
		lines = append(lines, mutedStyle.Render("  No categories"))
	}
	for vi := m.top; vi < len(m.vis) && vi < m.top+m.page(); vi++ {
		lines = append(lines, m.renderRow(vi, nameW, amountW))
	}
	return render(lines, width, height)
}

// title is the month name with arrows for the months either side, and
// Ready to Assign on the right.
func (m Model) title(width int) string {
	name := "Plan"
	if ym := m.Month(); ym != "" {
		if t, err := time.Parse("2006-01", ym); err == nil {
			name = t.Format("January 2006")
		}
	}
	prev, next := "  ", "  "
	if m.month > 0 {
		prev = "‹ "
	}
	if m.month < len(m.months)-1 {
		next = " ›"
	}
	left := " " + prev + titleStyle.Render(name) + next
	if m.store == nil {
		return left
	}
	mo, ok := m.store.Month(m.Month())
	if !ok {
		return left
	}
	rta := money.Milli(mo.ToBeBudgeted)
	amount := money.Format(rta)
	if rta < 0 {
		amount = negStyle.Render(amount)
	}
	rightText := "Ready to Assign " + amount + " "
	gap := max(1, width-lipgloss.Width(left)-lipgloss.Width(rightText))
	return left + strings.Repeat(" ", gap) + rightText
}

func (m Model) renderRow(vi, nameW, amountW int) string {
	r := m.rows[m.vis[vi]]
	name := "   " + r.name
	if r.group {
		marker := "▾ "
		if m.collapsed[r.id] {
			marker = "▸ "
		}
		name = marker + r.name
	}
	name = fit(name, nameW)
	if vi == m.cur {
		name = cursorStyle.Render(name)
	} else if r.group {
		name = groupStyle.Render(name)
	}
	avail := right(money.Format(r.available), amountW+2)
	if r.available < 0 {
		avail = negStyle.Render(avail)
	}
	return " " + name + right(money.Format(r.assigned), amountW+2) + right(money.Format(r.activity), amountW+2) + avail
}

func render(lines []string, width, height int) string {
	return lipgloss.NewStyle().Width(width).Height(height).MaxHeight(height).MaxWidth(width).
		Render(strings.Join(lines, "\n"))
}

// right pads s on the left to w cells.
func right(s string, w int) string {
	return strings.Repeat(" ", max(0, w-lipgloss.Width(s))) + s
}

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
