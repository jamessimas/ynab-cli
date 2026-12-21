package stage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// testStore has two accounts: chk with t1 (cleared), t2 (uncleared),
// t3 (reconciled), and sav with t4 (cleared).
func testStore() *store.Store {
	return store.FromPlan(ynab.PlanDetail{
		ID: "plan",
		Accounts: []ynab.Account{
			{ID: "chk", Name: "Checking"},
			{ID: "sav", Name: "Savings"},
		},
		Transactions: []ynab.Transaction{
			{ID: "t1", AccountID: "chk", Date: "2026-12-10", Amount: -10000, Cleared: ynab.ClearedCleared, PayeeID: "p1", Memo: "a"},
			{ID: "t2", AccountID: "chk", Date: "2026-12-11", Amount: -5000, Cleared: ynab.ClearedUncleared},
			{ID: "t3", AccountID: "chk", Date: "2026-12-01", Amount: 100000, Cleared: ynab.ClearedReconciled},
			{ID: "t4", AccountID: "sav", Date: "2026-12-05", Amount: 7000, Cleared: ynab.ClearedCleared},
		},
	}, 1)
}

func ids(txs []ynab.Transaction) []string {
	out := make([]string, len(txs))
	for i, t := range txs {
		out[i] = t.ID
	}
	return out
}

func find(t *testing.T, o Overlay, id string) ynab.Transaction {
	t.Helper()
	for _, tx := range o.Transactions {
		if tx.ID == id {
			return tx
		}
	}
	require.Failf(t, "transaction not in view", "id %s", id)
	return ynab.Transaction{}
}

func TestLog(t *testing.T) {
	var l Log
	_, ok := l.Undo()
	assert.False(t, ok, "undo on empty log")

	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk"}})
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("x")}})
	l.Append(Op{Kind: Delete, TxID: "t2"})
	require.Equal(t, 3, l.Len())
	assert.Equal(t, "local-1", l.Ops()[0].TxID, "create gets a local id")
	assert.Equal(t, "local-2", l.NewLocalID())

	ops := l.Ops()
	ops[0].TxID = "changed"
	assert.Equal(t, "local-1", l.Ops()[0].TxID, "Ops returns a copy")

	op, ok := l.Undo()
	require.True(t, ok)
	assert.Equal(t, Op{Kind: Delete, TxID: "t2"}, op)
	assert.Equal(t, 2, l.Len())

	l.Clear()
	assert.Equal(t, 0, l.Len())
	assert.Equal(t, "local-3", l.NewLocalID(), "local ids are not reused after Clear")

	var loaded Log
	loaded.Append(Op{Kind: Create, TxID: "local-7", New: &NewTx{}})
	assert.Equal(t, "local-8", loaded.NewLocalID(), "appended local ids advance the counter")
}

func TestLogClone(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk"}})
	c := l.Clone()
	c.Append(Op{Kind: Delete, TxID: "t1"})
	assert.Equal(t, 1, l.Len(), "changing the clone leaves the original")
	assert.Equal(t, 2, c.Len())
	assert.Equal(t, "local-2", c.NewLocalID(), "the clone keeps the local id counter")
}

func TestViewEmptyLogMatchesStore(t *testing.T) {
	s := testStore()
	o := View(s, &Log{}, "chk")
	assert.Equal(t, s.Transactions("chk"), o.Transactions)
	assert.Empty(t, o.Staged)
	c, u, w := s.Balances("chk")
	assert.Equal(t, []money.Milli{c, u, w}, []money.Milli{o.Cleared, o.Uncleared, o.Working})
}

func TestUpdateThenUndoRestores(t *testing.T) {
	s := testStore()
	var l Log
	before := View(s, &l, "chk")

	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("new"), Amount: ptr(int64(-12000))}})
	o := View(s, &l, "chk")
	got := find(t, o, "t1")
	assert.Equal(t, "new", got.Memo)
	assert.Equal(t, int64(-12000), got.Amount)
	assert.Equal(t, "p1", got.PayeeID, "unchanged fields kept")
	assert.Equal(t, map[string]bool{"t1": true}, o.Staged)

	_, ok := l.Undo()
	require.True(t, ok)
	assert.Equal(t, before, View(s, &l, "chk"))
}

func TestDeleteHides(t *testing.T) {
	s := testStore()
	var l Log
	l.Append(Op{Kind: Delete, TxID: "t2"})
	o := View(s, &l, "chk")
	assert.Equal(t, []string{"t1", "t3"}, ids(o.Transactions))
	assert.Empty(t, o.Staged)
	assert.Equal(t, money.Milli(0), o.Uncleared)
}

