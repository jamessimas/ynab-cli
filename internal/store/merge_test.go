package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// fromFull builds a store from the full plan fixture.
func fromFull(t *testing.T) *Store {
	t.Helper()
	return FromPlan(fullPlan(t))
}

// txn returns the stored transaction with id, failing if it is missing.
func txn(t *testing.T, s *Store, id string) ynab.Transaction {
	t.Helper()
	tx, ok := s.transactions[id]
	require.True(t, ok, "transaction %s missing", id)
	return tx
}

func subIDs(tx ynab.Transaction) []string {
	var ids []string
	for _, st := range tx.SubTransactions {
		ids = append(ids, st.ID)
	}
	return ids
}

// splitDelta changes the Costco split: one line edited, one deleted, one
// added, plus a line whose parent the store does not hold.
func splitDelta() ynab.PlanDetail {
	return ynab.PlanDetail{
		ID: "plan-1",
		Transactions: []ynab.Transaction{{
			ID: "txn-costco", Date: "2026-12-09", Amount: -180000, Memo: "Bulk run",
			Cleared: ynab.ClearedCleared, Approved: true, AccountID: "acct-checking", PayeeID: "payee-costco",
		}},
		SubTransactions: []ynab.SubTransaction{
			{ID: "sub-costco-1", TransactionID: "txn-costco", Amount: -100000, Memo: "Food and snacks", CategoryID: "cat-groceries"},
			{ID: "sub-costco-2", TransactionID: "txn-costco", Amount: -60000, CategoryID: "cat-household", Deleted: true},
			{ID: "sub-costco-3", TransactionID: "txn-costco", Amount: -80000, CategoryID: "cat-household"},
			{ID: "sub-orphan", TransactionID: "txn-none", Amount: -1000},
		},
	}
}

func TestMergeDeltaFixture(t *testing.T) {
	s := fromFull(t)
	delta, sk := loadPlan(t, "plan_delta.json")
	s.Merge(delta, sk)

	assert.Equal(t, int64(105), s.ServerKnowledge)
	assert.Equal(t, []string{"txn-new", "txn-grocer", "txn-costco", "txn-xfer-out"},
		ids(s.Transactions("acct-checking")))

	// Changed: every field comes from the delta.
	g := txn(t, s, "txn-grocer")
	assert.Equal(t, "Weekly shop", g.Memo)
	assert.Equal(t, ynab.ClearedCleared, g.Cleared)
	assert.True(t, g.Approved)
	assert.Empty(t, g.FlagColor)

	// New.
	n := txn(t, s, "txn-new")
	assert.Equal(t, int64(-12500), n.Amount)
	assert.Equal(t, "blue", n.FlagColor)

	// Untouched split keeps its lines.
	assert.Equal(t, []string{"sub-costco-1", "sub-costco-2"}, subIDs(txn(t, s, "txn-costco")))

	// Balances follow: paycheck gone, grocer now cleared, new uncleared row.
	c, u, w := s.Balances("acct-checking")
	assert.Equal(t, money.Milli(-734200), c)
	assert.Equal(t, money.Milli(-12500), u)
	assert.Equal(t, money.Milli(-746700), w)
}

func TestMergeSplitChange(t *testing.T) {
	s := fromFull(t)
	s.Merge(splitDelta(), 101)

	tx := txn(t, s, "txn-costco")
	assert.Equal(t, "Bulk run", tx.Memo)
	assert.Equal(t, []string{"sub-costco-1", "sub-costco-3"}, subIDs(tx))
	assert.Equal(t, "Food and snacks", tx.SubTransactions[0].Memo)
	assert.Equal(t, int64(-100000), tx.SubTransactions[0].Amount)
	_, ok := s.transactions["txn-none"]
	assert.False(t, ok, "orphan subtransaction must not create a transaction")
}

func TestMergeSubTransactions(t *testing.T) {
	costco := ynab.Transaction{ID: "txn-costco", Date: "2026-12-09", Amount: -180000,
		Cleared: ynab.ClearedCleared, AccountID: "acct-checking", Memo: "edited"}
	tests := []struct {
		name  string
		delta ynab.PlanDetail
		want  []string
	}{
		{"parent changed without lines keeps lines",
			ynab.PlanDetail{Transactions: []ynab.Transaction{costco}},
			[]string{"sub-costco-1", "sub-costco-2"}},
		{"line changed without parent",
			ynab.PlanDetail{SubTransactions: []ynab.SubTransaction{
				{ID: "sub-costco-2", TransactionID: "txn-costco", Amount: -60000, Memo: "Soap"}}},
			[]string{"sub-costco-1", "sub-costco-2"}},
		{"all lines deleted",
			ynab.PlanDetail{Transactions: []ynab.Transaction{costco}, SubTransactions: []ynab.SubTransaction{
				{ID: "sub-costco-1", TransactionID: "txn-costco", Deleted: true},
				{ID: "sub-costco-2", TransactionID: "txn-costco", Deleted: true}}},
			nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := fromFull(t)
			s.Merge(tt.delta, 101)
			assert.Equal(t, tt.want, subIDs(txn(t, s, "txn-costco")))
		})
	}
}

