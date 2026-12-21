package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// fullPlan decodes the ynab package's full plan fixture.
func fullPlan(t *testing.T) (ynab.PlanDetail, int64) {
	t.Helper()
	return loadPlan(t, "plan_full.json")
}

// loadPlan decodes a plan fixture from the ynab package's testdata.
func loadPlan(t *testing.T, name string) (ynab.PlanDetail, int64) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "ynab", "testdata", name))
	require.NoError(t, err)
	var resp struct {
		Data struct {
			Plan            ynab.PlanDetail `json:"plan"`
			ServerKnowledge int64           `json:"server_knowledge"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(b, &resp))
	return resp.Data.Plan, resp.Data.ServerKnowledge
}

// withDeleted is the full fixture plus one deleted entity of every kind and
// a closed account.
func withDeleted(t *testing.T) *Store {
	t.Helper()
	p, sk := fullPlan(t)
	p.Accounts = append(p.Accounts,
		ynab.Account{ID: "acct-gone", Name: "Gone", Deleted: true},
		ynab.Account{ID: "acct-old", Name: "Old card", Closed: true},
	)
	p.Payees = append(p.Payees, ynab.Payee{ID: "payee-gone", Name: "Gone", Deleted: true})
	p.CategoryGroups = append(p.CategoryGroups,
		ynab.CategoryGroup{ID: "group-gone", Name: "Gone", Deleted: true})
	p.Categories = append(p.Categories,
		ynab.Category{ID: "cat-gone", CategoryGroupID: "group-everyday", Name: "Gone", Deleted: true},
		ynab.Category{ID: "cat-orphan", CategoryGroupID: "group-gone", Name: "Orphan"},
	)
	p.Months = append(p.Months, ynab.Month{Month: "2026-10-01", Deleted: true})
	p.Months[1].Categories = append(p.Months[1].Categories,
		ynab.Category{ID: "cat-gone", CategoryGroupID: "group-everyday", Deleted: true})
	p.Transactions = append(p.Transactions, ynab.Transaction{
		ID: "txn-gone", Date: "2026-12-15", Amount: -999000, Cleared: ynab.ClearedCleared,
		AccountID: "acct-checking", Deleted: true,
	})
	p.SubTransactions = append(p.SubTransactions, ynab.SubTransaction{
		ID: "sub-costco-gone", TransactionID: "txn-costco", Amount: -1000, Deleted: true,
	})
	return FromPlan(p, sk)
}

func TestFromPlan(t *testing.T) {
	p, sk := fullPlan(t)
	s := FromPlan(p, sk)
	assert.Equal(t, "plan-1", s.PlanID)
	assert.Equal(t, int64(100), s.ServerKnowledge)
}

func TestAccounts(t *testing.T) {
	s := withDeleted(t)
	var names []string
	for _, a := range s.Accounts() {
		names = append(names, a.Name)
	}
	assert.Equal(t, []string{"Checking", "Savings"}, names)
}

func TestTransactions(t *testing.T) {
	tests := []struct {
		name      string
		accountID string
		want      []string
	}{
		{"checking", "acct-checking", []string{"txn-grocer", "txn-employer", "txn-costco", "txn-xfer-out"}},
		{"savings", "acct-savings", []string{"txn-xfer-in"}},
		// Same date: ordered by id.
		{"all accounts", "", []string{"txn-grocer", "txn-employer", "txn-costco", "txn-xfer-in", "txn-xfer-out"}},
		{"unknown account", "acct-none", nil},
	}
	s := withDeleted(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var ids []string
			for _, tx := range s.Transactions(tt.accountID) {
				ids = append(ids, tx.ID)
			}
			assert.Equal(t, tt.want, ids)
		})
	}
}

func TestTransactionsSubTransactions(t *testing.T) {
	s := withDeleted(t)
	txs := s.Transactions("acct-checking")
	require.Equal(t, "txn-costco", txs[2].ID)
	var ids []string
	for _, st := range txs[2].SubTransactions {
		ids = append(ids, st.ID)
	}
	assert.Equal(t, []string{"sub-costco-1", "sub-costco-2"}, ids)
	assert.Empty(t, txs[0].SubTransactions)

	// Callers cannot change the store through a returned slice.
	txs[2].SubTransactions[0].Memo = "changed"
	assert.Equal(t, "Food", s.Transactions("acct-checking")[2].SubTransactions[0].Memo)
}

func TestPayees(t *testing.T) {
	s := withDeleted(t)
	var names []string
	for _, p := range s.Payees() {
		names = append(names, p.Name)
	}
	assert.Equal(t, []string{"Costco", "Employer", "Grocer", "Transfer : Checking", "Transfer : Savings"}, names)
}

func TestCategories(t *testing.T) {
	s := withDeleted(t)
	got := map[string][]string{}
	var order []string
	for _, g := range s.Categories() {
		order = append(order, g.Name)
		got[g.Name] = []string{}
		for _, c := range g.Categories {
			got[g.Name] = append(got[g.Name], c.Name)
		}
	}
	assert.Equal(t, []string{"Everyday", "Internal Master Category"}, order)
	assert.Equal(t, map[string][]string{
		"Everyday":                 {"Groceries", "Household"},
		"Internal Master Category": {"Inflow: Ready to Assign"},
	}, got)
}

func TestMonth(t *testing.T) {
	tests := []struct {
		ym       string
		wantOK   bool
		wantNote string
		wantCats int
	}{
		{"2026-12", true, "Holidays", 3},
		{"2026-11", true, "", 3},
		{"2026-10", false, "", 0}, // deleted
		{"2027-01", false, "", 0},
	}
	s := withDeleted(t)
	for _, tt := range tests {
		t.Run(tt.ym, func(t *testing.T) {
			m, ok := s.Month(tt.ym)
			require.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.wantNote, m.Note)
			assert.Len(t, m.Categories, tt.wantCats)
		})
	}
}

func TestMonths(t *testing.T) {
	assert.Equal(t, []string{"2026-11", "2026-12"}, withDeleted(t).Months(), "deleted month left out, oldest first")
}

func TestBalances(t *testing.T) {
	tests := []struct {
		name                        string
		accountID                   string
		cleared, uncleared, working money.Milli
	}{
		// Reconciled txn-xfer-out counts as cleared; deleted txn-gone is ignored.
		{"checking", "acct-checking", 1820000, -54200, 1765800},
		{"savings", "acct-savings", 500000, 0, 500000},
		{"all accounts", "", 2320000, -54200, 2265800},
		{"unknown account", "acct-none", 0, 0, 0},
	}
	s := withDeleted(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, u, w := s.Balances(tt.accountID)
			assert.Equal(t, tt.cleared, c, "cleared")
			assert.Equal(t, tt.uncleared, u, "uncleared")
			assert.Equal(t, tt.working, w, "working")
		})
	}
}

func TestClone(t *testing.T) {
	p, sk := fullPlan(t)
	s := FromPlan(p, sk)
	before := s.Transactions("")

	c := s.Clone()
	c.Merge(ynab.PlanDetail{Transactions: []ynab.Transaction{{ID: before[0].ID, Deleted: true}}}, sk+1)

	assert.Equal(t, before, s.Transactions(""), "merging into the clone leaves the original alone")
	assert.Equal(t, sk, s.ServerKnowledge)
	assert.Len(t, c.Transactions(""), len(before)-1)
	assert.Equal(t, sk+1, c.ServerKnowledge)
}