func TestCreateShowsAtTop(t *testing.T) {
	s := testStore()
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk", Date: "2026-12-12", Amount: -3000, Cleared: ynab.ClearedUncleared, PayeeName: "New Shop"}})
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk", Date: "2026-11-01", Amount: -1000, Cleared: ynab.ClearedCleared, PayeeID: "p1"}})
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "sav", Date: "2026-12-12", Amount: 1}})

	o := View(s, &l, "chk")
	assert.Equal(t, []string{"local-2", "local-1", "t2", "t1", "t3"}, ids(o.Transactions), "newest create on top")
	assert.Equal(t, map[string]bool{"local-1": true, "local-2": true}, o.Staged)
	assert.Equal(t, map[string]string{"local-1": "New Shop"}, o.PayeeNames)
	assert.Equal(t, "p1", find(t, o, "local-2").PayeeID)
	assert.Equal(t, money.Milli(-10000+100000-1000), o.Cleared)
	assert.Equal(t, money.Milli(-5000-3000), o.Uncleared)

	all := View(s, &l, "")
	assert.Equal(t, []string{"local-3", "local-2", "local-1", "t2", "t1", "t4", "t3"}, ids(all.Transactions))

	// Updates on a create apply; deleting a create removes it.
	l.Append(Op{Kind: Update, TxID: "local-1", Fields: Patch{PayeeID: ptr("p2")}})
	l.Append(Op{Kind: Delete, TxID: "local-2"})
	o = View(s, &l, "chk")
	assert.Equal(t, []string{"local-1", "t2", "t1", "t3"}, ids(o.Transactions))
	assert.Equal(t, "p2", find(t, o, "local-1").PayeeID)
	assert.Empty(t, o.PayeeNames, "payee id replaces pending name")
}

func TestCreateSplit(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk", Date: "2026-12-12", Amount: -3000, SubTransactions: []NewSubTx{
		{Amount: -1000, CategoryID: "c1"}, {Amount: -2000, CategoryID: "c2", Memo: "m"},
	}}})
	got := find(t, View(testStore(), &l, "chk"), "local-1")
	assert.Equal(t, []ynab.SubTransaction{
		{ID: "local-1-0", TransactionID: "local-1", Amount: -1000, CategoryID: "c1"},
		{ID: "local-1-1", TransactionID: "local-1", Amount: -2000, CategoryID: "c2", Memo: "m"},
	}, got.SubTransactions)
}

func TestMultipleUpdatesSameRow(t *testing.T) {
	tests := []struct {
		name    string
		patches []Patch
		check   func(t *testing.T, tx ynab.Transaction, names map[string]string)
	}{
		{
			name:    "last value per field wins",
			patches: []Patch{{Memo: ptr("one")}, {Memo: ptr("two")}},
			check: func(t *testing.T, tx ynab.Transaction, _ map[string]string) {
				assert.Equal(t, "two", tx.Memo)
			},
		},
		{
			name:    "fields from earlier updates are kept",
			patches: []Patch{{Memo: ptr("one"), FlagColor: ptr("red")}, {FlagColor: ptr("blue")}, {Approved: ptr(true)}},
			check: func(t *testing.T, tx ynab.Transaction, _ map[string]string) {
				assert.Equal(t, "one", tx.Memo)
				assert.Equal(t, "blue", tx.FlagColor)
				assert.True(t, tx.Approved)
			},
		},
		{
			name:    "flag cleared after set",
			patches: []Patch{{FlagColor: ptr("red")}, {FlagColor: ptr("")}},
			check: func(t *testing.T, tx ynab.Transaction, _ map[string]string) {
				assert.Equal(t, "", tx.FlagColor)
			},
		},
		{
			name:    "payee name then payee id",
			patches: []Patch{{PayeeName: ptr("Shop")}, {PayeeID: ptr("p9")}},
			check: func(t *testing.T, tx ynab.Transaction, names map[string]string) {
				assert.Equal(t, "p9", tx.PayeeID)
				assert.Empty(t, names)
			},
		},
		{
			name:    "payee id then payee name",
			patches: []Patch{{PayeeID: ptr("p9")}, {PayeeName: ptr("Shop")}},
			check: func(t *testing.T, tx ynab.Transaction, names map[string]string) {
				assert.Equal(t, "", tx.PayeeID)
				assert.Equal(t, map[string]string{"t1": "Shop"}, names)
			},
		},
		{
			name:    "date change re-sorts",
			patches: []Patch{{Date: ptr("2026-12-15")}},
			check: func(t *testing.T, tx ynab.Transaction, _ map[string]string) {
				assert.Equal(t, "2026-12-15", tx.Date)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l Log
			for _, p := range tt.patches {
				l.Append(Op{Kind: Update, TxID: "t1", Fields: p})
			}
			o := View(testStore(), &l, "chk")
			tt.check(t, find(t, o, "t1"), o.PayeeNames)
		})
	}

	var l Log
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{Date: ptr("2026-12-15")}})
	assert.Equal(t, []string{"t1", "t2", "t3"}, ids(View(testStore(), &l, "chk").Transactions))
}

