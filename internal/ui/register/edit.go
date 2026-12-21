package register

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/ui/picker"
)

// walk is the order tab moves through editable cells.
var walk = []int{colDate, colPayee, colCategory, colMemo, colOutflow, colInflow}

// editor is a text cell being edited.
type editor struct {
	col   int
	key   string // the row's key
	orig  string
	input textinput.Model
}

type pickKind int

const (
	pickPayee pickKind = iota
	pickCategory
	pickAccount // the account of a new row, when all accounts are shown
)

// picking is a payee, category or account picker open on a cell.
type picking struct {
	kind pickKind
	col  int
	key  string // the row's key
	p    picker.Model
}

func newInput(v string) textinput.Model {
	in := textinput.New()
	in.Prompt = ""
	s := in.Styles()
	s.Cursor.Blink = false
	in.SetStyles(s)
	in.SetValue(v)
	in.CursorEnd()
	in.Focus()
	return in
}

func (m *Model) today() string { return m.now().Format(isoDate) }

// rowByKey returns the row with key, or nil. A transaction's id is its
// parent row's key.
func (m *Model) rowByKey(key string) *row {
	for i := range m.rows {
		if m.rows[i].key == key {
			return &m.rows[i]
		}
	}
	return nil
}

// blocked returns why col of r can't be edited, or "". The API cannot
// change an existing split's date, amount or lines, so only its Memo (and
// Flag, Cleared and Approved, which are not edited here) can change. A new
// split takes categories on its lines, and the date and payee on its
// parent.
func blocked(r *row, col int) string {
	switch {
	case !r.split && !r.child:
		return ""
	case !r.local():
		if !r.child && col == colMemo {
			return ""
		}
		return "split amounts can't be edited"
	case r.child && (col == colDate || col == colPayee):
		return "edit the date and payee on the split's top row"
	case !r.child && col == colCategory:
		return "set categories on the split's lines"
	}
	return ""
}

// startEdit opens an editor or picker on col of the cursor row. Flag and
// Cleared cells act like f and c.
func (m Model) startEdit(col int) (Model, tea.Cmd) {
	r := m.curRow()
	switch {
	case r == nil:
		return m, nil
	case col == colFlag:
		return m.openFlagMenu()
	case col == colCleared:
		return m.toggleCleared()
	case !m.canEdit():
		return m, nil
	}
	if why := blocked(r, col); why != "" {
		m.setMsg(why, true)
		return m, nil
	}
	m.col = col
	switch col {
	case colPayee:
		m.pick = &picking{kind: pickPayee, col: col, key: r.key, p: picker.New(m.payeeItems(r), "payee")}
	case colCategory:
		m.pick = &picking{kind: pickCategory, col: col, key: r.key, p: picker.New(m.categoryItems(), "")}
	default:
		v := map[int]string{colDate: r.date, colMemo: r.memo, colOutflow: r.outflow, colInflow: r.inflow}[col]
		m.edit = &editor{col: col, key: r.key, orig: v, input: newInput(v)}
	}
	return m, nil
}

// editKey handles a key while a text cell is open: enter saves, tab saves
// and moves on, esc discards. An invalid value keeps the editor open.
func (m Model) editKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	e := *m.edit
	save, next := key.Matches(k, m.keys.Save), key.Matches(k, m.keys.Next)
	switch {
	case key.Matches(k, m.keys.Discard):
		m.edit = nil
		return m, m.dropNew(e.key)
	case save || next:
		p, err := m.parse(e)
		if err != nil {
			m.setMsg(err.Error(), true)
			return m, nil
		}
		m.edit = nil
		cmd := m.save(e.key, p)
		if next {
			return m.next(e.col, e.key, cmd)
		}
		return m, cmd
	}
	e.input, _ = e.input.Update(k)
	m.edit = &e
	return m, nil
}

