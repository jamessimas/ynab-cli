package ui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui/accounts"
)

// accountsWidth is the outer width of the accounts pane.
const accountsWidth = 30

// transactions is the Transactions screen: the accounts pane and the
// register. The register is a placeholder until it is built.
type transactions struct {
	keys          KeyMap
	accts         accounts.Model
	focusAccounts bool
	store         *store.Store
	log           *stage.Log
	overlay       stage.Overlay // the selected account's view, staged edits applied
}

func newTransactions(keys KeyMap) transactions {
	return transactions{
		keys: keys,
		accts: accounts.New(accounts.Keys{
			Down: keys.Down, Up: keys.Up, Top: keys.Top, Bottom: keys.Bottom,
		}),
	}
}

// setData shows the store through the log. accountID selects the account
// on first load; afterwards the current selection is kept.
func (t transactions) setData(s *store.Store, l *stage.Log, accountID string) transactions {
	first := t.store == nil
	t.store, t.log = s, l
	var entries []accounts.Entry
	for _, a := range s.Accounts() {
		entries = append(entries, accounts.Entry{
			ID: a.ID, Name: a.Name, OnBudget: a.OnBudget,
			Balance: stage.View(s, l, a.ID).Working,
		})
	}
	all := accounts.Entry{Name: "All accounts", Balance: stage.View(s, l, "").Working}
	t.accts = t.accts.SetEntries(all, entries)
	if first {
		t.accts = t.accts.Select(accountID)
	}
	return t.selected()
}

// selected recomputes the view of the selected account.
func (t transactions) selected() transactions {
	if t.store != nil {
		t.overlay = stage.View(t.store, t.log, t.accts.Selected())
	}
	return t
}

func (t transactions) CapturesInput() bool { return false }

func (t transactions) Update(msg tea.Msg) (Screen, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && key.Matches(k, t.keys.SwitchPane) {
		t.focusAccounts = !t.focusAccounts
		return t, nil
	}
	if t.focusAccounts {
		var cmd tea.Cmd
		t.accts, cmd = t.accts.Update(msg)
		return t, cmd
	}
	return t, nil
}

func (t transactions) View(width, height int) string {
	aw := min(accountsWidth, width/2)
	left := frame("Accounts", t.accts.SetFocused(t.focusAccounts).View(aw-2, height-2), aw, height, t.focusAccounts)
	rw := width - aw
	body := center(tabStyle.Render(fmt.Sprintf("%d transactions", len(t.overlay.Transactions))), rw-2, height-2)
	right := frame(t.accts.SelectedName(), body, rw, height, !t.focusAccounts)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// frame draws a width x height box around body with title in its top
// border. body must already be (width-2) x (height-2).
func frame(title, body string, width, height int, focused bool) string {
	color := muted
	if focused {
		color = accent
	}
	b := lipgloss.NormalBorder()
	t := " " + title + " "
	if lipgloss.Width(t) > width-3 {
		t = ""
	}
	top := lipgloss.NewStyle().Foreground(color).Render(
		b.TopLeft + t + strings.Repeat(b.Top, max(0, width-2-lipgloss.Width(t))) + b.TopRight)
	rest := lipgloss.NewStyle().
		Border(b, false, true, true, true).
		BorderForeground(color).
		Render(lipgloss.NewStyle().Width(width - 2).Height(height - 2).MaxHeight(height - 2).Render(body))
	return top + "\n" + rest
}