func TestUpdateThenDelete(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{PayeeName: ptr("Shop")}})
	l.Append(Op{Kind: Delete, TxID: "t1"})
	o := View(testStore(), &l, "chk")
	assert.Equal(t, []string{"t2", "t3"}, ids(o.Transactions))
	assert.Empty(t, o.PayeeNames)
}

func TestBalancesReflectClearedToggles(t *testing.T) {
	tests := []struct {
		name      string
		account   string
		ops       []Op
		cleared   money.Milli
		uncleared money.Milli
	}{
		{
			name: "no ops", account: "chk",
			cleared: 90000, uncleared: -5000,
		},
		{
			name: "clear an uncleared row", account: "chk",
			ops:     []Op{{Kind: Update, TxID: "t2", Fields: Patch{Cleared: ptr(ynab.ClearedCleared)}}},
			cleared: 85000, uncleared: 0,
		},
		{
			name: "unclear a cleared row", account: "chk",
			ops:     []Op{{Kind: Update, TxID: "t1", Fields: Patch{Cleared: ptr(ynab.ClearedUncleared)}}},
			cleared: 100000, uncleared: -15000,
		},
		{
			name: "toggle twice", account: "chk",
			ops: []Op{
				{Kind: Update, TxID: "t1", Fields: Patch{Cleared: ptr(ynab.ClearedUncleared)}},
				{Kind: Update, TxID: "t1", Fields: Patch{Cleared: ptr(ynab.ClearedCleared)}},
			},
			cleared: 90000, uncleared: -5000,
		},
		{
			name: "reconcile counts as cleared", account: "chk",
			ops:     []Op{{Kind: Update, TxID: "t2", Fields: Patch{Cleared: ptr(ynab.ClearedReconciled)}}},
			cleared: 85000, uncleared: 0,
		},
		{
			name: "all accounts", account: "",
			ops:     []Op{{Kind: Update, TxID: "t4", Fields: Patch{Cleared: ptr(ynab.ClearedUncleared)}}},
			cleared: 90000, uncleared: 2000,
		},
		{
			name: "other account's op ignored", account: "chk",
			ops:     []Op{{Kind: Update, TxID: "t4", Fields: Patch{Cleared: ptr(ynab.ClearedUncleared)}}},
			cleared: 90000, uncleared: -5000,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l Log
			for _, op := range tt.ops {
				l.Append(op)
			}
			o := View(testStore(), &l, tt.account)
			assert.Equal(t, tt.cleared, o.Cleared, "cleared")
			assert.Equal(t, tt.uncleared, o.Uncleared, "uncleared")
			assert.Equal(t, tt.cleared+tt.uncleared, o.Working, "working")
		})
	}
}

func TestUpdateSplitLinesOfCreate(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk", Date: "2026-12-12", Amount: -3000, CategoryID: "c1"}})
	subs := []NewSubTx{{Amount: -1000, CategoryID: "c1"}, {Amount: -2000, Memo: "m"}}
	l.Append(Op{Kind: Update, TxID: "local-1", Fields: Patch{CategoryID: ptr(""), SubTransactions: &subs}})
	// Lines on an existing transaction are ignored.
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{SubTransactions: &subs}})
	o := View(testStore(), &l, "chk")
	got := find(t, o, "local-1")
	assert.Empty(t, got.CategoryID)
	assert.Equal(t, []ynab.SubTransaction{
		{ID: "local-1-0", TransactionID: "local-1", Amount: -1000, CategoryID: "c1"},
		{ID: "local-1-1", TransactionID: "local-1", Amount: -2000, Memo: "m"},
	}, got.SubTransactions)
	assert.Empty(t, find(t, o, "t1").SubTransactions)
}
