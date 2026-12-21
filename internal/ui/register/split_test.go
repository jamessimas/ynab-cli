package register

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
)

// keysShown returns the keys of the visible rows.
func (x *tm) keysShown() []string {
	var out []string
	for _, i := range x.m.vis {
		out = append(out, x.m.rows[i].key)
	}
	return out
}

// withNew stages a new 100.00 outflow to Grocer in Groceries and shows it.
func withNew(t *testing.T) *tm {
	x := newTM(t, "chk")
	x.log.Append(stage.Op{Kind: stage.Create, New: &stage.NewTx{
		AccountID: "chk", Date: "2026-12-20", Amount: -100_000, PayeeID: "grocer",
		CategoryID: "groceries", Cleared: uncleared, Approved: true,
	}})
	x.m = x.m.SetData(x.m.store, x.log, "chk")
	return x.at("local-1", colDate)
}

func TestSplitExpand(t *testing.T) {
	x := newTM(t, "chk").at("t3", colDate)
	assert.Equal(t, []string{"t1", "t2", "t3", "t4", "t5", "t6"}, x.keysShown(), "collapsed at start")

	x.keys("enter")
	assert.Nil(t, x.m.edit, "enter on a split parent toggles, not edits")
	assert.Equal(t, []string{"t1", "t2", "t3", "t3/0", "t3/1", "t4", "t5", "t6"}, x.keysShown())
	line := x.m.rowByKey("t3/1")
	assert.Equal(t, []string{"Grocer", "Gas", "fuel", "80.00"}, []string{line.payee, line.category, line.memo, line.outflow})
	assert.Empty(t, x.m.rowByKey("t3/0").payee, "same payee as the parent is not repeated")

	// The cursor walks into the lines and out again.
	x.keys("j")
	assert.Equal(t, "t3/0", x.m.curKey())
	x.keys("j", "j")
	assert.Equal(t, "t4", x.m.curKey())

	// Collapsing from a line puts the cursor on the parent.
	x.at("t3/1", colDate).keys("k", "enter")
	assert.Equal(t, "t3/0", x.m.curKey(), "enter on a line doesn't collapse")
	x.at("t3", colDate).keys("enter")
	assert.Equal(t, []string{"t1", "t2", "t3", "t4", "t5", "t6"}, x.keysShown())
	assert.Equal(t, "t3", x.m.curKey())

	// A filter keeps the cursor on the parent when its line is hidden.
	x = newTM(t, "chk").at("t3", colDate).keys("enter", "j", "j", "o")
	assert.Equal(t, "t4", x.m.curKey(), "t3 is filtered out: the cursor clamps")
}

func TestSplitLinesStandForTheirTransaction(t *testing.T) {
	x := newTM(t, "chk").at("t3", colDate).keys("enter", "j", "c")
	assert.Equal(t, []stage.Op{upd("t3", stage.Patch{Cleared: ptr(uncleared)})}, x.log.Ops())
	assert.Equal(t, "t3/0", x.m.curKey(), "the cursor stays on the line")

	x = newTM(t, "chk").at("t3", colDate).keys("enter").at("t2", colDate)
	x.keys("v", "j", "j", "j", "f", "1") // t2, t3 and both its lines
	assert.Equal(t, []stage.Op{
		upd("t2", stage.Patch{FlagColor: ptr("red")}), upd("t3", stage.Patch{FlagColor: ptr("red")}),
	}, x.log.Ops(), "nothing applies to t3 twice")

	x = newTM(t, "chk").at("t3", colDate).keys("enter", "j", "d")
	assert.Equal(t, "Delete 1 transaction? y/n", x.msg())
	x.keys("y")
	assert.Equal(t, []stage.Op{del("t3")}, x.log.Ops())
}

