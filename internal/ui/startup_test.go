package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

func stateFor(planID, accountID string) state.State {
	return state.State{PlanID: planID, AccountID: accountID}
}

func TestStartup(t *testing.T) {
	two := []Plan{{ID: "plan-1", Name: "Home"}, {ID: "plan-2", Name: "Work"}}
	tests := []struct {
		name      string
		opts      Options
		backend   fakeBackend
		keys      []string
		wantPhase phase
		wantCalls []string
		wantSaved []state.State
		wantView  []string // substrings of the view
		golden    string
	}{
		{
			name:      "no config",
			opts:      Options{Err: errors.New("config file not found: /x/init.json")},
			wantPhase: phaseError,
			wantView:  []string{"could not start", "config file not found: /x/init.json", "Press Q to quit."},
			golden:    "no_config",
		},
		{
			name:      "cached start pulls in the background",
			opts:      Options{State: stateFor("plan-1", "chk")},
			backend:   fakeBackend{cacheDir: "testdata"},
			wantPhase: phaseReady,
			wantCalls: []string{"LoadCache plan-1", "Pull plan-1"},
			wantView:  []string{"Checking", "3 transactions", "synced 12:44", "API 2/200"},
		},
		{
			name:      "no cache does a full load",
			opts:      Options{State: stateFor("plan-1", "")},
			backend:   fakeBackend{cacheDir: t.TempDir(), full: "plan-1"},
			wantPhase: phaseReady,
			wantCalls: []string{"LoadCache plan-1", "FullLoad plan-1"},
			wantView:  []string{"All accounts", "6 transactions", "synced 12:44"},
		},
		{
			name:      "pull error shows in status bar",
			opts:      Options{State: stateFor("plan-1", "chk")},
			backend:   fakeBackend{cacheDir: "testdata", pullErr: errors.New("pull plan: ynab: HTTP 500")},
			wantPhase: phaseReady,
			wantCalls: []string{"LoadCache plan-1", "Pull plan-1"},
			wantView:  []string{"pull plan: ynab: HTTP 500", "3 transactions"},
			golden:    "pull_error",
		},
		{
			name:      "full load error",
			opts:      Options{State: stateFor("plan-1", "")},
			backend:   fakeBackend{cacheDir: t.TempDir(), fullErr: errors.New("ynab: HTTP 401")},
			wantPhase: phaseError,
			wantCalls: []string{"LoadCache plan-1", "FullLoad plan-1"},
			wantView:  []string{"Load plan: ynab: HTTP 401"},
		},
		{
			name:      "config plan wins over state",
			opts:      Options{Plan: "plan-1", State: stateFor("plan-9", "x")},
			backend:   fakeBackend{cacheDir: "testdata"},
			wantPhase: phaseReady,
			wantCalls: []string{"LoadCache plan-1", "Pull plan-1"},
		},
		{
			name:      "one plan is used",
			backend:   fakeBackend{cacheDir: "testdata", plans: two[:1]},
			wantPhase: phaseReady,
			wantCalls: []string{"Plans", "SaveState", "LoadCache plan-1", "Pull plan-1"},
			wantSaved: []state.State{{PlanID: "plan-1"}},
		},
		{
			name:      "several plans show a picker",
			opts:      Options{Plan: "last-used"},
			backend:   fakeBackend{cacheDir: "testdata", plans: two},
			keys:      []string{"j"},
			wantPhase: phasePickPlan,
			wantCalls: []string{"Plans"},
			golden:    "plan_picker",
		},
		{
			name:      "picking a plan loads it",
			backend:   fakeBackend{cacheDir: t.TempDir(), full: "plan-1", plans: two},
			keys:      []string{"j", "k", "enter"},
			wantPhase: phaseReady,
			wantCalls: []string{"Plans", "SaveState", "LoadCache plan-1", "FullLoad plan-1"},
			wantSaved: []state.State{{PlanID: "plan-1"}},
		},
		{
			name:      "list plans error",
			backend:   fakeBackend{plansErr: errors.New("ynab: HTTP 401 unauthorized")},
			wantPhase: phaseError,
			wantCalls: []string{"Plans"},
			wantView:  []string{"List plans: ynab: HTTP 401 unauthorized"},
		},
		{
			name:      "config warnings show in status bar",
			opts:      Options{Warnings: []string{"chmod 600 init.json"}, State: stateFor("plan-1", "")},
			backend:   fakeBackend{cacheDir: "testdata"},
			wantPhase: phaseReady,
			wantCalls: []string{"LoadCache plan-1", "Pull plan-1"},
			wantView:  []string{"chmod 600 init.json"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.backend
			tt.opts.Backend = &b
			d := start(tt.opts).keys(tt.keys...)

			assert.Equal(t, tt.wantPhase, d.m.phase)
			assert.Equal(t, tt.wantCalls, b.calls)
			assert.Equal(t, tt.wantSaved, b.saved)
			view := d.view()
			for _, s := range tt.wantView {
				assert.Contains(t, view, s)
			}
			if tt.golden != "" {
				golden.Assert(t, tt.golden, view)
			}
		})
	}
}

func TestStartupQuitOnErrorScreen(t *testing.T) {
	d := start(Options{Err: errors.New("bad config")}).keys("2", "?", "Q")
	assert.Equal(t, phaseError, d.m.phase)
	assert.False(t, d.m.showHelp)
	assert.True(t, d.quit)
}

func TestPullReplacesStore(t *testing.T) {
	d := cachedStart(nil)
	require.Equal(t, phaseReady, d.m.phase)
	assert.Equal(t, int64(101), d.m.store.ServerKnowledge, "the pulled clone replaces the cached store")
}