// parse turns the editor's text into a patch; nil when nothing changed.
func (m *Model) parse(e editor) (*stage.Patch, error) {
	v := strings.TrimSpace(e.input.Value())
	r := m.rowByKey(e.key)
	if r == nil || v == strings.TrimSpace(e.orig) {
		return nil, nil
	}
	switch e.col {
	case colDate:
		d, err := time.Parse(m.dateFormat, v)
		if err != nil {
			return nil, fmt.Errorf("invalid date %q: use the format %s", v, m.dateSample())
		}
		iso := d.Format(isoDate)
		if iso > m.today() {
			return nil, errors.New("date can't be in the future")
		}
		if iso == r.isoDate {
			return nil, nil
		}
		return &stage.Patch{Date: &iso}, nil
	case colMemo:
		if r.child {
			return m.linePatch(r, func(l *stage.NewSubTx) { l.Memo = v }), nil
		}
		return &stage.Patch{Memo: &v}, nil
	}
	var a money.Milli
	if v != "" {
		var err error
		if a, err = money.Parse(v); err != nil {
			return nil, err
		}
	}
	if a < 0 {
		return nil, errors.New("amount can't be negative")
	}
	amt := int64(a)
	if e.col == colOutflow {
		amt = -amt
	}
	if amt == r.amount {
		return nil, nil
	}
	if r.child {
		return m.linePatch(r, func(l *stage.NewSubTx) { l.Amount = amt }), nil
	}
	// One signed amount: saving one column zeroes the other.
	return &stage.Patch{Amount: &amt}, nil
}

// linePatch returns a patch setting the lines of child r's split, with r's
// line changed by f.
func (m *Model) linePatch(r *row, f func(*stage.NewSubTx)) *stage.Patch {
	lines := slices.Clone(m.rowByKey(r.id).lines)
	f(&lines[r.sub])
	return &stage.Patch{SubTransactions: &lines}
}

// save stages p for the transaction of the row with key. A saved change
// makes a new row "touched".
func (m *Model) save(key string, p *stage.Patch) tea.Cmd {
	r := m.rowByKey(key)
	if p == nil || r == nil {
		return nil
	}
	if r.id == m.newID {
		m.newID = ""
	}
	return m.stage(update(r.id, *p))
}

// next opens the cell after col in the tab walk, on the same row. It stops
// after Inflow, or when the row is no longer under the cursor.
func (m Model) next(col int, key string, cmd tea.Cmd) (Model, tea.Cmd) {
	r := m.curRow()
	if r == nil || r.key != key {
		return m, cmd
	}
	for _, c := range walk {
		if c > col && blocked(r, c) == "" {
			m2, cmd2 := m.startEdit(c)
			return m2, tea.Batch(cmd, cmd2)
		}
	}
	return m, cmd
}

// dropNew removes id when it is a just-added row with no change saved.
func (m *Model) dropNew(id string) tea.Cmd {
	if id == "" || id != m.newID {
		return nil
	}
	m.newID = ""
	ops := m.log.Ops()
	if n := len(ops); n == 0 || ops[n-1].Kind != stage.Create || ops[n-1].TxID != id {
		return nil
	}
	m.log.Undo()
	m.refresh()
	return changed
}

// pickKey handles a key while a picker is open.
func (m Model) pickKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	pk := *m.pick
	var a picker.Action
	pk.p, a = pk.p.Update(k)
	switch a {
	case picker.None:
		m.pick = &pk
		return m, nil
	case picker.Canceled:
		m.pick = nil
		return m, m.dropNew(pk.key)
	}
	m.pick = nil
	choice, ok := pk.p.Choice()
	if pk.kind == pickAccount {
		if !ok {
			return m, nil
		}
		return m.createIn(choice.ID)
	}
	var cmd tea.Cmd
	if ok {
		cmd = m.save(pk.key, m.choicePatch(pk, choice))
	}
	if a == picker.DoneNext {
		return m.next(pk.col, pk.key, cmd)
	}
	return m, cmd
}

