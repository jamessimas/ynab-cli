package register

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
)

// at moves the cursor to row id and column col.
func (x *tm) at(id string, col int) *tm {
	x.m.moveTo(id)
	x.m.col = col
	return x
}

// edit opens the cell, replaces its text with text and presses end.
func (x *tm) edit(id string, col int, text, end string) *tm {
	return x.at(id, col).keys("i").clear().typeText(text).keys(end)
}

func TestEditCells(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		col     int
		text    string
		want    []stage.Op
		wantErr string
	}{
		{name: "date", id: "t1", col: colDate, text: "2026-12-12",
			want: []stage.Op{upd("t1", stage.Patch{Date: ptr("2026-12-12")})}},
		{name: "date today is fine", id: "t1", col: colDate, text: "2026-12-20",
			want: []stage.Op{upd("t1", stage.Patch{Date: ptr("2026-12-20")})}},
		{name: "date in the future", id: "t1", col: colDate, text: "2026-12-21",
			wantErr: "date can't be in the future"},
		{name: "bad date", id: "t1", col: colDate, text: "12/11/2026",
			wantErr: `invalid date "12/11/2026": use the format 2026-12-31`},
		{name: "memo", id: "t1", col: colMemo, text: "big shop",
			want: []stage.Op{upd("t1", stage.Patch{Memo: ptr("big shop")})}},
		{name: "memo cleared", id: "t1", col: colMemo, text: "",
			want: []stage.Op{upd("t1", stage.Patch{Memo: ptr("")})}},
		{name: "outflow", id: "t1", col: colOutflow, text: "60.5",
			want: []stage.Op{upd("t1", stage.Patch{Amount: ptr(int64(-60_500))})}},
		{name: "inflow", id: "t2", col: colInflow, text: "2,600",
			want: []stage.Op{upd("t2", stage.Patch{Amount: ptr(int64(2_600_000))})}},
		{name: "outflow on an inflow row clears the inflow", id: "t2", col: colOutflow, text: "10",
			want: []stage.Op{upd("t2", stage.Patch{Amount: ptr(int64(-10_000))})}},
		{name: "inflow on an outflow row clears the outflow", id: "t1", col: colInflow, text: "5",
			want: []stage.Op{upd("t1", stage.Patch{Amount: ptr(int64(5_000))})}},
		{name: "emptied outflow is zero", id: "t1", col: colOutflow, text: "",
			want: []stage.Op{upd("t1", stage.Patch{Amount: ptr(int64(0))})}},
		{name: "bad amount", id: "t1", col: colOutflow, text: "12.3456",
			wantErr: `invalid amount "12.3456": decimals must be 1 to 3 digits`},
		{name: "negative amount", id: "t1", col: colOutflow, text: "-5",
			wantErr: "amount can't be negative"},
		{name: "same value stages nothing", id: "t1", col: colOutflow, text: "54.2"},
		{name: "same date stages nothing", id: "t1", col: colDate, text: "2026-12-11"},
		{name: "split memo", id: "t3", col: colMemo, text: "bulk",
			want: []stage.Op{upd("t3", stage.Patch{Memo: ptr("bulk")})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").edit(tt.id, tt.col, tt.text, "enter")
			assert.Equal(t, tt.want, x.log.Ops())
			msg, isErr := x.m.Message()
			assert.Equal(t, tt.wantErr, msg)
			assert.Equal(t, tt.wantErr != "", isErr)
			assert.Equal(t, tt.wantErr != "", x.m.edit != nil, "an error keeps the editor open")
		})
	}
}

func TestEditEscDiscards(t *testing.T) {
	x := newTM(t, "chk").edit("t1", colMemo, "changed", "esc")
	assert.Zero(t, x.log.Len())
	assert.Nil(t, x.m.edit)
	assert.False(t, x.m.CapturesInput())
	assert.Equal(t, "weekly shop", x.m.rows[0].memo)
}

func TestEditErrorThenFix(t *testing.T) {
	x := newTM(t, "chk").edit("t1", colOutflow, "abc", "enter")
	require.NotNil(t, x.m.edit)
	x.clear().typeText("1").keys("enter")
	assert.Equal(t, []stage.Op{upd("t1", stage.Patch{Amount: ptr(int64(-1000))})}, x.log.Ops())
	assert.Equal(t, "", x.msg())
}

