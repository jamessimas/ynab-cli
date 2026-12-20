package ui

import (
	"context"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
)

// Plan is one of the user's plans, for the plan picker.
type Plan struct {
	ID, Name string
}

// Backend does the UI's I/O. Its methods may block; the UI calls them only
// inside tea.Cmds.
type Backend interface {
	// Plans lists the user's plans.
	Plans(ctx context.Context) ([]Plan, error)
	// LoadCache reads the plan's cache file; store.ErrNoCache when there
	// is none.
	LoadCache(planID string) (*store.Store, error)
	// FullLoad fetches the whole plan and saves it to the cache.
	FullLoad(ctx context.Context, planID string) (*store.Store, error)
	// Pull merges changes since the store's server knowledge into s and
	// saves it to the cache.
	Pull(ctx context.Context, s *store.Store) error
	// RateLimit returns the last rate-limit usage seen; zero if none.
	RateLimit() (used, limit int)
	// SaveState writes the app state file.
	SaveState(st state.State) error
}

// Startup messages, each the result of one Backend call.
type (
	plansMsg struct {
		plans []Plan
		err   error
	}
	cacheMsg struct {
		store *store.Store
		err   error
	}
	loadedMsg struct {
		store       *store.Store
		err         error
		used, limit int
	}
	pulledMsg loadedMsg
	savedMsg  struct{ err error }
)

func (m Model) listPlans() tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		plans, err := b.Plans(context.Background())
		return plansMsg{plans, err}
	}
}

func (m Model) loadCache(planID string) tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		s, err := b.LoadCache(planID)
		return cacheMsg{s, err}
	}
}

func (m Model) fullLoad(planID string) tea.Cmd {
	b := m.backend
	return func() tea.Msg {
		s, err := b.FullLoad(context.Background(), planID)
		used, limit := b.RateLimit()
		return loadedMsg{s, err, used, limit}
	}
}

// pull merges deltas into a clone of the store, so the store on screen is
// never written by another goroutine; the clone replaces it on success.
func (m Model) pull() tea.Cmd {
	b, s := m.backend, m.store.Clone()
	return func() tea.Msg {
		err := b.Pull(context.Background(), s)
		used, limit := b.RateLimit()
		return pulledMsg{s, err, used, limit}
	}
}

func (m Model) saveState() tea.Cmd {
	b, st := m.backend, m.st
	return func() tea.Msg { return savedMsg{b.SaveState(st)} }
}

// handleStartup handles the results of startup and sync commands. It
// reports false for any other message.
func (m Model) handleStartup(msg tea.Msg) (Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case plansMsg:
		switch {
		case msg.err != nil:
			m.phase, m.fatal = phaseError, "List plans: "+msg.err.Error()
		case len(msg.plans) == 0:
			m.phase, m.fatal = phaseError, "This YNAB account has no plans."
		case len(msg.plans) == 1:
			return m, m.choosePlan(msg.plans[0].ID), true
		default:
			m.phase, m.plans, m.planCursor = phasePickPlan, msg.plans, 0
		}
		return m, nil, true
	case cacheMsg:
		if msg.err != nil {
			// No usable cache: one full load. Unreadable caches go the same
			// way; the full load rewrites them.
			m.phase = phaseLoading
			return m, m.fullLoad(m.st.PlanID), true
		}
		m = m.ready(msg.store)
		return m, m.pull(), true
	case loadedMsg:
		m.setRate(msg.used, msg.limit)
		if msg.err != nil {
			m.phase, m.fatal = phaseError, "Load plan: "+msg.err.Error()
			return m, nil, true
		}
		m = m.ready(msg.store)
		m.status.LastSync = m.now()
		return m, nil, true
	case pulledMsg:
		m.setRate(msg.used, msg.limit)
		if msg.err != nil {
			m.status.Err = msg.err.Error()
			return m, nil, true
		}
		m = m.ready(msg.store)
		m.status.LastSync, m.status.Err = m.now(), ""
		return m, nil, true
	case savedMsg:
		if msg.err != nil {
			m.status.Err = msg.err.Error()
		}
		return m, nil, true
	}
	return m, nil, false
}

// choosePlan remembers planID in state and loads it.
func (m *Model) choosePlan(planID string) tea.Cmd {
	m.phase = phaseLoading
	m.st = state.State{PlanID: planID}
	return tea.Batch(m.saveState(), m.loadCache(planID))
}

// ready shows the plan in s.
func (m Model) ready(s *store.Store) Model {
	m.phase, m.store = phaseReady, s
	m.tx = m.tx.setData(s, m.log, m.st.AccountID)
	return m
}

func (m *Model) setRate(used, limit int) {
	if limit > 0 {
		m.status.RateUsed, m.status.RateLimit = used, limit
	}
}

func (m Model) pickPlanKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(k, m.keys.Down):
		m.planCursor = min(m.planCursor+1, len(m.plans)-1)
	case key.Matches(k, m.keys.Up):
		m.planCursor = max(m.planCursor-1, 0)
	case key.Matches(k, m.keys.EditSave):
		cmd := m.choosePlan(m.plans[m.planCursor].ID)
		return m, cmd
	}
	return m, nil
}

// planPicker renders the list of plans with the cursor.
func (m Model) planPicker(width, height int) string {
	var b strings.Builder
	b.WriteString(dialogTitleStyle.Render("Choose a plan") + "\n\n")
	for i, p := range m.plans {
		if i == m.planCursor {
			b.WriteString(tabActiveStyle.Render("> "+p.Name) + "\n")
		} else {
			b.WriteString("  " + p.Name + "\n")
		}
	}
	b.WriteString("\n" + tabStyle.Render("j/k move · enter choose · Q quit"))
	return center(b.String(), width, height)
}
