package accounts

import (
	"testing"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

var keys = Keys{
	Down:   key.NewBinding(key.WithKeys("j")),
	Up:     key.NewBinding(key.WithKeys("k")),
	Top:    key.NewBinding(key.WithKeys("g")),
	Bottom: key.NewBinding(key.WithKeys("G")),
}

// testModel lists accounts out of group order to check the grouping.
func testModel() Model {
	return New(keys).SetEntries(Entry{Name: "All accounts", Balance: 364_030_330}, []Entry{
		{ID: "chk", Name: "Checking", OnBudget: true, Balance: 4_210_330},
		{ID: "house", Name: "House", Balance: 350_000_000},
		{ID: "sav", Name: "Savings with a very long name", OnBudget: true, Balance: 10_000_000},
		{ID: "visa", Name: "Visa", OnBudget: true, Balance: -180_000},
	})
}

func press(k string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

func TestGolden(t *testing.T) {
	m := testModel().Select("chk")
	golden.Assert(t, "focused", m.SetFocused(true).View(28, 8))
	golden.Assert(t, "unfocused", m.SetFocused(false).View(28, 8))
	golden.Assert(t, "scrolled", m.Select("house").SetFocused(true).View(28, 4))
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		keys    []string
		want    string
		wantMsg bool
	}{
		{name: "j moves down", from: "", keys: []string{"j"}, want: "chk", wantMsg: true},
		{name: "groups are ordered", from: "visa", keys: []string{"j"}, want: "house", wantMsg: true},
		{name: "k moves up", from: "chk", keys: []string{"k"}, want: "", wantMsg: true},
		{name: "k stops at top", from: "", keys: []string{"k"}, want: ""},
		{name: "j stops at bottom", from: "house", keys: []string{"j"}, want: "house"},
		{name: "G goes to bottom", from: "", keys: []string{"G"}, want: "house", wantMsg: true},
		{name: "g goes to top", from: "visa", keys: []string{"g"}, want: "", wantMsg: true},
		{name: "other keys do nothing", from: "chk", keys: []string{"x"}, want: "chk"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := testModel().Select(tt.from)
			var cmd tea.Cmd
			for _, k := range tt.keys {
				m, cmd = m.Update(press(k))
			}
			assert.Equal(t, tt.want, m.Selected())
			if !tt.wantMsg {
				assert.Nil(t, cmd)
				return
			}
			require.NotNil(t, cmd)
			assert.Equal(t, SelectedMsg{ID: tt.want}, cmd())
		})
	}
}

func TestSetEntriesKeepsSelection(t *testing.T) {
	m := testModel().Select("visa")
	m = m.SetEntries(Entry{Name: "All accounts"}, []Entry{{ID: "visa", Name: "Visa", OnBudget: true}})
	assert.Equal(t, "visa", m.Selected())
	assert.Equal(t, "Visa", m.SelectedName())

	m = m.SetEntries(Entry{Name: "All accounts"}, nil)
	assert.Equal(t, "", m.Selected(), "a removed account falls back to all accounts")
	assert.Equal(t, "All accounts", m.SelectedName())
}

func TestSelectUnknown(t *testing.T) {
	assert.Equal(t, "", testModel().Select("nope").Selected())
}