func TestSplitNew(t *testing.T) {
	x := withNew(t).keys("s")
	lines := []stage.NewSubTx{{Amount: -100_000, CategoryID: "groceries"}, {}}
	assert.Equal(t, []stage.Op{upd("local-1", stage.Patch{CategoryID: ptr(""), SubTransactions: &lines})}, x.log.Ops()[1:])
	assert.Equal(t, "local-1/1", x.m.curKey(), "cursor on the new line")
	assert.Equal(t, colCategory, x.m.col)
	assert.Equal(t, "(split)", x.m.rowByKey("local-1").category)
	assert.Empty(t, x.msg(), "balanced: nothing left to assign")
	assert.Empty(t, x.m.PushBlocked())

	// The first line takes 60.00: 40.00 is left, and pushing is blocked.
	x.edit("local-1/0", colOutflow, "60", "enter")
	assert.Equal(t, "split: -40.00 left to assign", x.msg())
	assert.Equal(t, "push blocked: -40.00 left in a split", x.m.PushBlocked())
	x.at("t1", colDate)
	assert.Empty(t, x.msg(), "only shown on the split")

	// The second line gets a category from the picker and the rest.
	x.at("local-1/1", colCategory).keys("i").typeText("gas").keys("tab")
	require.NotNil(t, x.m.edit, "tab moves on to Memo")
	x.typeText("fuel").keys("tab").typeText("40").keys("enter")
	assert.Empty(t, x.msg())
	assert.Empty(t, x.m.PushBlocked())

	b := stage.Squash(x.log)
	require.Len(t, b.Creates, 1)
	data, err := json.Marshal(b.Creates[0])
	require.NoError(t, err)
	assert.JSONEq(t, `{"account_id":"chk","date":"2026-12-20","amount":-100000,"payee_id":"grocer",
		"cleared":"uncleared","approved":true,"subtransactions":[
		{"amount":-60000,"category_id":"groceries"},
		{"amount":-40000,"category_id":"gas","memo":"fuel"}]}`, string(data),
		"subtransactions, and no category on the parent")
}

func TestSplitNewAddAndRemoveLines(t *testing.T) {
	x := withNew(t).keys("s", "s")
	assert.Equal(t, []string{"local-1", "local-1/0", "local-1/1", "local-1/2", "t1"}, x.keysShown()[:5])
	assert.Equal(t, "local-1/2", x.m.curKey())

	x.at("local-1/0", colMemo).keys("d")
	assert.Nil(t, x.m.confirm, "removing a line asks nothing")
	ops := x.log.Ops()
	require.Len(t, ops, 4)
	assert.Equal(t, []stage.NewSubTx{{}, {}}, *ops[3].Fields.SubTransactions)

	x.keys("d", "d")
	assert.Equal(t, []stage.NewSubTx{}, *x.log.Ops()[5].Fields.SubTransactions)
	assert.False(t, x.m.rowByKey("local-1").split, "no lines left: not a split")
}

func TestSplitNewBlockedCells(t *testing.T) {
	x := withNew(t).keys("s")
	x.at("local-1", colCategory).keys("i")
	assert.Nil(t, x.m.pick)
	assert.Equal(t, "set categories on the split's lines", x.msg())
	for _, col := range []int{colDate, colPayee} {
		x.at("local-1/0", col).keys("i")
		assert.Nil(t, x.m.edit)
		assert.Nil(t, x.m.pick)
		assert.Equal(t, "edit the date and payee on the split's top row", x.msg())
	}
	x.edit("local-1", colOutflow, "120", "enter")
	assert.Equal(t, "split: -20.00 left to assign", x.msg(), "the parent amount can change")
}

func TestSplitExisting(t *testing.T) {
	x := newTM(t, "chk").at("t1", colDate).keys("s")
	assert.Equal(t, "Only new transactions can be split in v1", x.msg())
	assert.Zero(t, x.log.Len())
	x.at("t3", colDate).keys("enter", "j", "s")
	assert.Equal(t, "Only new transactions can be split in v1", x.msg())
	assert.Zero(t, x.log.Len())
}

func TestExistingSplitLimitedEdits(t *testing.T) {
	for _, col := range []int{colDate, colPayee, colCategory, colOutflow, colInflow} {
		x := newTM(t, "chk").at("t3", col).keys("i")
		assert.Nil(t, x.m.edit)
		assert.Nil(t, x.m.pick)
		assert.Equal(t, "split amounts can't be edited", x.msg(), "parent col %d", col)
		assert.Zero(t, x.log.Len())
	}
	for _, col := range []int{colDate, colPayee, colCategory, colMemo, colOutflow, colInflow} {
		x := newTM(t, "chk").at("t3", colDate).keys("enter").at("t3/1", col).keys("i")
		assert.Nil(t, x.m.edit)
		assert.Nil(t, x.m.pick)
		assert.Equal(t, "split amounts can't be edited", x.msg(), "line col %d", col)
		assert.Zero(t, x.log.Len())
	}

	// Flag, Memo, Cleared and Approved are allowed; the PATCH carries only those.
	x := newTM(t, "chk")
	x.log.Append(upd("t3", stage.Patch{Approved: ptr(false)})) // so A has something to do
	x.m = x.m.SetData(x.m.store, x.log, "chk")
	x.edit("t3", colMemo, "bulk", "enter").keys("f", "1", "c", "A")
	data, err := json.Marshal(stage.Squash(x.log).Updates)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":"t3","memo":"bulk","flag_color":"red","cleared":"uncleared","approved":true}]`, string(data))
}