func TestMergeDeletedSplitDropsLines(t *testing.T) {
	s := fromFull(t)
	s.Merge(ynab.PlanDetail{Transactions: []ynab.Transaction{{ID: "txn-costco", Deleted: true}}}, 101)
	_, ok := s.transactions["txn-costco"]
	assert.False(t, ok)

	// A late line for the deleted split is ignored.
	s.Merge(ynab.PlanDetail{SubTransactions: []ynab.SubTransaction{
		{ID: "sub-costco-1", TransactionID: "txn-costco", Amount: -1}}}, 102)
	_, ok = s.transactions["txn-costco"]
	assert.False(t, ok)
}

func TestMergeOtherEntities(t *testing.T) {
	s := fromFull(t)
	s.Merge(ynab.PlanDetail{
		Accounts: []ynab.Account{
			{ID: "acct-savings", Name: "Rainy day", Type: "savings", OnBudget: true},
			{ID: "acct-visa", Name: "Visa", Type: "creditCard", OnBudget: true},
			{ID: "acct-checking", Deleted: true},
		},
		Payees:         []ynab.Payee{{ID: "payee-costco", Deleted: true}, {ID: "payee-bakery", Name: "Bakery"}},
		CategoryGroups: []ynab.CategoryGroup{{ID: "group-everyday", Name: "Daily"}},
		Categories: []ynab.Category{
			{ID: "cat-household", Deleted: true},
			{ID: "cat-fun", CategoryGroupID: "group-everyday", Name: "Fun"},
		},
		Months: []ynab.Month{
			{Month: "2026-12-01", Note: "Updated", Categories: []ynab.Category{
				{ID: "cat-groceries", CategoryGroupID: "group-everyday", Name: "Groceries", Budgeted: 450000},
				{ID: "cat-household", Deleted: true},
				{ID: "cat-fun", CategoryGroupID: "group-everyday", Name: "Fun", Budgeted: 20000},
			}},
			{Month: "2026-11-01", Deleted: true},
		},
	}, 110)

	var accts []string
	for _, a := range s.Accounts() {
		accts = append(accts, a.Name)
	}
	assert.Equal(t, []string{"Rainy day", "Visa"}, accts)

	var payees []string
	for _, p := range s.Payees() {
		payees = append(payees, p.Name)
	}
	assert.Equal(t, []string{"Bakery", "Employer", "Grocer", "Transfer : Checking", "Transfer : Savings"}, payees)

	groups := s.Categories()
	require.Len(t, groups, 2)
	assert.Equal(t, "Daily", groups[0].Name)
	var cats []string
	for _, c := range groups[0].Categories {
		cats = append(cats, c.Name)
	}
	assert.Equal(t, []string{"Fun", "Groceries"}, cats)

	m, ok := s.Month("2026-12")
	require.True(t, ok)
	assert.Equal(t, "Updated", m.Note)
	budgeted := map[string]int64{}
	for _, c := range m.Categories {
		budgeted[c.ID] = c.Budgeted
	}
	assert.Equal(t, map[string]int64{"cat-rta": 0, "cat-groceries": 450000, "cat-fun": 20000}, budgeted)
	_, ok = s.Month("2026-11")
	assert.False(t, ok)
}

func TestMergeIdempotent(t *testing.T) {
	delta, sk := loadPlan(t, "plan_delta.json")
	once, twice := fromFull(t), fromFull(t)
	once.Merge(delta, sk)
	once.Merge(splitDelta(), sk+1)
	for range 2 {
		twice.Merge(delta, sk)
		twice.Merge(splitDelta(), sk+1)
	}
	assert.Equal(t, once, twice)
}

func TestMergeDoesNotAliasDelta(t *testing.T) {
	s := fromFull(t)
	delta := splitDelta()
	s.Merge(delta, 101)
	delta.SubTransactions[0].Memo = "changed"
	assert.Equal(t, "Food and snacks", txn(t, s, "txn-costco").SubTransactions[0].Memo)
}

func ids(txs []ynab.Transaction) []string {
	var out []string
	for _, tx := range txs {
		out = append(out, tx.ID)
	}
	return out
}