func TestEditTabMoves(t *testing.T) {
	x := newTM(t, "chk").edit("t1", colMemo, "a", "tab")
	require.NotNil(t, x.m.edit)
	assert.Equal(t, colOutflow, x.m.edit.col)
	assert.Equal(t, colOutflow, x.m.col)
	x.clear().typeText("2").keys("tab")
	require.NotNil(t, x.m.edit)
	assert.Equal(t, colInflow, x.m.edit.col)
	x.keys("tab")
	assert.Nil(t, x.m.edit, "tab after inflow leaves edit")
	assert.Equal(t, []stage.Op{
		upd("t1", stage.Patch{Memo: ptr("a")}),
		upd("t1", stage.Patch{Amount: ptr(int64(-2000))}),
	}, x.log.Ops())

	x = newTM(t, "chk").edit("t1", colDate, "2026-12-01", "tab")
	require.NotNil(t, x.m.pick, "tab from date opens the payee picker")
	assert.Equal(t, colPayee, x.m.pick.col)
	x.keys("tab")
	require.NotNil(t, x.m.pick, "tab with nothing picked moves to category")
	assert.Equal(t, colCategory, x.m.pick.col)
	x.keys("tab")
	require.NotNil(t, x.m.edit)
	assert.Equal(t, colMemo, x.m.edit.col)
	assert.Len(t, x.log.Ops(), 1)
}

func TestEditSplitBlocked(t *testing.T) {
	for _, col := range []int{colDate, colPayee, colCategory, colOutflow, colInflow} {
		x := newTM(t, "chk").at("t3", col).keys("i")
		assert.Nil(t, x.m.edit)
		assert.Nil(t, x.m.pick)
		assert.Equal(t, "split amounts can't be edited", x.msg())
	}
	x := newTM(t, "chk").edit("t3", colMemo, "m", "tab")
	assert.Nil(t, x.m.edit, "tab skips the blocked cells after memo")
	assert.Len(t, x.log.Ops(), 1)
}

func TestPayeePicker(t *testing.T) {
	tests := []struct {
		name string
		id   string
		text string
		keys []string
		want []stage.Op
	}{
		{name: "pick a payee", id: "t1", text: "emp", keys: []string{"enter"},
			want: []stage.Op{upd("t1", stage.Patch{PayeeID: ptr("employer")})}},
		{name: "same payee stages nothing", id: "t1", text: "grocer", keys: []string{"enter"}},
		{name: "create a payee", id: "t1", text: "Hardware Store", keys: []string{"enter"},
			want: []stage.Op{upd("t1", stage.Patch{PayeeName: ptr("Hardware Store")})}},
		{name: "transfer to a plan account clears the category", id: "t1", text: "tr sav", keys: []string{"enter"},
			want: []stage.Op{upd("t1", stage.Patch{PayeeID: ptr("tsav"), CategoryID: ptr("")})}},
		{name: "transfer to a tracking account keeps it", id: "t1", text: "tr house", keys: []string{"enter"},
			want: []stage.Op{upd("t1", stage.Patch{PayeeID: ptr("thouse")})}},
		{name: "esc cancels", id: "t1", text: "emp", keys: []string{"esc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").at(tt.id, colPayee).keys("i").typeText(tt.text).keys(tt.keys...)
			assert.Equal(t, tt.want, x.log.Ops())
			assert.Nil(t, x.m.pick)
		})
	}

	x := newTM(t, "chk").at("t1", colPayee).keys("i").typeText("Hardware Store").keys("enter")
	assert.Equal(t, "Hardware Store", x.m.rows[0].payee, "a new payee shows by name")
}

