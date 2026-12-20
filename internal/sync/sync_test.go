package sync

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// fakeClient records calls and fails the methods named in fail.
type fakeClient struct {
	fail    map[string]error // method name -> error
	calls   []string
	creates []ynab.SaveTransaction
	updates []ynab.SaveTransactionWithID
	deletes []string
	since   []*int64
	plan    ynab.PlanDetail
	sk      int64
}

func (f *fakeClient) record(name string) error {
	f.calls = append(f.calls, name)
	return f.fail[name]
}

func (f *fakeClient) GetPlan(_ context.Context, _ string, since *int64) (ynab.PlanDetail, int64, error) {
	if since != nil {
		v := *since
		since = &v
	}
	f.since = append(f.since, since)
	if err := f.record("GetPlan"); err != nil {
		return ynab.PlanDetail{}, 0, err
	}
	return f.plan, f.sk, nil
}

func (f *fakeClient) CreateTransactions(_ context.Context, _ string, txns []ynab.SaveTransaction) ([]ynab.Transaction, int64, error) {
	f.creates = append(f.creates, txns...)
	return nil, 0, f.record("Create")
}

func (f *fakeClient) UpdateTransactions(_ context.Context, _ string, txns []ynab.SaveTransactionWithID) ([]ynab.Transaction, int64, error) {
	f.updates = append(f.updates, txns...)
	return nil, 0, f.record("Update")
}

func (f *fakeClient) DeleteTransaction(_ context.Context, _, id string) error {
	f.deletes = append(f.deletes, id)
	return f.record("Delete")
}

func (f *fakeClient) RateLimit() (int, int) { return len(f.calls), 200 }

func ptr[T any](v T) *T { return &v }

// testLog stages a create, a create later deleted (a noop), an update of
// txn-a and deletes of txn-b and txn-c.
func testLog() *stage.Log {
	l := &stage.Log{}
	newTx := &stage.NewTx{AccountID: "chk", Date: "2026-12-12", Amount: -1000, Cleared: ynab.ClearedUncleared}
	l.Append(stage.Op{Kind: stage.Create, New: newTx})                                              // 0: local-1
	l.Append(stage.Op{Kind: stage.Update, TxID: "txn-a", Fields: stage.Patch{Memo: ptr("m")}})      // 1
	l.Append(stage.Op{Kind: stage.Create, New: newTx})                                              // 2: local-2
	l.Append(stage.Op{Kind: stage.Delete, TxID: "local-2"})                                         // 3
	l.Append(stage.Op{Kind: stage.Delete, TxID: "txn-b"})                                           // 4
	l.Append(stage.Op{Kind: stage.Update, TxID: "txn-a", Fields: stage.Patch{Approved: ptr(true)}}) // 5
	l.Append(stage.Op{Kind: stage.Delete, TxID: "txn-c"})                                           // 6
	return l
}

func TestPush(t *testing.T) {
	boom := errors.New("boom")
	limited := &ynab.APIError{Status: 429, Name: "too_many_requests"}
	tests := []struct {
		name      string
		fail      map[string]error
		wantCalls []string
		wantRes   Result
		wantErr   error
		wantKept  []stage.Op // ops left in the log, in order
	}{
		{
			name:      "all succeed",
			wantCalls: []string{"Create", "Update", "Delete", "Delete"},
			wantRes:   Result{Created: 1, Updated: 1, Deleted: 2, RateUsed: 4, RateLimit: 200},
		},
		{
			name:      "patch fails and its ops stay staged",
			fail:      map[string]error{"Update": boom},
			wantCalls: []string{"Create", "Update", "Delete", "Delete"},
			wantRes:   Result{Created: 1, Deleted: 2, Failed: 2, RateUsed: 4, RateLimit: 200},
			wantErr:   boom,
			wantKept: []stage.Op{
				{Kind: stage.Update, TxID: "txn-a", Fields: stage.Patch{Memo: ptr("m")}, Err: "update transactions: boom"},
				{Kind: stage.Update, TxID: "txn-a", Fields: stage.Patch{Approved: ptr(true)}, Err: "update transactions: boom"},
			},
		},
		{
			name:      "rate limit stops the remaining requests",
			fail:      map[string]error{"Update": limited},
			wantCalls: []string{"Create", "Update"},
			wantRes:   Result{Created: 1, Failed: 4, RateUsed: 2, RateLimit: 200},
			wantErr:   ynab.ErrRateLimited,
			wantKept: []stage.Op{
				{Kind: stage.Update, TxID: "txn-a", Fields: stage.Patch{Memo: ptr("m")}, Err: "update transactions: " + limited.Error()},
				{Kind: stage.Delete, TxID: "txn-b", Err: "update transactions: " + limited.Error()},
				{Kind: stage.Update, TxID: "txn-a", Fields: stage.Patch{Approved: ptr(true)}, Err: "update transactions: " + limited.Error()},
				{Kind: stage.Delete, TxID: "txn-c", Err: "update transactions: " + limited.Error()},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fakeClient{fail: tt.fail}
			l := testLog()
			res, err := Push(context.Background(), c, "plan-1", l)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantCalls, c.calls)
			assert.Equal(t, tt.wantRes, res)
			assert.Equal(t, tt.wantKept, l.Ops())

			require.Len(t, c.creates, 1)
			assert.Equal(t, "chk", *c.creates[0].AccountID)
			require.Len(t, c.updates, 1)
			assert.Equal(t, "txn-a", c.updates[0].ID)
			assert.Equal(t, "m", *c.updates[0].Memo)
			assert.True(t, *c.updates[0].Approved)
		})
	}
}

