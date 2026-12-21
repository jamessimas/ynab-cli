package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/sync"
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
	// SaveLog writes the staged log to the state directory.
	SaveLog(l *stage.Log) error
	// Refresh pushes the staged log, then pulls deltas into s and saves the
	// cache. Ops that were sent leave l; failed ones stay with Err set.
	Refresh(ctx context.Context, l *stage.Log, s *store.Store) (sync.Result, error)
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
	pulledMsg    loadedMsg
	savedMsg     struct{ err error }
	refreshedMsg struct {
		log   *stage.Log
		store *store.Store
		res   sync.Result
		err   error
	}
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

// refresh pushes and pulls on clones of the log and store, which replace
// the originals when it is done. Edits wait meanwhile (see pushing).
func (m Model) refresh() tea.Cmd {
	b, l, s := m.backend, m.log.Clone(), m.store.Clone()
	return func() tea.Msg {
		res, err := b.Refresh(context.Background(), l, s)
		return refreshedMsg{l, s, res, err}
	}
}

// saveLog writes a copy of the log, so the command never reads the log
// while Update changes it.
func (m Model) saveLog() tea.Cmd {
	b, l := m.backend, m.log.Clone()
	return func() tea.Msg { return savedMsg{b.SaveLog(l)} }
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
		if m.switching {
			return m.plansForSwitch(msg), nil, true
		}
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
		m.pulling = true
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
		m.pulling = false
		m.setRate(msg.used, msg.limit)
		if msg.err != nil {
			m.status.Err = msg.err.Error()
			return m, nil, true
		}
		m = m.ready(msg.store)
		m.status.LastSync, m.status.Err = m.now(), ""
		return m, nil, true
	case refreshedMsg:
		m.pushing = false
		m.tx.reg = m.tx.reg.SetBusy(false)
		m.setRate(msg.res.RateUsed, msg.res.RateLimit)
		m.log = msg.log
		m = m.ready(msg.store)
		m.status.Err, m.status.Info = "", pushSummary(msg.res)
		if msg.err != nil {
			m.status.Err = msg.err.Error()
		} else {
			m.status.LastSync = m.now()
		}
		return m, m.saveLog(), true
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
	m.plan.m = m.plan.m.SetData(s)
	return m
}

// pushSummary describes what a refresh pushed, or "" when nothing. Failed
// ops show as the error and in the staged count.
func pushSummary(r sync.Result) string {
	if n := r.Created + r.Updated + r.Deleted; n > 0 {
		return fmt.Sprintf("pushed %d", n)
	}
	return ""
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
	case m.switching && key.Matches(k, m.keys.EditDiscard):
		m.phase, m.switching = phaseReady, false
	case key.Matches(k, m.keys.EditSave):
		var saveLog tea.Cmd
		if m.switching {
			m = m.reset()
			saveLog = m.saveLog()
		}
		cmd := m.choosePlan(m.plans[m.planCursor].ID)
		return m, tea.Batch(saveLog, cmd)
	}
	return m, nil
}

// switchPlanKey handles P: it asks first when changes are staged, since
// switching discards them.
func (m Model) switchPlanKey() (Model, tea.Cmd) {
	switch {
	case m.pushing || m.pulling:
		m.status.Info = "sync in progress"
	case m.log.Len() > 0:
		m.confirmSwitch = true
	default:
		return m.listPlansForSwitch()
	}
	return m, nil
}

// listPlansForSwitch fetches the plans for the picker. The current plan
// stays on screen, and keys wait, until they arrive.
func (m Model) listPlansForSwitch() (Model, tea.Cmd) {
	m.switching, m.status.Info = true, "listing plans…"
	return m, m.listPlans()
}

// plansForSwitch opens the picker on the current plan, or reports why it
// cannot.
func (m Model) plansForSwitch(msg plansMsg) Model {
	m.status.Info = ""
	switch {
	case msg.err != nil:
		m.switching, m.status.Err = false, "List plans: "+msg.err.Error()
	case len(msg.plans) < 2:
		m.switching, m.status.Info = false, "no other plans"
	default:
		m.phase, m.plans, m.planCursor = phasePickPlan, msg.plans, 0
		for i, p := range msg.plans {
			if p.ID == m.st.PlanID {
				m.planCursor = i
			}
		}
	}
	return m
}

// reset forgets everything about the current plan: its data, the staged
// log, the selected account and the screens' positions. choosePlan then
// replaces the state. Only the rate-limit count and config warnings stay.
func (m Model) reset() Model {
	m.store, m.log, m.st = nil, &stage.Log{}, state.State{}
	m.tx = newTransactions(m.keys, m.dateFormat, m.now).setSize(m.width, m.height-1)
	m.plan = newPlanScreen(m.keys, m.now)
	m.plan.m = m.plan.m.SetSize(m.width, m.height-1)
	m.active, m.switching = screenTransactions, false
	m.status = Status{Warn: m.status.Warn, RateUsed: m.status.RateUsed, RateLimit: m.status.RateLimit}
	return m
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
	hint := "j/k move · enter choose · Q quit"
	if m.switching {
		hint = "j/k move · enter choose · esc cancel"
	}
	b.WriteString("\n" + tabStyle.Render(hint))
	return center(b.String(), width, height)
}
