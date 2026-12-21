package ui

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui/accounts"
	"github.com/jamessimas/ynab-cli/internal/ui/register"
)

// accountsWidth is the widest the accounts pane gets; it narrows on small
// terminals to leave room for the register.
const accountsWidth = 30

// transactions is the Transactions screen: the accounts pane and the
// register.
type transactions struct {
	keys          KeyMap
	accts         accounts.Model
	reg           register.Model
	focusAccounts bool
	store         *store.Store
	log           *stage.Log
}

func newTransactions(keys KeyMap, dateFormat string, now func() time.Time) transactions {
	return transactions{
		keys: keys,
		accts: accounts.New(accounts.Keys{
			Down: keys.Down, Up: keys.Up, Top: keys.Top, Bottom: keys.Bottom,
		}),
		reg: register.New(register.Keys{
			Left: keys.Left, Down: keys.Down, Up: keys.Up, Right: keys.Right,
			Top: keys.Top, Bottom: keys.Bottom, HalfDown: keys.HalfDown, HalfUp: keys.HalfUp,
			Edit: keys.Edit, Add: keys.Add, Cleared: keys.Cleared, Flag: keys.Flag,
			Approve: keys.Approve, Delete: keys.Delete, Select: keys.Select,
			Split: keys.Split, Reconcile: keys.Reconcile,
			Filter: keys.Filter, Outstanding: keys.Outstanding,
			Save: keys.EditSave, Discard: keys.EditDiscard, Next: keys.EditNext,
			Yes: keys.Yes, No: keys.No,
		}, dateFormat, now),
	}
}

// setData shows the store through the log. accountID selects the account
// on first load; afterwards the current selection is kept.
func (t transactions) setData(s *store.Store, l *stage.Log, accountID string) transactions {
	first := t.store == nil
	t.store, t.log = s, l
	t = t.balancesChanged()
	if first {
		t.accts = t.accts.Select(accountID)
	}
	return t.selected()
}

// balancesChanged recomputes the accounts pane's balances.
func (t transactions) balancesChanged() transactions {
	var entries []accounts.Entry
	for _, a := range t.store.Accounts() {
		entries = append(entries, accounts.Entry{
			ID: a.ID, Name: a.Name, OnBudget: a.OnBudget,
			Balance: stage.View(t.store, t.log, a.ID).Working,
		})
	}
	all := accounts.Entry{Name: "All accounts", Balance: stage.View(t.store, t.log, "").Working}
	t.accts = t.accts.SetEntries(all, entries)
	return t
}

// selected shows the selected account in the register.
func (t transactions) selected() transactions {
	if t.store != nil {
		t.reg = t.reg.SetData(t.store, t.log, t.accts.Selected())
	}
	return t
}

// layout returns the outer widths of the accounts pane and the register.
func layout(width int) (aw, rw int) {
	aw = min(accountsWidth, max(20, width/4), width/2)
	return aw, width - aw
}

// setSize tells the register its size inside a width x height screen.
func (t transactions) setSize(width, height int) transactions {
	_, rw := layout(width)
	t.reg = t.reg.SetSize(rw-2, height-2)
	return t
}

func (t transactions) CapturesInput() bool { return !t.focusAccounts && t.reg.CapturesInput() }

func (t transactions) Update(msg tea.Msg) (Screen, tea.Cmd) {
	var cmd tea.Cmd
	switch k, ok := msg.(tea.KeyPressMsg); {
	case t.CapturesInput():
		t.reg, cmd = t.reg.Update(msg)
	case ok && key.Matches(k, t.keys.SwitchPane):
		t.focusAccounts = !t.focusAccounts
	case t.focusAccounts:
		t.accts, cmd = t.accts.Update(msg)
	default:
		t.reg, cmd = t.reg.Update(msg)
	}
	return t, cmd
}

func (t transactions) View(width, height int) string {
	aw, rw := layout(width)
	left := frame("Accounts", t.accts.SetFocused(t.focusAccounts).View(aw-2, height-2), aw, height, t.focusAccounts)
	right := frame(t.accts.SelectedName(), t.reg.View(rw-2, height-2), rw, height, !t.focusAccounts)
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
