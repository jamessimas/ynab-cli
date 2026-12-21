package plan

import (
	"testing"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

func b(keys ...string) key.Binding { return key.NewBinding(key.WithKeys(keys...)) }

var testKeys = Keys{
	Left: b("h"), Right: b("l"), Down: b("j"), Up: b("k"),
	Top: b("g"), Bottom: b("G"), HalfDown: b("ctrl+d"), HalfUp: b("ctrl+u"),
	Toggle: b("enter"),
}

var testNow = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

const testW, testH = 80, 12

func press(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "ctrl+d", "ctrl+u":
		return tea.KeyPressMsg{Code: rune(name[5]), Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}

func newModel(t *testing.T, now time.Time) Model {
	t.Helper()
	s, err := store.Load("testdata", "plan-p")
	require.NoError(t, err)
	return New(testKeys, func() time.Time { return now }).SetSize(testW, testH).SetData(s)
}

func keys(m Model, names ...string) Model {
	for _, n := range names {
		m, _ = m.Update(press(n))
	}
	return m
}

// names returns the names of the shown rows.
func names(m Model) []string {
	var out []string
	for _, i := range m.vis {
		out = append(out, m.rows[i].name)
	}
	return out
}

func TestGolden(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{"december", nil},
		{"november", []string{"h"}},
		{"collapsed", []string{"enter", "G"}},
		{"empty_month", []string{"l"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := keys(newModel(t, testNow), tt.keys...)
			golden.Assert(t, tt.name, m.View(testW, testH))
		})
	}
}

func TestRows(t *testing.T) {
	m := newModel(t, testNow)
	assert.Equal(t, "2026-12", m.Month())
	assert.Equal(t, []string{"Bills", "Electric", "Rent", "Everyday", "Dining Out", "Groceries"}, names(m),
		"hidden, internal and hidden-group categories left out; sorted by name")
	g := m.rows[3]
	assert.True(t, g.group)
	assert.Equal(t, []money.Milli{525_500, -534_200, 41_300}, []money.Milli{g.assigned, g.activity, g.available},
		"a group shows its categories' totals")
}

func TestStartMonth(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want string
	}{
		{"current month", testNow, "2026-12"},
		{"after the last month", time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), "2027-01"},
		{"before the first month", time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), "2026-11"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, newModel(t, tt.now).Month())
		})
	}
}

func TestKeys(t *testing.T) {
	tests := []struct {
		name      string
		keys      []string
		wantMonth string
		wantCur   int
	}{
		{name: "j moves down", keys: []string{"j", "j"}, wantMonth: "2026-12", wantCur: 2},
		{name: "k stops at top", keys: []string{"k"}, wantMonth: "2026-12", wantCur: 0},
		{name: "G and g", keys: []string{"G"}, wantMonth: "2026-12", wantCur: 5},
		{name: "g goes to top", keys: []string{"G", "g"}, wantMonth: "2026-12", wantCur: 0},
		{name: "j stops at bottom", keys: []string{"G", "j"}, wantMonth: "2026-12", wantCur: 5},
		{name: "ctrl-d half page", keys: []string{"ctrl+d"}, wantMonth: "2026-12", wantCur: 2},
		{name: "ctrl-u half page", keys: []string{"G", "ctrl+u"}, wantMonth: "2026-12", wantCur: 3},
		{name: "h goes back a month", keys: []string{"h"}, wantMonth: "2026-11"},
		{name: "h stops at the first month", keys: []string{"h", "h"}, wantMonth: "2026-11"},
		{name: "l goes forward", keys: []string{"l"}, wantMonth: "2027-01"},
		{name: "l stops at the last month", keys: []string{"l", "l"}, wantMonth: "2027-01"},
		{name: "cursor stays on its row across months", keys: []string{"j", "j", "h"}, wantMonth: "2026-11", wantCur: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(t, testNow).SetSize(testW, 8) // 5 rows: half page is 2
			m = keys(m, tt.keys...)
			assert.Equal(t, tt.wantMonth, m.Month())
			assert.Equal(t, tt.wantCur, m.cur)
		})
	}
}

func TestCollapse(t *testing.T) {
	m := keys(newModel(t, testNow), "enter")
	assert.Equal(t, []string{"Bills", "Everyday", "Dining Out", "Groceries"}, names(m))
	m = keys(m, "h")
	assert.Equal(t, []string{"Bills", "Everyday", "Dining Out", "Groceries"}, names(m), "stays collapsed in other months")
	m = keys(m, "j", "j", "enter")
	assert.Equal(t, []string{"Bills", "Everyday", "Dining Out", "Groceries"}, names(m), "enter on a category does nothing")
	m = keys(m, "g", "enter")
	assert.Len(t, names(m), 6)
}

func TestSetDataKeepsMonth(t *testing.T) {
	m := keys(newModel(t, testNow), "h")
	s, err := store.Load("testdata", "plan-p")
	require.NoError(t, err)
	assert.Equal(t, "2026-11", m.SetData(s).Month())
}

func TestNoData(t *testing.T) {
	m := New(testKeys, nil)
	m, _ = m.Update(press("j"))
	assert.Contains(t, m.View(40, 5), "No plan months")
}
