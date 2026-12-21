// Package register is the transaction grid: the selected account's
// transactions, staged edits applied, with a cell cursor, row actions,
// multi-select, inline editing, pickers and filters. Every edit appends an
// op to the staged log and returns a command yielding ChangedMsg.
package register

import (
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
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
	Filter, Outstanding           key.Binding
	Save, Discard, Next           key.Binding
	Yes, No                       key.Binding
}

// ChangedMsg reports that the register appended ops to the staged log. The
// parent saves the log and refreshes balances shown elsewhere.
type ChangedMsg struct{}

func changed() tea.Msg { return ChangedMsg{} }

// row is one transaction as displayed, with the raw values edits need.
type row struct {
	id                      string
	date                    string // display format
	payee, category, memo   string
	outflow, inflow         string // formatted, "" when zero
	cleared, flag           string
	approved, split, staged bool
	amount                  int64
	accountID, payeeID      string
	categoryID, isoDate     string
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

	visual  bool
	anchor  int      // vis index where visual mode started
	confirm []string // ids waiting for a delete confirm
	edit    *editor
	pick    *picking
	newID   string // a just-added row with no change saved yet
	busy    bool   // a push is running; edits wait

	filtering   bool
	filterIn    textinput.Model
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
func (m Model) Message() (string, bool) { return m.msg, m.msgErr }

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
// picking, typing a filter or answering a confirm.
func (m Model) CapturesInput() bool {
	return m.edit != nil || m.pick != nil || m.filtering || m.confirm != nil
}

// refresh rebuilds the rows from the store and log, keeping the cursor on
// the same transaction when it is still shown.
func (m *Model) refresh() {
	id := m.curID()
	m.ov = stage.View(m.store, m.log, m.account)
	m.rows = make([]row, len(m.ov.Transactions))
	m.amountW = len(headers[colOutflow])
	for i, t := range m.ov.Transactions {
		r := row{
			id: t.ID, memo: t.Memo, cleared: t.Cleared, flag: t.FlagColor,
			approved: t.Approved, split: len(t.SubTransactions) > 0,
			staged: m.ov.Staged[t.ID], amount: t.Amount, accountID: t.AccountID,
			payeeID: t.PayeeID, categoryID: t.CategoryID, isoDate: t.Date,
		}
		r.date = t.Date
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
		out, in := money.SplitFlow(money.Milli(t.Amount))
		if out != 0 {
			r.outflow = money.Format(out)
		}
		if in != 0 {
			r.inflow = money.Format(in)
		}
		m.amountW = max(m.amountW, len(r.outflow), len(r.inflow))
		r.search = strings.ToLower(strings.Join([]string{r.payee, r.category, r.memo, r.outflow, r.inflow}, "\x00"))
		m.rows[i] = r
	}
	m.applyFilters(id)
}

// applyFilters recomputes the visible rows and puts the cursor on id, or
// keeps its position when id is gone.
func (m *Model) applyFilters(id string) {
	q := strings.ToLower(m.filter)
	m.vis = m.vis[:0:0]
	for i := range m.rows {
		r := &m.rows[i]
		if r.local() || ((!m.outstanding || r.cleared == uncleared || !r.approved) &&
			(q == "" || strings.Contains(r.search, q))) {
			m.vis = append(m.vis, i)
		}
	}
	m.moveTo(id)
}

// moveTo puts the cursor on the row with id, or clamps it when not shown.
func (m *Model) moveTo(id string) {
	for vi, i := range m.vis {
		if m.rows[i].id == id {
			m.cur = vi
			break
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

// page is the number of transaction rows that fit.
func (m *Model) page() int {
	h := m.height - 1 // header
	if m.filtering {
		h--
	}
	return max(1, h)
}

// scroll keeps the cursor within the rows in view.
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
	if !ok {
		return m, nil
	}
	m.msg, m.msgErr = "", false
	switch {
	case m.confirm != nil:
		return m.confirmKey(k)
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
		return m.cycleFlag()
	case key.Matches(k, m.keys.Approve):
		return m.approve()
	case key.Matches(k, m.keys.Delete):
		return m.askDelete(), nil
	case key.Matches(k, m.keys.Outstanding):
		m.outstanding = !m.outstanding
		m.applyFilters(m.curID())
	case key.Matches(k, m.keys.Filter):
		return m.openFilter(), nil
	case m.visual:
		// Editing and adding wait until visual mode ends.
	case key.Matches(k, m.keys.Edit):
		return m.startEdit(m.col)
	case key.Matches(k, m.keys.Add):
		return m.add()
	}
	m.cur = max(0, min(m.cur, len(m.vis)-1))
	m.scroll()
	return m, nil
}

// setMsg shows text in the status bar until the next key.
func (m *Model) setMsg(text string, isErr bool) { m.msg, m.msgErr = text, isErr }
