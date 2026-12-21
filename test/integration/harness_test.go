//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/sync"
	"github.com/jamessimas/ynab-cli/internal/ui"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// backend wires the UI to a YNAB client, a cache dir and a state dir, as
// cmd/ynab-cli does. That one lives in package main, which tests can't
// import, so this is a copy; keep the two in step.
type backend struct {
	client             *ynab.Client
	cacheDir, stateDir string
}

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

func (b backend) RateLimit() (used, limit int)   { return b.client.RateLimit() }
func (b backend) SaveState(st state.State) error { return state.Save(b.stateDir, st) }
func (b backend) SaveLog(l *stage.Log) error     { return stage.SaveLog(b.stateDir, l) }

func (b backend) Refresh(ctx context.Context, l *stage.Log, s *store.Store) (sync.Result, error) {
	return sync.Refresh(ctx, b.client, l, s, b.cacheDir)
}

// now is the fixed clock of the UI under test.
var now = time.Date(2026, 12, 20, 12, 44, 0, 0, time.UTC)

const planID = "plan-1"

// seedPlan is the plan the fake server starts with: Checking with five
// transactions, three of them uncleared.
func seedPlan() ynab.PlanDetail {
	return ynab.PlanDetail{
		ID: planID, Name: "Test plan",
		Accounts: []ynab.Account{
			{ID: "chk", Name: "Checking", Type: "checking", OnBudget: true, TransferPayeeID: "tchk"},
			{ID: "sav", Name: "Savings", Type: "savings", OnBudget: true, TransferPayeeID: "tsav"},
		},
		Payees: []ynab.Payee{
			{ID: "grocer", Name: "Grocer"}, {ID: "employer", Name: "Employer"}, {ID: "costco", Name: "Costco"},
			{ID: "tchk", Name: "Transfer : Checking", TransferAccountID: "chk"},
			{ID: "tsav", Name: "Transfer : Savings", TransferAccountID: "sav"},
		},
		CategoryGroups: []ynab.CategoryGroup{
			{ID: "everyday", Name: "Everyday", Internal: true}, // the API marks every group internal
			{ID: "internal", Name: "Internal Master Category", Internal: true},
		},
		Categories: []ynab.Category{
			{ID: "groceries", CategoryGroupID: "everyday", Name: "Groceries"},
			{ID: "household", CategoryGroupID: "everyday", Name: "Household"},
			{ID: "rta", CategoryGroupID: "internal", Name: "Inflow: Ready to Assign", Internal: true},
		},
		Months: []ynab.Month{},
		Transactions: []ynab.Transaction{
			{ID: "t1", Date: "2026-12-15", Amount: -54_200, Cleared: "uncleared", Approved: true, AccountID: "chk", PayeeID: "grocer", CategoryID: "groceries"},
			{ID: "t2", Date: "2026-12-14", Amount: 2_500_000, Cleared: "uncleared", Approved: true, AccountID: "chk", PayeeID: "employer", CategoryID: "rta"},
			{ID: "t3", Date: "2026-12-12", Amount: -12_340, Cleared: "uncleared", Approved: true, AccountID: "chk", PayeeID: "grocer", CategoryID: "groceries"},
			{ID: "t4", Date: "2026-12-10", Amount: -80_000, Cleared: "cleared", Approved: true, AccountID: "chk", PayeeID: "costco", CategoryID: "household"},
			{ID: "t5", Date: "2026-12-01", Amount: 1_000_000, Cleared: "reconciled", Approved: true, AccountID: "chk", PayeeID: "employer", CategoryID: "rta"},
		},
		SubTransactions: []ynab.SubTransaction{},
	}
}

// env is a fake server, the app's directories with a cache of the plan at
// server knowledge 10, and the UI under test once started.
type env struct {
	t        *testing.T
	srv      *fakeServer
	be       backend
	m        ui.Model
	startReq int // requests the server had when the UI started
}

func newEnv(t *testing.T) *env {
	t.Helper()
	srv := newFakeServer(t, seedPlan(), 10)
	be := backend{
		client:   ynab.New(fakeToken, ynab.WithBaseURL(srv.URL)),
		cacheDir: t.TempDir(), stateDir: t.TempDir(),
	}
	require.NoError(t, store.FromPlan(seedPlan(), 10).Save(be.cacheDir))
	return &env{t: t, srv: srv, be: be}
}

// start runs the UI from the cache through its startup pull, in a
// 120x30 terminal, on Checking.
func (e *env) start() *env {
	e.startReq = len(e.srv.Requests())
	e.m = ui.New(ui.Options{
		Backend: e.be, State: state.State{PlanID: planID, AccountID: "chk"},
		Log: &stage.Log{}, Now: func() time.Time { return now },
	})
	e.send(tea.WindowSizeMsg{Width: 120, Height: 30})
	e.run(e.m.Init())
	return e
}

// send delivers msg and runs the commands it returns, synchronously, as the
// Bubble Tea runtime would in the background.
func (e *env) send(msg tea.Msg) {
	m, cmd := e.m.Update(msg)
	e.m = m.(ui.Model)
	e.run(cmd)
}

func (e *env) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil, tea.QuitMsg:
	case tea.BatchMsg:
		for _, c := range msg {
			e.run(c)
		}
	default:
		e.send(msg)
	}
}

// keys presses each named key; names longer than one rune that are not
// special keys are typed rune by rune.
func (e *env) keys(names ...string) *env {
	special := map[string]tea.KeyPressMsg{
		"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape},
		"tab": {Code: tea.KeyTab}, "backspace": {Code: tea.KeyBackspace},
	}
	for _, n := range names {
		if k, ok := special[n]; ok {
			e.send(k)
			continue
		}
		for _, r := range n {
			e.send(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}
	return e
}

func (e *env) view() string { return e.m.View().Content }

// since returns the requests made after the first n.
func (e *env) since(n int) []request { return e.srv.Requests()[n:] }
