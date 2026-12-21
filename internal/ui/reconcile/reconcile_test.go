package reconcile

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

func press(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

// run types text, then presses keys, returning the last action.
func run(m Model, text string, keys ...string) (Model, Action) {
	var a Action
	for _, r := range text {
		m, a = m.Update(press(string(r)))
	}
	for _, k := range keys {
		m, a = m.Update(press(k))
	}
	return m, a
}

func TestUpdate(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		keys     []string
		want     Action
		mismatch bool
		diff     money.Milli
		err      string
	}{
		{name: "typing", text: "12", want: None, diff: -1_234_500},
		{name: "match", text: "1,234.5", keys: []string{"enter"}, want: Reconcile},
		{name: "mismatch", text: "1300", keys: []string{"enter"}, want: None, mismatch: true, diff: 65_500},
		{name: "negative difference", text: "1000", keys: []string{"enter"}, want: None, mismatch: true, diff: -234_500},
		{name: "adjust", text: "1300", keys: []string{"enter", "a"}, want: Adjust, mismatch: true, diff: 65_500},
		{name: "back", text: "1300", keys: []string{"enter", "b"}, want: None, diff: 65_500},
		{name: "esc goes back first", text: "1300", keys: []string{"enter", "esc"}, want: None, diff: 65_500},
		{name: "then esc cancels", text: "1300", keys: []string{"enter", "esc", "esc"}, want: Canceled, diff: 65_500},
		{name: "letters in mismatch do nothing", text: "1300", keys: []string{"enter", "x"}, want: None, mismatch: true, diff: 65_500},
		{name: "bad amount", text: "1.2345", keys: []string{"enter"}, want: None, diff: -1_234_500,
			err: `invalid amount "1.2345": decimals must be 1 to 3 digits`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, a := run(New(1_234_500), tt.text, tt.keys...)
			assert.Equal(t, tt.want, a)
			assert.Equal(t, tt.mismatch, m.mismatch)
			assert.Equal(t, tt.diff, m.Difference())
			assert.Equal(t, tt.err, m.err)
		})
	}
}

func TestGolden(t *testing.T) {
	tests := []struct {
		name string
		text string
		keys []string
	}{
		{"prompt", "1300", nil},
		{"error", "abc", []string{"enter"}},
		{"mismatch", "1300", []string{"enter"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, _ := run(New(1_234_500), tt.text, tt.keys...)
			golden.Assert(t, tt.name, m.View(50))
		})
	}
}