func TestPushKeepsLocalIDsUnique(t *testing.T) {
	c := &fakeClient{fail: map[string]error{"Create": errors.New("boom")}}
	l := testLog()
	_, err := Push(context.Background(), c, "plan-1", l)
	require.Error(t, err)
	require.Equal(t, 1, l.Len())
	assert.Equal(t, "local-3", l.NewLocalID())
}

func TestPushEmptyLog(t *testing.T) {
	c := &fakeClient{}
	l := &stage.Log{}
	res, err := Push(context.Background(), c, "plan-1", l)
	require.NoError(t, err)
	assert.Empty(t, c.calls)
	assert.Equal(t, Result{RateLimit: 200}, res)

	// A log of noops only also makes no write calls, and empties the log.
	l.Append(stage.Op{Kind: stage.Create, New: &stage.NewTx{AccountID: "chk"}})
	l.Append(stage.Op{Kind: stage.Delete, TxID: "local-1"})
	_, err = Push(context.Background(), c, "plan-1", l)
	require.NoError(t, err)
	assert.Empty(t, c.calls)
	assert.Zero(t, l.Len())
}

// testStore is a store of plan-1 holding txn-a, at server knowledge sk.
func testStore(sk int64) *store.Store {
	return store.FromPlan(ynab.PlanDetail{
		ID:           "plan-1",
		Transactions: []ynab.Transaction{{ID: "txn-a", Date: "2026-12-01", Amount: -5000, AccountID: "chk"}},
	}, sk)
}

func TestPull(t *testing.T) {
	tests := []struct {
		name      string
		sk        int64
		wantSince *int64
	}{
		{name: "delta from server knowledge", sk: 100, wantSince: ptr(int64(100))},
		{name: "full load when knowledge is zero", sk: 0, wantSince: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			c := &fakeClient{sk: 105, plan: ynab.PlanDetail{Transactions: []ynab.Transaction{
				{ID: "txn-a", Deleted: true},
				{ID: "txn-new", Date: "2026-12-12", Amount: -2000, AccountID: "chk"},
			}}}
			s := testStore(tt.sk)
			require.NoError(t, Pull(context.Background(), c, s, dir))

			assert.Equal(t, []*int64{tt.wantSince}, c.since)
			assert.Equal(t, int64(105), s.ServerKnowledge)
			txs := s.Transactions("")
			require.Len(t, txs, 1)
			assert.Equal(t, "txn-new", txs[0].ID)

			cached, err := store.Load(dir, "plan-1")
			require.NoError(t, err)
			assert.Equal(t, int64(105), cached.ServerKnowledge)
			assert.Equal(t, txs, cached.Transactions(""))
		})
	}
}

func TestPullError(t *testing.T) {
	dir := t.TempDir()
	c := &fakeClient{fail: map[string]error{"GetPlan": errors.New("offline")}}
	s := testStore(100)
	err := Pull(context.Background(), c, s, dir)
	require.ErrorContains(t, err, "pull plan: offline")
	assert.Equal(t, int64(100), s.ServerKnowledge)
	_, err = store.Load(dir, "plan-1")
	assert.ErrorIs(t, err, store.ErrNoCache)
}

func TestRefresh(t *testing.T) {
	tests := []struct {
		name      string
		fail      map[string]error
		wantCalls []string
		wantSK    int64
		wantErr   string
	}{
		{
			name:      "push then pull",
			wantCalls: []string{"Create", "Update", "Delete", "Delete", "GetPlan"},
			wantSK:    105,
		},
		{
			name:      "failed push still pulls",
			fail:      map[string]error{"Create": errors.New("boom")},
			wantCalls: []string{"Create", "Update", "Delete", "Delete", "GetPlan"},
			wantSK:    105,
			wantErr:   "create transactions: boom",
		},
		{
			name:      "rate-limited push skips the pull",
			fail:      map[string]error{"Create": &ynab.APIError{Status: 429}},
			wantCalls: []string{"Create"},
			wantSK:    100,
			wantErr:   "HTTP 429",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fakeClient{fail: tt.fail, sk: 105}
			s := testStore(100)
			res, err := Refresh(context.Background(), c, testLog(), s, t.TempDir())
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.wantCalls, c.calls)
			assert.Equal(t, tt.wantSK, s.ServerKnowledge)
			assert.Equal(t, len(tt.wantCalls), res.RateUsed)
			assert.Equal(t, 200, res.RateLimit)
		})
	}
}
