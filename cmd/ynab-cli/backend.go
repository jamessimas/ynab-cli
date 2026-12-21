package main

import (
	"context"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/sync"
	"github.com/jamessimas/ynab-cli/internal/ui"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// backend is the UI's I/O: the YNAB client, the cache and the state file.
type backend struct {
	client   *ynab.Client
	cacheDir string
	stateDir string
}

var _ ui.Backend = backend{}

func (b backend) Plans(ctx context.Context) ([]ui.Plan, error) {
	ps, err := b.client.ListPlans(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ui.Plan, len(ps))
	for i, p := range ps {
		out[i] = ui.Plan{ID: p.ID, Name: p.Name}
	}
	return out, nil
}

func (b backend) LoadCache(planID string) (*store.Store, error) {
	return store.Load(b.cacheDir, planID)
}

func (b backend) FullLoad(ctx context.Context, planID string) (*store.Store, error) {
	s := store.FromPlan(ynab.PlanDetail{ID: planID}, 0)
	if err := sync.Pull(ctx, b.client, s, b.cacheDir); err != nil {
		return nil, err
	}
	return s, nil
}

func (b backend) Pull(ctx context.Context, s *store.Store) error {
	return sync.Pull(ctx, b.client, s, b.cacheDir)
}

func (b backend) RateLimit() (used, limit int) { return b.client.RateLimit() }

func (b backend) SaveState(st state.State) error { return state.Save(b.stateDir, st) }

func (b backend) SaveLog(l *stage.Log) error { return stage.SaveLog(b.stateDir, l) }

func (b backend) Refresh(ctx context.Context, l *stage.Log, s *store.Store) (sync.Result, error) {
	return sync.Refresh(ctx, b.client, l, s, b.cacheDir)
}
