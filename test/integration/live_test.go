//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/sync"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// maxLiveRequests caps the smoke test's requests; YNAB allows 200 an hour.
const maxLiveRequests = 15

// counter counts the requests sent through it.
type counter struct{ n atomic.Int32 }

func (c *counter) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n.Add(1)
	return http.DefaultTransport.RoundTrip(r)
}

// TestLiveSmoke creates, updates, clears and deletes one transaction in a
// real, throwaway YNAB plan, checking each step with a delta pull. It runs
// only when YNAB_TEST_TOKEN and YNAB_TEST_PLAN_ID are set.
func TestLiveSmoke(t *testing.T) {
	token, planID := os.Getenv("YNAB_TEST_TOKEN"), os.Getenv("YNAB_TEST_PLAN_ID")
	if token == "" || planID == "" {
		t.Skip("set YNAB_TEST_TOKEN and YNAB_TEST_PLAN_ID to run against a real plan")
	}
	ctx := context.Background()
	reqs := &counter{}
	client := ynab.New(token, ynab.WithHTTPClient(&http.Client{Transport: reqs, Timeout: 30 * time.Second}))
	cache := t.TempDir()
	defer func() {
		n := int(reqs.n.Load())
		t.Logf("%d requests", n)
		assert.LessOrEqual(t, n, maxLiveRequests)
	}()

	// Full load, to find an open on-plan account.
	s := store.FromPlan(ynab.PlanDetail{ID: planID}, 0)
	require.NoError(t, sync.Pull(ctx, client, s, cache))
	var account string
	for _, a := range s.Accounts() {
		if a.OnBudget {
			account = a.ID
			break
		}
	}
	require.NotEmpty(t, account, "the test plan needs an open on-plan account")

	// refresh pushes the log and pulls a delta; every op must leave the log.
	var log stage.Log
	refresh := func(step string) {
		t.Helper()
		_, err := sync.Refresh(ctx, client, &log, s, cache)
		require.NoError(t, err, step)
		require.Zero(t, log.Len(), step)
	}
	// Yesterday: the API refuses future dates, and its day may differ from ours.
	date := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	memo := fmt.Sprintf("ynab-cli smoke %d", time.Now().UnixNano())

	log.Append(stage.Op{Kind: stage.Create, New: &stage.NewTx{
		AccountID: account, Date: date, Amount: -1_230, PayeeName: "ynab-cli smoke test",
		Memo: memo, Cleared: ynab.ClearedUncleared,
	}})
	refresh("create")
	id := findByMemo(t, s, account, memo)
	t.Cleanup(func() {
		// Leave nothing behind if a later step fails.
		if _, ok := txByID(s, account, id); ok {
			_ = client.DeleteTransaction(ctx, planID, id)
		}
	})

	amount, memo2 := int64(-4_560), memo+" updated"
	log.Append(stage.Op{Kind: stage.Update, TxID: id, Fields: stage.Patch{Amount: &amount, Memo: &memo2}})
	refresh("update")
	tx, _ := txByID(s, account, id)
	assert.Equal(t, amount, tx.Amount)
	assert.Equal(t, memo2, tx.Memo)

	cleared := ynab.ClearedCleared
	log.Append(stage.Op{Kind: stage.Update, TxID: id, Fields: stage.Patch{Cleared: &cleared}})
	refresh("clear")
	tx, _ = txByID(s, account, id)
	assert.Equal(t, ynab.ClearedCleared, tx.Cleared)

	log.Append(stage.Op{Kind: stage.Delete, TxID: id})
	refresh("delete")
	_, ok := txByID(s, account, id)
	assert.False(t, ok, "the delta pull removed the deleted transaction")
}

func txByID(s *store.Store, account, id string) (ynab.Transaction, bool) {
	for _, t := range s.Transactions(account) {
		if t.ID == id {
			return t, true
		}
	}
	return ynab.Transaction{}, false
}

func findByMemo(t *testing.T, s *store.Store, account, memo string) string {
	t.Helper()
	for _, tx := range s.Transactions(account) {
		if tx.Memo == memo {
			return tx.ID
		}
	}
	require.FailNow(t, "created transaction not found after the pull", memo)
	return ""
}
