// Package register is the transaction grid: the selected account's
// transactions, staged edits applied, with a cell cursor, row actions,
// multi-select, inline editing, pickers and filters. Every edit appends an
// op to the staged log and returns a command yielding ChangedMsg.
package register

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui/reconcile"
)

// Cleared values, as the YNAB API spells them. The ui packages do not
// import ynab, so they are repeated here.
const (
	cleared    = "cleared"
	uncleared  = "uncleared"
	reconciled = "reconciled"
)

// isoDate is the layout of dates in the store and the log.
const isoDate = "2006-01-02"

// Columns, in display order.
const (
	colFlag = iota
	colDate
	colPayee
	colCategory
	colMemo
	colOutflow
	colInflow
	colCleared
	numCols
)

var headers = [numCols]string{"⚑", "Date", "Payee", "Category", "Memo", "Outflow", "Inflow", "C"}

// Keys are the bindings the register reacts to.
type Keys struct {
	Left, Down, Up, Right         key.Binding
	Top, Bottom, HalfDown, HalfUp key.Binding
	Edit, Add, Cleared, Flag      key.Binding
	Approve, Delete, Select       key.Binding
	Split, Reconcile              key.Binding
	Filter, Outstanding           key.Binding
	Save, Discard, Next           key.Binding
	Yes, No                       key.Binding
}

// ChangedMsg reports that the register appended ops to the staged log. The
// parent saves the log and refreshes balances shown elsewhere.
type ChangedMsg struct{}

func changed() tea.Msg { return ChangedMsg{} }

// row is one transaction as displayed, with the raw values edits need, or
// one line of a split (a child row). A child row has its transaction's id;
// key tells rows apart.
type row struct {
	key                     string // id, or "id/n" for line n of a split
	id                      string
	child                   bool
	sub                     int              // a child's line number
	lines                   []stage.NewSubTx // a split parent's lines
	date                    string           // display format
	payee, category, memo   string
	outflow, inflow         string // formatted, "" when zero
	cleared, flag           string
	approved, split, staged bool
	amount                  int64
	accountID, payeeID      string
	categoryID, isoDate     string
	month                   string // "2006-01" of the transaction, set on split lines too
	search                  string // lower-case text the filter matches
}

func (r *row) local() bool { return stage.IsLocal(r.id) }

type payeeInfo struct{ name, transferAccount string }

// Model is the register state.
type Model struct {
	keys       Keys
	now        func() time.Time
	dateFormat string

	store   *store.Store
	log     *stage.Log
	account string // "" is all accounts
	ov      stage.Overlay
	payees  map[string]payeeInfo
	cats    map[string]string
	onPlan  map[string]bool // account id -> on budget

	rows          []row
	vis           []int // indexes into rows that pass the filters
	cur, col, top int
	width, height int
	amountW       int

	visual   bool
	anchor   int      // vis index where visual mode started
	confirm  []string // ids waiting for a delete confirm
	flagMenu bool     // the flag menu is open on the targets
	edit     *editor
	pick     *picking
	newID    string // a just-added row with no change saved yet
	busy     bool   // a push is running; edits wait
	rec      *reconcile.Model

	expanded map[string]bool // ids of split parents shown with their lines

	filtering   bool
	filterIn    textinput.Model
	filterSel   bool // the old filter is selected: typing replaces it
	filter      string
	outstanding bool

	msg    string
	msgErr bool
}

// New returns an empty register. dateFormat is a Go layout for showing and
// typing dates; now gives today's date.
func New(keys Keys, dateFormat string, now func() time.Time) Model {
	if dateFormat == "" {
		dateFormat = isoDate
	}
	if now == nil {
		now = time.Now
	}
	return Model{keys: keys, dateFormat: dateFormat, now: now, col: colDate}
}

