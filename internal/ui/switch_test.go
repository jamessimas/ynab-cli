package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

// twoPlanCache is a cache dir holding plan-1 and a copy of it as plan-2.
func twoPlanCache(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "plan-1.json"))
	require.NoError(t, err)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "plan-1.json"), data, 0o600))
	plan2 := strings.Replace(string(data), `"plan_id": "plan-1"`, `"plan_id": "plan-2"`, 1)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "plan-2.json"), []byte(plan2), 0o600))
	return dir
}

func TestSwitchPlan(t *testing.T) {
	two := []Plan{{ID: "plan-1", Name: "Home"}, {ID: "plan-2", Name: "Work"}}
	tests := []struct {
		name        string
		backend     fakeBackend
		staged      int
		keys        []string
		wantPhase   phase
		wantPlan    string
		wantStaged  int
		wantConfirm bool
		wantCalls   []string // calls after startup
		wantSaved   []state.State
		wantView    []string
		golden      string
	}{
		{
			name:      "P opens the picker on the current plan",
			backend:   fakeBackend{plans: two},
			keys:      []string{"P"},
			wantPhase: phasePickPlan,
			wantPlan:  "plan-1",
			wantCalls: []string{"Plans"},
			wantView:  []string{"> Home", "esc cancel"},
			golden:    "switch_plan_picker",
		},
		{
			name:       "esc keeps the current plan",
			backend:    fakeBackend{plans: two},
			staged:     2,
			keys:       []string{"P", "y", "j", "esc"},
			wantPhase:  phaseReady,
			wantPlan:   "plan-1",
			wantCalls:  []string{"Plans"},
			wantStaged: 2,
		},
		{
			name:        "P asks first when changes are staged",
			backend:     fakeBackend{plans: two},
			staged:      3,
			keys:        []string{"P"},
			wantPhase:   phaseReady,
			wantPlan:    "plan-1",
			wantStaged:  3,
			wantConfirm: true,
			wantView:    []string{"Switching plans discards 3 staged changes. Continue? y/n"},
			golden:      "switch_plan_confirm",
		},
		{
			name:       "n keeps staged changes",
			backend:    fakeBackend{plans: two},
			staged:     3,
			keys:       []string{"P", "n"},
			wantPhase:  phaseReady,
			wantPlan:   "plan-1",
			wantStaged: 3,
		},
		{
			name:      "choosing a plan clears all state",
			backend:   fakeBackend{plans: two},
			staged:    3,
			keys:      []string{"2", "P", "y", "j", "enter"},
			wantPhase: phaseReady,
			wantPlan:  "plan-2",
			wantCalls: []string{"Plans", "SaveLog", "SaveState", "LoadCache plan-2", "Pull plan-2"},
			wantSaved: []state.State{{PlanID: "plan-2"}},
			wantView:  []string{"All accounts"},
		},
		{
			name:      "list plans error stays on the plan",
			backend:   fakeBackend{plansErr: errors.New("ynab: HTTP 500")},
			keys:      []string{"P"},
			wantPhase: phaseReady,
			wantPlan:  "plan-1",
			wantCalls: []string{"Plans"},
			wantView:  []string{"List plans: ynab: HTTP 500"},
		},
		{
			name:      "one plan has nothing to switch to",
			backend:   fakeBackend{plans: two[:1]},
			keys:      []string{"P"},
			wantPhase: phaseReady,
			wantPlan:  "plan-1",
			wantCalls: []string{"Plans"},
			wantView:  []string{"no other plans"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := tt.backend
			b.cacheDir = twoPlanCache(t)
			d := start(Options{Backend: &b, State: stateFor("plan-1", "chk"), Log: stagedLog(tt.staged)})
			b.calls = nil
			d.keys(tt.keys...)

			assert.Equal(t, tt.wantPhase, d.m.phase)
			assert.Equal(t, tt.wantPlan, d.m.store.PlanID)
			assert.Equal(t, tt.wantStaged, d.m.log.Len())
			assert.Equal(t, tt.wantConfirm, d.m.confirmSwitch)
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

func TestSwitchPlanResetsScreens(t *testing.T) {
	b := fakeBackend{plans: []Plan{{ID: "plan-1", Name: "Home"}, {ID: "plan-2", Name: "Work"}}, cacheDir: twoPlanCache(t)}
	d := start(Options{Backend: &b, State: stateFor("plan-1", "chk"), Log: stagedLog(2)})
	d.keys("2", "P", "y", "j", "enter")

	assert.Equal(t, screenTransactions, d.m.active)
	assert.Equal(t, state.State{PlanID: "plan-2"}, d.m.st)
	assert.False(t, d.m.switching)
	require.NotEmpty(t, b.savedLogs)
	assert.Empty(t, b.savedLogs[len(b.savedLogs)-1], "the empty log is saved")
}

func TestSwitchPlanWaitsForSync(t *testing.T) {
	d := cachedStart(nil)
	d.m.pulling = true
	d.keys("P")
	assert.Equal(t, phaseReady, d.m.phase)
	assert.False(t, d.m.switching)
	assert.Contains(t, d.view(), "sync in progress")
}