func TestPickerItems(t *testing.T) {
	x := newTM(t, "chk")
	var payees []string
	for _, it := range x.m.payeeItems(&x.m.rows[0]) {
		payees = append(payees, it.Label)
	}
	assert.Equal(t, []string{"Costco Wholesale Warehouse", "Employer", "Grocer", "Starting Balance",
		"Transfer : House", "Transfer : Savings"}, payees,
		"transfer payees included, but not to this account or to closed accounts")

	var cats []string
	for _, it := range x.m.categoryItems() {
		cats = append(cats, it.Label)
	}
	assert.Equal(t, []string{"Bills: Electric", "Everyday: Gas", "Everyday: Groceries", "Inflow: Ready to Assign"}, cats,
		"hidden categories and groups, and internal ones other than inflow, are left out")
}

func TestCategoryPicker(t *testing.T) {
	x := newTM(t, "chk").at("t1", colCategory).keys("i").typeText("elec").keys("enter")
	assert.Equal(t, []stage.Op{upd("t1", stage.Patch{CategoryID: ptr("electric")})}, x.log.Ops())
	assert.Equal(t, "Electric", x.m.rows[0].category)

	x = newTM(t, "chk").at("t1", colCategory).keys("i").typeText("nope").keys("enter")
	assert.Zero(t, x.log.Len(), "no match and no create for categories")
}

func TestAdd(t *testing.T) {
	x := newTM(t, "chk").keys("j", "a")
	require.Equal(t, 1, x.log.Len())
	op := x.log.Ops()[0]
	assert.Equal(t, stage.Op{Kind: stage.Create, TxID: "local-1", New: &stage.NewTx{
		AccountID: "chk", Date: "2026-12-20", Cleared: "uncleared", Approved: true,
	}}, op, "defaults: today, this account, uncleared, approved")
	assert.Equal(t, "local-1", x.curID(), "new row at the top")
	assert.Equal(t, 0, x.m.cur)
	require.NotNil(t, x.m.edit)
	assert.Equal(t, colDate, x.m.edit.col, "cursor on Date in edit mode")
	assert.Equal(t, 1, x.changed)
}

func TestAddTabWalk(t *testing.T) {
	x := newTM(t, "chk").keys("a")
	var cols []int
	for range 6 {
		switch {
		case x.m.edit != nil:
			cols = append(cols, x.m.edit.col)
		case x.m.pick != nil:
			cols = append(cols, x.m.pick.col)
		}
		x.keys("tab")
	}
	assert.Equal(t, []int{colDate, colPayee, colCategory, colMemo, colOutflow, colInflow}, cols)
	assert.False(t, x.m.CapturesInput(), "tab after inflow leaves edit")
	assert.Equal(t, 1, x.log.Len(), "nothing typed: only the create")
}

func TestAddFilled(t *testing.T) {
	x := newTM(t, "chk").keys("a").clear().typeText("2026-12-19").keys("tab")
	x.typeText("grocer").keys("tab").typeText("groc").keys("tab").typeText("eggs").keys("tab")
	x.typeText("4.99").keys("enter")
	b := stage.Squash(x.log)
	require.Len(t, b.Creates, 1)
	c := b.Creates[0]
	assert.Equal(t, "chk", *c.AccountID)
	assert.Equal(t, "2026-12-19", *c.Date)
	assert.Equal(t, "grocer", *c.PayeeID)
	assert.Equal(t, "groceries", *c.CategoryID)
	assert.Equal(t, "eggs", *c.Memo)
	assert.Equal(t, int64(-4990), *c.Amount)
	assert.Equal(t, "uncleared", *c.Cleared)
	assert.True(t, *c.Approved)
}

func TestAddEscRemovesUntouched(t *testing.T) {
	x := newTM(t, "chk").keys("a", "esc")
	assert.Zero(t, x.log.Len())
	assert.Equal(t, []string{"t1", "t2", "t3", "t4", "t5", "t6"}, x.ids())
	assert.Equal(t, 2, x.changed)

	x = newTM(t, "chk").keys("a", "tab", "esc")
	assert.Zero(t, x.log.Len(), "esc in the payee picker removes it too")

	x = newTM(t, "chk").keys("a", "tab", "tab", "tab").typeText("x").keys("tab", "esc")
	assert.Equal(t, 2, x.log.Len(), "a touched row stays")
	assert.Equal(t, "local-1", x.ids()[0])
}