// SetData shows account ("" for all) of the store through the log. A new
// account moves the cursor to the top and leaves visual mode.
func (m Model) SetData(s *store.Store, l *stage.Log, account string) Model {
	if account != m.account || m.store == nil {
		m.cur, m.top, m.visual = 0, 0, false
	}
	m.store, m.log, m.account = s, l, account
	m.payees = make(map[string]payeeInfo)
	for _, p := range s.Payees() {
		m.payees[p.ID] = payeeInfo{p.Name, p.TransferAccountID}
	}
	m.cats = make(map[string]string)
	for _, g := range s.Categories() {
		for _, c := range g.Categories {
			m.cats[c.ID] = c.Name
		}
	}
	m.onPlan = make(map[string]bool)
	for _, a := range s.Accounts() {
		m.onPlan[a.ID] = a.OnBudget
	}
	m.refresh()
	return m
}

// SetSize sets the size View will be given, for paging and scrolling.
func (m Model) SetSize(width, height int) Model {
	m.width, m.height = width, height
	m.scroll()
	return m
}

// SetBusy blocks edits while a push runs, so the log is not changed under it.
func (m Model) SetBusy(b bool) Model {
	m.busy = b
	return m
}

// Balances returns the cleared and uncleared balances of the account in
// view, staged edits included.
func (m Model) Balances() (clearedBal, unclearedBal money.Milli) {
	return m.ov.Cleared, m.ov.Uncleared
}

// ClearMessage drops the last action's message.
func (m Model) ClearMessage() Model {
	m.msg, m.msgErr = "", false
	return m
}

// Len returns the number of rows shown.
func (m Model) Len() int { return len(m.vis) }

// Message returns the last action's message and whether it is an error.
// With no message, on a new split that doesn't add up, it shows the amount
// left to assign.
func (m Model) Message() (string, bool) {
	if m.msg == "" {
		if rem := m.remaining(); rem != 0 {
			return fmt.Sprintf("split: %s left to assign", money.Format(money.Milli(rem))), false
		}
	}
	return m.msg, m.msgErr
}

// Filters describes the active filters for the status bar, or "".
func (m Model) Filters() string {
	var parts []string
	if m.filter != "" {
		parts = append(parts, `filter "`+m.filter+`"`)
	}
	if m.outstanding {
		parts = append(parts, "outstanding")
	}
	return strings.Join(parts, " · ")
}

// CapturesInput reports whether every key should come here: while editing,
// picking, typing a filter, answering a confirm or choosing a flag.
func (m Model) CapturesInput() bool {
	return m.flagMenu || m.edit != nil || m.pick != nil || m.filtering || m.confirm != nil || m.rec != nil
}

// refresh rebuilds the rows from the store and log, keeping the cursor on
// the same transaction when it is still shown.
func (m *Model) refresh() {
	at := m.curKey()
	m.ov = stage.View(m.store, m.log, m.account)
	m.rows = make([]row, 0, len(m.ov.Transactions))
	m.amountW = len(headers[colOutflow])
	for _, t := range m.ov.Transactions {
		r := row{
			key: t.ID, id: t.ID, memo: t.Memo, cleared: t.Cleared, flag: t.FlagColor,
			approved: t.Approved, split: len(t.SubTransactions) > 0,
			staged: m.ov.Staged[t.ID], amount: t.Amount, accountID: t.AccountID,
			payeeID: t.PayeeID, categoryID: t.CategoryID, isoDate: t.Date,
		}
		r.date = t.Date
		r.month = monthOf(t.Date)
		if d, err := time.Parse(isoDate, t.Date); err == nil {
			r.date = d.Format(m.dateFormat)
		}
		r.payee = m.payees[t.PayeeID].name
		if name, ok := m.ov.PayeeNames[t.ID]; ok {
			r.payee = name
		}
		r.category = m.cats[t.CategoryID]
		if r.split {
			r.category = "(split)"
		}
		m.setAmount(&r, t.Amount)
		search := []string{r.payee, r.category, r.memo, r.outflow, r.inflow}
		children := make([]row, 0, len(t.SubTransactions))
		for i, st := range t.SubTransactions {
			r.lines = append(r.lines, stage.NewSubTx{
				Amount: st.Amount, PayeeID: st.PayeeID, CategoryID: st.CategoryID, Memo: st.Memo,
			})
			c := row{
				key: t.ID + "/" + strconv.Itoa(i), id: t.ID, child: true, sub: i, month: r.month,
				memo: st.Memo, amount: st.Amount, accountID: t.AccountID, staged: r.staged,
				payeeID: st.PayeeID, categoryID: st.CategoryID, category: m.cats[st.CategoryID],
			}
			if st.PayeeID != "" && st.PayeeID != t.PayeeID {
				c.payee = m.payees[st.PayeeID].name
			}
			m.setAmount(&c, st.Amount)
			search = append(search, c.payee, c.category, c.memo, c.outflow, c.inflow)
			children = append(children, c)
		}
		r.search = strings.ToLower(strings.Join(search, "\x00"))
		m.rows = append(m.rows, r)
		m.rows = append(m.rows, children...)
	}
	m.applyFilters(at)
}

