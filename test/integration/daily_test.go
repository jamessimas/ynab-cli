//go:build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// addRemoteChanges makes changes on another device after the cache was
// written: a new uncleared t6 and a memo on t5.
func addRemoteChanges(srv *fakeServer) {
	srv.remote(func(f *fakeServer) {
		f.putTx(ynab.Transaction{ID: "t6", Date: "2026-12-16", Amount: -5_000, Cleared: "uncleared",
			Approved: true, AccountID: "chk", PayeeID: "grocer", CategoryID: "groceries"})
		t5 := f.txs["t5"].v
		t5.Memo = "opening deposit"
		f.putTx(t5)
	})
}

func TestDailyLoop(t *testing.T) {
	e := newEnv(t)
	addRemoteChanges(e.srv)
	e.start()
	require.Equal(t, []request{{"GET", "/plans/plan-1?last_knowledge_of_server=10", ""}}, e.since(e.startReq),
		"startup renders the cache, then pulls a delta")
	golden.Assert(t, "daily_after_pull", e.view())

	// Rows: t6, t1, t2, t3, t4, t5; the cursor stayed on t1 when t6 came
	// in above it. Clear the top three in visual mode.
	e.keys("g", "v", "j", "j", "c")
	// Change t3's payee to Costco.
	e.keys("j", "l", "i", "Costco", "enter")
	// Delete t4.
	e.keys("j", "d", "y")
	// Add 30.00 at Grocer and split it 20.00 Groceries, 10.00 Household.
	e.keys("a", "tab", "Grocer", "tab", "Groceries", "tab", "party", "tab", "30", "enter")
	e.keys("s", "i", "Household", "enter", "l", "l", "i", "10", "enter")
	e.keys("k", "i", "backspace", "backspace", "backspace", "backspace", "backspace", "20", "enter")
	golden.Assert(t, "daily_staged", e.view())

	before := len(e.srv.Requests())
	e.keys("r")
	assert.Equal(t, []request{
		{"POST", "/plans/plan-1/transactions", `{"transactions":[{"account_id":"chk","date":"2026-12-20",` +
			`"amount":-30000,"payee_id":"grocer","memo":"party","cleared":"uncleared","approved":true,` +
			`"subtransactions":[{"amount":-20000,"category_id":"groceries"},{"amount":-10000,"category_id":"household"}]}]}`},
		{"PATCH", "/plans/plan-1/transactions", `{"transactions":[{"id":"t6","cleared":"cleared"},` +
			`{"id":"t1","cleared":"cleared"},{"id":"t2","cleared":"cleared"},{"id":"t3","payee_id":"costco"}]}`},
		{"DELETE", "/plans/plan-1/transactions/t4", ""},
		{"GET", "/plans/plan-1?last_knowledge_of_server=11", ""},
	}, e.since(before), "one POST, one PATCH, one DELETE, then one delta GET")

	// The server holds the changes, and the pull brought them back.
	t3, _ := e.srv.tx("t3")
	assert.Equal(t, "costco", t3.PayeeID)
	t4, _ := e.srv.tx("t4")
	assert.True(t, t4.Deleted)
	log, err := stage.LoadLog(e.be.stateDir)
	require.NoError(t, err)
	assert.Zero(t, log.Len(), "every op left the saved log")
	golden.Assert(t, "daily_pushed", e.view())

	// The split comes back from the server; expand it.
	e.keys("g", "enter")
	golden.Assert(t, "daily_split_expanded", e.view())
}

func TestPatchFailureKeepsOpsStaged(t *testing.T) {
	e := newEnv(t).start()
	e.srv.setFailPatch(true)
	e.keys("c", "j", "f", "1") // clear t1, flag t2: one PATCH
	before := len(e.srv.Requests())
	e.keys("r")
	reqs := e.since(before)
	require.Len(t, reqs, 2)
	assert.Equal(t, "PATCH", reqs[0].Method)
	assert.Equal(t, request{"GET", "/plans/plan-1?last_knowledge_of_server=10", ""}, reqs[1], "the pull still runs")

	log, err := stage.LoadLog(e.be.stateDir)
	require.NoError(t, err)
	ops := log.Ops()
	require.Len(t, ops, 2, "both ops stay staged")
	for _, op := range ops {
		assert.Equal(t, "update transactions: ynab: HTTP 400 bad_request: patch refused by test", op.Err)
	}
	t1, _ := e.srv.tx("t1")
	assert.Equal(t, "uncleared", t1.Cleared, "nothing changed on the server")
	golden.Assert(t, "patch_failed", e.view())

	// Once the server accepts it, r sends the same PATCH again.
	e.srv.setFailPatch(false)
	e.keys("r")
	log, err = stage.LoadLog(e.be.stateDir)
	require.NoError(t, err)
	assert.Zero(t, log.Len())
	t1, _ = e.srv.tx("t1")
	assert.Equal(t, "cleared", t1.Cleared)
}
