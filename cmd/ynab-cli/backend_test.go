package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// testBackend serves the ynab package's fixtures.
func testBackend(t *testing.T) backend {
	t.Helper()
	fixture := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("..", "..", "internal", "ynab", "testdata", name))
		require.NoError(t, err)
		return b
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /plans", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(fixture("plans_list.json"))
	})
	mux.HandleFunc("PATCH /plans/plan-1/transactions", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(fixture("transactions_save.json"))
	})
	mux.HandleFunc("GET /plans/plan-1", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Rate-Limit", "7/200")
		_, _ = w.Write(fixture("plan_full.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return backend{
		client:   ynab.New("tok", ynab.WithBaseURL(srv.URL)),
		cacheDir: t.TempDir(),
		stateDir: t.TempDir(),
	}
}

func TestBackend(t *testing.T) {
	b := testBackend(t)
	ctx := context.Background()

	plans, err := b.Plans(ctx)
	require.NoError(t, err)
	assert.Equal(t, []ui.Plan{{ID: "plan-1", Name: "Household"}, {ID: "plan-2", Name: "Side business"}}, plans)

	_, err = b.LoadCache("plan-1")
	assert.ErrorIs(t, err, store.ErrNoCache)

	s, err := b.FullLoad(ctx, "plan-1")
	require.NoError(t, err)
	assert.Equal(t, int64(100), s.ServerKnowledge)
	assert.NotEmpty(t, s.Accounts())
	used, limit := b.RateLimit()
	assert.Equal(t, [2]int{7, 200}, [2]int{used, limit})

	cached, err := b.LoadCache("plan-1")
	require.NoError(t, err, "a full load saves the cache")
	assert.Equal(t, s.Accounts(), cached.Accounts())
	require.NoError(t, b.Pull(ctx, cached))

	require.NoError(t, b.SaveState(state.State{PlanID: "plan-1", AccountID: "a"}))
	st, err := state.Load(b.stateDir)
	require.NoError(t, err)
	assert.Equal(t, state.State{PlanID: "plan-1", AccountID: "a"}, st)

	_, err = b.FullLoad(ctx, "missing")
	assert.Error(t, err)

	memo := "m"
	l := &stage.Log{}
	l.Append(stage.Op{Kind: stage.Update, TxID: "t1", Fields: stage.Patch{Memo: &memo}})
	require.NoError(t, b.SaveLog(l))
	saved, err := stage.LoadLog(b.stateDir)
	require.NoError(t, err)
	assert.Equal(t, l.Ops(), saved.Ops())

	res, err := b.Refresh(ctx, l, cached)
	require.NoError(t, err)
	assert.Equal(t, 1, res.Updated)
	assert.Zero(t, l.Len(), "the pushed op leaves the log")
}