func TestAddAllAccounts(t *testing.T) {
	x := newTM(t, "").keys("a")
	require.NotNil(t, x.m.pick, "asks for the account first")
	assert.Zero(t, x.log.Len())
	x.typeText("sav").keys("enter")
	require.Equal(t, 1, x.log.Len())
	assert.Equal(t, "sav", x.log.Ops()[0].New.AccountID)
	require.NotNil(t, x.m.edit)

	x = newTM(t, "").keys("a", "esc")
	assert.Zero(t, x.log.Len())
	assert.False(t, x.m.CapturesInput())
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		text string
		want []string
		desc string
	}{
		{name: "payee", keys: []string{"/"}, text: "grocer", want: []string{"t1", "t3", "t4"}, desc: `filter "grocer"`},
		{name: "a split matches on its lines", keys: []string{"/"}, text: "fuel", want: []string{"t3"}, desc: `filter "fuel"`},
		{name: "case-insensitive", keys: []string{"/"}, text: "EMPLOY", want: []string{"t2"}, desc: `filter "EMPLOY"`},
		{name: "category", keys: []string{"/"}, text: "ready", want: []string{"t2", "t6"}, desc: `filter "ready"`},
		{name: "memo", keys: []string{"/"}, text: "milk", want: []string{"t4"}, desc: `filter "milk"`},
		{name: "amount", keys: []string{"/"}, text: "2,500", want: []string{"t2"}, desc: `filter "2,500"`},
		{name: "outstanding", keys: []string{"o"}, want: []string{"t1", "t4"}, desc: "outstanding"},
		{name: "o twice turns it off", keys: []string{"o", "o"}, want: []string{"t1", "t2", "t3", "t4", "t5", "t6"}},
		{name: "both combine", keys: []string{"o", "/"}, text: "milk", want: []string{"t4"}, desc: `filter "milk" · outstanding`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").keys(tt.keys...).typeText(tt.text)
			if x.m.filtering {
				x.keys("enter")
			}
			assert.Equal(t, tt.want, x.ids())
			assert.Equal(t, tt.desc, x.m.Filters())
			assert.False(t, x.m.CapturesInput())
		})
	}
}

func TestFilterEscClears(t *testing.T) {
	x := newTM(t, "chk").keys("/").typeText("milk").keys("enter")
	require.Len(t, x.ids(), 1)
	x.keys("/")
	assert.Equal(t, "milk", x.m.filterIn.Value(), "reopens with the current filter")
	x.keys("esc")
	assert.Len(t, x.ids(), 6)
	assert.Equal(t, "", x.m.Filters())
}

func TestFilterReopensSelected(t *testing.T) {
	tests := []struct {
		name string
		keys []string
		want string
	}{
		{name: "typing replaces", keys: []string{"g", "a", "s"}, want: "gas"},
		{name: "backspace clears", keys: []string{"backspace"}, want: ""},
		{name: "another key keeps it", keys: []string{"down", "s"}, want: "milks"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").keys("/").typeText("milk").keys("enter", "/")
			require.True(t, x.m.filterSel)
			x.keys(tt.keys...)
			assert.False(t, x.m.filterSel)
			assert.Equal(t, tt.want, x.m.filterIn.Value())
		})
	}
}

func TestFilterKeepsCursorValid(t *testing.T) {
	x := newTM(t, "chk").keys("G")
	require.Equal(t, "t6", x.curID())
	x.keys("o")
	assert.Equal(t, 1, x.m.cur, "cursor clamps to the last row")
	assert.Equal(t, "t4", x.curID())

	x = newTM(t, "chk").keys("j", "j", "j")
	x.keys("o")
	assert.Equal(t, "t4", x.curID(), "cursor stays on its row when still shown")

	x = newTM(t, "chk").keys("/").typeText("zzz").keys("enter")
	assert.Empty(t, x.ids())
	assert.Equal(t, "", x.curID())
	x.keys("j", "c", "d", "i", "v", "c")
	assert.Zero(t, x.log.Len(), "keys on an empty list do nothing")
}

func TestFilterHidesEditedRowButShowsNew(t *testing.T) {
	x := newTM(t, "chk").keys("o", "a")
	assert.Equal(t, "local-1", x.ids()[0], "new rows pass the filters")
}
