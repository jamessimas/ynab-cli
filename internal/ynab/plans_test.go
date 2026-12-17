package ynab

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recordingServer replies with fixture and records the last request URL.
func recordingServer(t *testing.T, fixtureName string) (*Client, *url.URL) {
	t.Helper()
	got := &url.URL{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = *r.URL
		assert.Equal(t, http.MethodGet, r.Method)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(fixture(t, fixtureName))
	}))
	t.Cleanup(srv.Close)
	return New(secret, WithBaseURL(srv.URL), WithHTTPClient(srv.Client())), got
}

func TestListPlans(t *testing.T) {
	c, got := recordingServer(t, "plans_list.json")

	plans, err := c.ListPlans(context.Background())
	require.NoError(t, err)

	assert.Equal(t, "/plans", got.Path)
	assert.Empty(t, got.RawQuery)
	require.Len(t, plans, 2)
	assert.Equal(t, PlanSummary{
		ID:             "plan-1",
		Name:           "Household",
		LastModifiedOn: "2026-12-11T18:02:11Z",
		FirstMonth:     "2026-11-01",
		LastMonth:      "2026-12-01",
	}, plans[0])
	assert.Equal(t, "Side business", plans[1].Name)
}

func TestGetPlanQuery(t *testing.T) {
	since := int64(100)
	tests := []struct {
		name      string
		planID    string
		since     *int64
		wantPath  string // escaped
		wantQuery url.Values
	}{
		{name: "full", planID: "plan-1", wantPath: "/plans/plan-1", wantQuery: url.Values{}},
		{name: "delta", planID: "plan-1", since: &since, wantPath: "/plans/plan-1",
			wantQuery: url.Values{"last_knowledge_of_server": {"100"}}},
		{name: "zero is still sent", planID: "plan-1", since: new(int64), wantPath: "/plans/plan-1",
			wantQuery: url.Values{"last_knowledge_of_server": {"0"}}},
		{name: "id is escaped", planID: "a/b?c", wantPath: "/plans/a%2Fb%3Fc", wantQuery: url.Values{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := recordingServer(t, "plan_delta.json")

			_, _, err := c.GetPlan(context.Background(), tt.planID, tt.since)
			require.NoError(t, err)

			assert.Equal(t, tt.wantPath, got.EscapedPath())
			assert.Equal(t, tt.wantQuery, got.Query())
		})
	}
}

func TestGetPlanFull(t *testing.T) {
	c, _ := recordingServer(t, "plan_full.json")

	plan, knowledge, err := c.GetPlan(context.Background(), "plan-1", nil)
	require.NoError(t, err)

	assert.Equal(t, int64(100), knowledge)
	assert.Equal(t, "plan-1", plan.ID)
	assert.Equal(t, "Household", plan.Name)
	assert.Len(t, plan.Accounts, 2)
	assert.Len(t, plan.Payees, 5)
	assert.Len(t, plan.CategoryGroups, 2)
	assert.Len(t, plan.Categories, 3)
	assert.Len(t, plan.Transactions, 5)
	assert.Len(t, plan.SubTransactions, 2)

	// Accounts: milliunit balances, nullable fields decode to "".
	checking := plan.Accounts[0]
	assert.Equal(t, int64(4210330), checking.ClearedBalance)
	assert.Equal(t, int64(-54200), checking.UnclearedBalance)
	assert.Equal(t, "payee-xfer-checking", checking.TransferPayeeID)
	assert.Empty(t, plan.Accounts[1].LastReconciledAt)

	// Months carry their own category amounts.
	require.Len(t, plan.Months, 2)
	assert.Equal(t, "2026-11-01", plan.Months[0].Month)
	require.Len(t, plan.Months[0].Categories, 3)
	assert.Equal(t, int64(350000), plan.Months[0].Categories[1].Budgeted)
	assert.Equal(t, int64(225800), plan.Months[1].Categories[1].Balance)

	// Transfer: payee and both transactions point across.
	var transferPayees []string
	for _, p := range plan.Payees {
		if p.TransferAccountID != "" {
			transferPayees = append(transferPayees, p.Name)
		}
	}
	assert.Equal(t, []string{"Transfer : Checking", "Transfer : Savings"}, transferPayees)
	out := findTxn(t, plan, "txn-xfer-out")
	assert.Equal(t, "acct-savings", out.TransferAccountID)
	assert.Equal(t, "txn-xfer-in", out.TransferTransactionID)
	assert.Equal(t, ClearedReconciled, out.Cleared)

	// Split: subtransactions link to the parent and sum to its amount.
	split := findTxn(t, plan, "txn-costco")
	var subs []SubTransaction
	var sum int64
	for _, s := range plan.SubTransactions {
		if s.TransactionID == split.ID {
			subs = append(subs, s)
			sum += s.Amount
		}
	}
	require.Len(t, subs, 2)
	assert.Equal(t, split.Amount, sum)
	assert.Equal(t, SubTransaction{
		ID: "sub-costco-1", TransactionID: "txn-costco", Amount: -120000,
		Memo: "Food", CategoryID: "cat-groceries",
	}, subs[0])
	assert.Equal(t, "cat-household", subs[1].CategoryID)

	grocer := findTxn(t, plan, "txn-grocer")
	assert.Equal(t, "red", grocer.FlagColor)
	assert.Equal(t, ClearedUncleared, grocer.Cleared)
	assert.False(t, grocer.Approved)
}

func TestGetPlanDelta(t *testing.T) {
	c, _ := recordingServer(t, "plan_delta.json")

	since := int64(100)
	plan, knowledge, err := c.GetPlan(context.Background(), "plan-1", &since)
	require.NoError(t, err)

	assert.Equal(t, int64(105), knowledge)
	assert.Empty(t, plan.Accounts)
	assert.Empty(t, plan.Payees)
	assert.Empty(t, plan.Months)
	assert.Empty(t, plan.SubTransactions)
	require.Len(t, plan.Transactions, 3)

	changed := findTxn(t, plan, "txn-grocer")
	assert.False(t, changed.Deleted)
	assert.Equal(t, ClearedCleared, changed.Cleared)
	assert.Equal(t, "Weekly shop", changed.Memo)
	assert.Empty(t, changed.FlagColor)

	assert.True(t, findTxn(t, plan, "txn-employer").Deleted)

	added := findTxn(t, plan, "txn-new")
	assert.False(t, added.Deleted)
	assert.Equal(t, int64(-12500), added.Amount)
	assert.Equal(t, "blue", added.FlagColor)
}

func TestGetPlanErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		file   string
	}{
		{name: "not found", status: http.StatusNotFound, file: "error_404.json"},
		{name: "rate limited", status: http.StatusTooManyRequests, file: "error_429.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := serve(t, tt.status, fixture(t, tt.file), "")

			_, knowledge, err := c.GetPlan(context.Background(), "plan-1", nil)
			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.status, apiErr.Status)
			assert.Zero(t, knowledge)
			assert.NotContains(t, err.Error(), secret)

			_, err = c.ListPlans(context.Background())
			require.ErrorAs(t, err, &apiErr)
			assert.NotContains(t, err.Error(), secret)
		})
	}
}

func findTxn(t *testing.T, plan PlanDetail, id string) Transaction {
	t.Helper()
	for _, tx := range plan.Transactions {
		if tx.ID == id {
			return tx
		}
	}
	require.FailNow(t, "transaction not found", id)
	return Transaction{}
}