// setAmount sets r's amount and its Outflow and Inflow texts.
func (m *Model) setAmount(r *row, amount int64) {
	r.amount = amount
	out, in := money.SplitFlow(money.Milli(amount))
	if out != 0 {
		r.outflow = money.Format(out)
	}
	if in != 0 {
		r.inflow = money.Format(in)
	}
	m.amountW = max(m.amountW, len(r.outflow), len(r.inflow))
}

// applyFilters recomputes the visible rows and puts the cursor on the row
// with key at. A split's lines follow their parent, shown when it is expanded.
func (m *Model) applyFilters(at string) {
	q := strings.ToLower(m.filter)
	m.vis = m.vis[:0:0]
	shown := false // whether the last parent row passed
	for i := range m.rows {
		r := &m.rows[i]
		if r.child {
			if shown && m.expanded[r.id] {
				m.vis = append(m.vis, i)
			}
			continue
		}
		shown = r.local() || ((!m.outstanding || r.cleared == uncleared || !r.approved) &&
			(q == "" || strings.Contains(r.search, q)))
		if shown {
			m.vis = append(m.vis, i)
		}
	}
	m.moveTo(at)
}

// moveTo puts the cursor on the row with key at, or on its parent when at is
// a split line that is not shown. Otherwise the cursor keeps its position,
// clamped to the rows shown.
func (m *Model) moveTo(at string) {
	parent, _, _ := strings.Cut(at, "/")
	found := false
	for _, k := range []string{at, parent} {
		for vi, i := range m.vis {
			if !found && m.rows[i].key == k {
				m.cur, found = vi, true
			}
		}
	}
	m.cur = max(0, min(m.cur, len(m.vis)-1))
	m.anchor = max(0, min(m.anchor, len(m.vis)-1))
	m.scroll()
}

// curRow returns the row under the cursor, or nil when there is none.
func (m *Model) curRow() *row {
	if m.cur < len(m.vis) {
		return &m.rows[m.vis[m.cur]]
	}
	return nil
}

func (m *Model) curID() string {
	if r := m.curRow(); r != nil {
		return r.id
	}
	return ""
}

func (m *Model) curKey() string {
	if r := m.curRow(); r != nil {
		return r.key
	}
	return ""
}

// page is the number of transaction rows that fit.
func (m *Model) page() int {
	h := m.height - 1 // header
	if m.filtering {
		h--
	}
	return max(1, h)
}

// scroll keeps the cursor within the rows in view, counting the month
// separators, and fills the page when there is room below the last row.
func (m *Model) scroll() {
	p := m.page()
	m.top = max(0, min(m.top, m.cur))
	for m.top < m.cur && m.span(m.top, m.cur) > p {
		m.top++
	}
	for m.top > 0 && m.span(m.top-1, len(m.vis)-1) <= p {
		m.top--
	}
}