// choicePatch turns a picked payee or category into a patch; nil when
// nothing changes. A transfer to a plan account clears the category, as
// such transfers have none.
func (m *Model) choicePatch(pk picking, c picker.Choice) *stage.Patch {
	r := m.rowByKey(pk.key)
	if r == nil {
		return nil
	}
	_, pending := m.ov.PayeeNames[r.id]
	switch {
	case pk.kind == pickCategory && c.ID == r.categoryID:
		return nil
	case pk.kind == pickCategory && r.child:
		return m.linePatch(r, func(l *stage.NewSubTx) { l.CategoryID = c.ID })
	case pk.kind == pickCategory:
		return &stage.Patch{CategoryID: &c.ID}
	case c.Create:
		return &stage.Patch{PayeeName: &c.Label}
	case c.ID == r.payeeID && !pending:
		return nil
	}
	p := &stage.Patch{PayeeID: &c.ID}
	if t := m.payees[c.ID].transferAccount; t != "" && m.onPlan[t] && r.categoryID != "" {
		none := ""
		p.CategoryID = &none
	}
	return p
}

// payeeItems lists payees for r: transfer payees of open accounts other
// than r's own included.
func (m *Model) payeeItems(r *row) []picker.Item {
	var items []picker.Item
	for _, p := range m.store.Payees() {
		if t := p.TransferAccountID; t != "" {
			if _, open := m.onPlan[t]; !open || t == r.accountID {
				continue
			}
		}
		items = append(items, picker.Item{ID: p.ID, Label: p.Name})
	}
	return items
}

// categoryItems lists visible categories as "Group: Category". Of YNAB's
// internal categories only the inflow one is offered, under its own name.
// Internal is read from the category: the API marks every group internal.
func (m *Model) categoryItems() []picker.Item {
	var items []picker.Item
	for _, g := range m.store.Categories() {
		if g.Hidden {
			continue
		}
		for _, c := range g.Categories {
			switch {
			case c.Hidden:
			case c.Internal && strings.HasPrefix(c.Name, "Inflow"):
				items = append(items, picker.Item{ID: c.ID, Label: c.Name})
			case !c.Internal:
				items = append(items, picker.Item{ID: c.ID, Label: g.Name + ": " + c.Name})
			}
		}
	}
	return items
}

// add stages a new transaction at the top and opens its Date cell. With
// all accounts shown, it asks for the account first.
func (m Model) add() (Model, tea.Cmd) {
	if !m.canEdit() {
		return m, nil
	}
	if m.account == "" {
		var items []picker.Item
		for _, a := range m.store.Accounts() {
			items = append(items, picker.Item{ID: a.ID, Label: a.Name})
		}
		m.pick = &picking{kind: pickAccount, col: colDate, p: picker.New(items, "")}
		return m, nil
	}
	return m.createIn(m.account)
}

// createIn stages a new transaction in account: today, uncleared, approved.
func (m Model) createIn(account string) (Model, tea.Cmd) {
	id := m.log.NewLocalID()
	m.newID = id
	cmd := m.stage(stage.Op{Kind: stage.Create, TxID: id, New: &stage.NewTx{
		AccountID: account, Date: m.today(), Cleared: uncleared, Approved: true,
	}})
	m.moveTo(id)
	m, cmd2 := m.startEdit(colDate)
	return m, tea.Batch(cmd, cmd2)
}

// openFilter starts typing a filter, starting from the current one. The
// current filter opens selected, so typing replaces it.
func (m Model) openFilter() Model {
	m.filterIn = newInput(m.filter)
	m.filterIn.Prompt = "/"
	m.filtering = true
	m.filterSel = m.filter != ""
	m.scroll()
	return m
}

// filterKey handles a key while typing a filter. Rows narrow as you type;
// enter keeps the filter, esc clears it. While the old filter is selected,
// typing replaces it, backspace or delete clears it, and other keys (such as
// arrows) just drop the selection.
func (m Model) filterKey(k tea.KeyPressMsg) Model {
	sel := m.filterSel
	m.filterSel = false
	switch {
	case key.Matches(k, m.keys.Save):
		m.filtering = false
	case key.Matches(k, m.keys.Discard):
		m.filtering, m.filter = false, ""
	case sel && (k.Code == tea.KeyBackspace || k.Code == tea.KeyDelete):
		m.filterIn.SetValue("")
		m.filter = ""
	default:
		if sel && k.Text != "" {
			m.filterIn.SetValue("")
		}
		m.filterIn, _ = m.filterIn.Update(k)
		m.filter = strings.TrimSpace(m.filterIn.Value())
	}
	m.applyFilters(m.curKey())
	return m
}
