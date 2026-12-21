package picker

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

var payees = []Item{
	{ID: "grocer", Label: "Grocer"},
	{ID: "big", Label: "Big Grocery Outlet"},
	{ID: "employer", Label: "Employer"},
	{ID: "tsav", Label: "Transfer : Savings"},
}

func press(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "ctrl+n":
		return tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}
	case "ctrl+p":
		return tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

// typeKeys types text one rune at a time, then presses any named keys.
func typeKeys(m Model, text string, names ...string) (Model, Action) {
	var a Action
	for _, r := range text {
		m, a = m.Update(press(string(r)))
	}
	for _, n := range names {
		m, a = m.Update(press(n))
	}
	return m, a
}

func TestGolden(t *testing.T) {
	m := New(payees, "payee")
	golden.Assert(t, "empty", m.View(30))
	m, _ = typeKeys(m, "gro")
	golden.Assert(t, "query", m.View(30))
	m, _ = typeKeys(m, "", "ctrl+n")
	golden.Assert(t, "moved", m.View(30))
	m, _ = typeKeys(New(payees, "payee"), "xyz")
	golden.Assert(t, "create", m.View(30))
	m, _ = typeKeys(New(payees, ""), "xyz")
	golden.Assert(t, "no_matches", m.View(30))
}

func TestChoose(t *testing.T) {
	tests := []struct {
		name       string
		noun       string
		text       string
		keys       []string
		wantAction Action
		want       Choice
		wantOK     bool
	}{
		{name: "enter picks best", text: "gro", keys: []string{"enter"}, wantAction: Done,
			want: Choice{Item: payees[0]}, wantOK: true},
		{name: "tab picks and moves on", text: "emp", keys: []string{"tab"}, wantAction: DoneNext,
			want: Choice{Item: payees[2]}, wantOK: true},
		{name: "ctrl-n moves down", text: "gro", keys: []string{"ctrl+n", "enter"}, wantAction: Done,
			want: Choice{Item: payees[1]}, wantOK: true},
		{name: "arrows move", text: "gro", keys: []string{"down", "ctrl+p", "enter"}, wantAction: Done,
			want: Choice{Item: payees[0]}, wantOK: true},
		{name: "down stops at the end", text: "gro", keys: []string{"down", "down", "down", "enter"}, wantAction: Done,
			want: Choice{Item: payees[1]}, wantOK: true},
		{name: "empty query picks nothing", keys: []string{"enter"}, wantAction: Done},
		{name: "empty query after a move picks", keys: []string{"down", "enter"}, wantAction: Done,
			want: Choice{Item: payees[1]}, wantOK: true},
		{name: "esc cancels", text: "gro", keys: []string{"esc"}, wantAction: Canceled,
			want: Choice{Item: payees[0]}, wantOK: true},
		{name: "new name offers create", noun: "payee", text: "Hardware", keys: []string{"enter"}, wantAction: Done,
			want: Choice{Item: Item{Label: "Hardware"}, Create: true}, wantOK: true},
		{name: "create is last", noun: "payee", text: "gro", keys: []string{"down", "down", "enter"}, wantAction: Done,
			want: Choice{Item: Item{Label: "gro"}, Create: true}, wantOK: true},
		{name: "exact name offers no create", noun: "payee", text: "grocer", keys: []string{"down", "enter"}, wantAction: Done,
			want: Choice{Item: payees[1]}, wantOK: true},
		{name: "no noun, no create", text: "Hardware", keys: []string{"enter"}, wantAction: Done},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, a := typeKeys(New(payees, tt.noun), tt.text, tt.keys...)
			assert.Equal(t, tt.wantAction, a)
			got, ok := m.Choice()
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMaxResults(t *testing.T) {
	var items []Item
	for _, r := range "abcdefghij" {
		items = append(items, Item{ID: string(r), Label: "Shop " + string(r)})
	}
	m, _ := typeKeys(New(items, "payee"), "shop")
	require.Len(t, m.results, MaxResults)
	assert.True(t, m.results[MaxResults-1].Create, "create replaces the last match")
	assert.Equal(t, MaxResults+3, m.Height())
}