// monthOf returns the "2006-01" part of an ISO date.
func monthOf(iso string) string {
	if len(iso) < 7 {
		return ""
	}
	return iso[:7]
}

// sepAbove reports whether vis row vi starts a new month, so a separator
// line is drawn above it.
func (m *Model) sepAbove(vi int) bool {
	return vi > 0 && m.rows[m.vis[vi]].month != m.rows[m.vis[vi-1]].month
}

// span counts the screen lines of vis rows from..to with their separators,
// stopping once past the page.
func (m *Model) span(from, to int) int {
	n, p := 0, m.page()
	for vi := from; vi <= to && n <= p; vi++ {
		n++
		if m.sepAbove(vi) {
			n++
		}
	}
	return n
}

// curY is the screen line of the cursor row, the header being line 0.
func (m *Model) curY() int {
	y := m.span(m.top, m.cur)
	if m.sepAbove(m.top) && y > m.page() {
		y-- // the separator above the top row did not fit
	}
	return y
}

// Update handles a message. Only key presses do anything.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return m, nil
	}
	m.msg, m.msgErr = "", false
	switch {
	case m.rec != nil:
		return m.reconcileKey(k)
	case m.confirm != nil:
		return m.confirmKey(k)
	case m.flagMenu:
		return m.flagMenuKey(k)
	case m.pick != nil:
		return m.pickKey(k)
	case m.edit != nil:
		return m.editKey(k)
	case m.filtering:
		return m.filterKey(k), nil
	}
	return m.normalKey(k)
}

func (m Model) normalKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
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
	case key.Matches(k, m.keys.Left):
		m.col = max(0, m.col-1)
	case key.Matches(k, m.keys.Right):
		m.col = min(numCols-1, m.col+1)
	case key.Matches(k, m.keys.Discard):
		m.visual = false
	case key.Matches(k, m.keys.Select):
		m.visual, m.anchor = !m.visual, m.cur
	case key.Matches(k, m.keys.Cleared):
		return m.toggleCleared()
	case key.Matches(k, m.keys.Flag):
		return m.openFlagMenu()
	case key.Matches(k, m.keys.Approve):
		return m.approve()
	case key.Matches(k, m.keys.Delete):
		return m.askDelete()
	case key.Matches(k, m.keys.Outstanding):
		m.outstanding = !m.outstanding
		m.applyFilters(m.curKey())
	case key.Matches(k, m.keys.Filter):
		return m.openFilter(), nil
	case m.visual:
		// Editing and adding wait until visual mode ends.
	case key.Matches(k, m.keys.Save) && m.curRow() != nil && m.curRow().split:
		m.toggleSplit()
	case key.Matches(k, m.keys.Split):
		return m.split()
	case key.Matches(k, m.keys.Reconcile):
		return m.startReconcile(), nil
	case key.Matches(k, m.keys.Edit):
		return m.startEdit(m.col)
	case key.Matches(k, m.keys.Add):
		return m.add()
	}
	m.cur = max(0, min(m.cur, len(m.vis)-1))
	m.scroll()
	return m, nil
}

// toggleSplit expands or collapses the split under the cursor.
func (m *Model) toggleSplit() {
	r := m.curRow()
	m.setExpanded(r.id, !m.expanded[r.id])
	m.applyFilters(r.key)
}

// setExpanded expands or collapses split id. Models are values, so the map
// is copied rather than changed in place.
func (m *Model) setExpanded(id string, v bool) {
	m.expanded = maps.Clone(m.expanded)
	if m.expanded == nil {
		m.expanded = make(map[string]bool)
	}
	m.expanded[id] = v
}

// setMsg shows text in the status bar until the next key.
func (m *Model) setMsg(text string, isErr bool) { m.msg, m.msgErr = text, isErr }
