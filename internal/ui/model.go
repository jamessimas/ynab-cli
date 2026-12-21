// Package ui is the terminal UI: the root model, its screens, the keymap and
// the status bar. It never talks HTTP; all I/O goes through a Backend inside
// tea.Cmds.
package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui/accounts"
	"github.com/jamessimas/ynab-cli/internal/ui/register"
)

// screenID names a top-level screen; its index matches screenNames.
type screenID int

const (
	screenTransactions screenID = iota
	screenPlan
)

var screenNames = []string{"Transactions", "Plan"}

// phase is where startup is.
type phase int

const (
	phaseLoading  phase = iota // waiting for plans, the cache or a full load
	phasePickPlan              // several plans and none chosen yet, or P
	phaseError                 // startup failed; only quitting is possible
	phaseReady                 // plan data is shown
)

// Options configure a new Model. main fills them in from the config, state
// and staged log files.
type Options struct {
	Backend Backend
	// Plan is the config's plan: a plan id, or "last-used" (or "") to use
	// the plan in State.
	Plan     string
	State    state.State
	Log      *stage.Log
	Warnings []string
	// Err is a startup error, such as a bad config file. The UI then shows
	// only an error screen.
	Err error
	// Now returns the current time; it defaults to time.Now.
	Now func() time.Time
	// DateFormat is the Go layout for showing and typing dates; it
	// defaults to 2006-01-02.
	DateFormat string
}

// Model is the root Bubble Tea model.
type Model struct {
	keys       KeyMap
	help       help.Model
	backend    Backend
	now        func() time.Time
	dateFormat string

	width, height int
	phase         phase
	fatal         string // error screen text
	plans         []Plan
	planCursor    int

	st    state.State
	store *store.Store
	log   *stage.Log

	active         screenID
	tx             transactions
	plan           planScreen
	showHelp       bool
	confirmQuit    bool
	confirmUndoAll bool
	confirmSwitch  bool
	switching      bool // P is listing plans or showing the picker
	pulling        bool // a background pull is running
	pushing        bool // r is pushing and pulling; edits wait
	status         Status
}

// New returns the root model. Call Init to start loading.
func New(opts Options) Model {
	keys := DefaultKeyMap()
	m := Model{
		keys:       keys,
		help:       help.New(),
		backend:    opts.Backend,
		now:        opts.Now,
		dateFormat: opts.DateFormat,
		st:         opts.State,
		log:        opts.Log,
	}
	if m.now == nil {
		m.now = time.Now
	}
	m.tx = newTransactions(keys, m.dateFormat, m.now)
	m.plan = newPlanScreen(keys, m.now)
	if m.log == nil {
		m.log = &stage.Log{}
	}
	m.status.Warn = strings.Join(opts.Warnings, "; ")
	if opts.Err != nil {
		m.phase, m.fatal = phaseError, opts.Err.Error()
		return m
	}
	if opts.Plan != "" && opts.Plan != "last-used" && opts.Plan != m.st.PlanID {
		m.st = state.State{PlanID: opts.Plan}
	}
	return m
}

// Init starts loading the plan, or listing plans when none is known.
func (m Model) Init() tea.Cmd {
	switch {
	case m.phase == phaseError:
		return nil
	case m.st.PlanID != "":
		return m.loadCache(m.st.PlanID)
	default:
		return m.listPlans()
	}
}

// Update handles a message.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.tx = m.tx.setSize(msg.Width, msg.Height-1)
		m.plan.m = m.plan.m.SetSize(msg.Width, msg.Height-1)
		return m, nil
	case tea.KeyPressMsg:
		m.status.Info = ""
		m.tx.reg = m.tx.reg.ClearMessage()
		return m.handleKey(msg)
	case accounts.SelectedMsg:
		m.tx = m.tx.selected()
		m.st.AccountID = msg.ID
		return m, m.saveState()
	case register.ChangedMsg:
		m.tx = m.tx.balancesChanged()
		return m, m.saveLog()
	}
	if m, cmd, ok := m.handleStartup(msg); ok {
		return m, cmd
	}
	return m.forward(msg)
}

func (m Model) handleKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case m.confirmQuit:
		if key.Matches(k, m.keys.Yes) {
			return m, tea.Quit
		}
		if key.Matches(k, m.keys.No) {
			m.confirmQuit = false
		}
		return m, nil
	case m.confirmUndoAll:
		m.confirmUndoAll = false
		if key.Matches(k, m.keys.Yes) {
			m.log.Clear()
			return m.logChanged()
		}
		return m, nil
	case m.confirmSwitch:
		m.confirmSwitch = false
		if key.Matches(k, m.keys.Yes) {
			return m.listPlansForSwitch()
		}
		return m, nil
	case m.showHelp:
		if key.Matches(k, m.keys.Help, m.keys.EditDiscard) {
			m.showHelp = false
		}
		return m, nil
	case m.phase == phaseReady && m.activeScreen().CapturesInput():
		return m.forward(k)
	case key.Matches(k, m.keys.Quit):
		if n := m.log.Len(); n > 0 {
			m.confirmQuit = true
			return m, nil
		}
		return m, tea.Quit
	case m.phase == phaseError, m.switching && m.phase == phaseReady:
		return m, nil
	case key.Matches(k, m.keys.Help):
		m.showHelp = true
		return m, nil
	case m.phase == phasePickPlan:
		return m.pickPlanKey(k)
	case m.phase != phaseReady:
		return m, nil
	case key.Matches(k, m.keys.Transactions):
		m.active = screenTransactions
		return m, nil
	case key.Matches(k, m.keys.Plan):
		m.active = screenPlan
		return m, nil
	case key.Matches(k, m.keys.SwitchPlan):
		return m.switchPlanKey()
	case key.Matches(k, m.keys.Undo, m.keys.UndoAll, m.keys.Refresh):
		return m.syncKey(k)
	}
	return m.forward(k)
}

// syncKey handles u, U and r. None of them run while a push is changing
// the log.
func (m Model) syncKey(k tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case m.pushing || (m.pulling && key.Matches(k, m.keys.Refresh)):
		m.status.Info = "sync in progress"
	case m.log.Len() == 0 && !key.Matches(k, m.keys.Refresh):
		m.status.Info = "nothing to undo"
	case key.Matches(k, m.keys.Undo):
		m.log.Undo()
		return m.logChanged()
	case key.Matches(k, m.keys.UndoAll):
		m.confirmUndoAll = true
	default:
		reg, ok := m.tx.reg.CheckPush()
		m.tx.reg = reg
		if !ok {
			return m, nil
		}
		m.pushing, m.status.Err = true, ""
		m.tx.reg = m.tx.reg.SetBusy(true)
		return m, m.refresh()
	}
	return m, nil
}

// logChanged shows and saves the log after an undo.
func (m Model) logChanged() (tea.Model, tea.Cmd) {
	m.tx = m.tx.setData(m.store, m.log, "")
	return m, m.saveLog()
}

// forward passes msg to the active screen once plan data is shown.
func (m Model) forward(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.phase != phaseReady {
		return m, nil
	}
	s, cmd := m.activeScreen().Update(msg)
	if m.active == screenTransactions {
		m.tx = s.(transactions)
	} else {
		m.plan = s.(planScreen)
	}
	return m, cmd
}

func (m Model) activeScreen() Screen {
	if m.active == screenTransactions {
		return m.tx
	}
	return m.plan
}

// View renders the whole frame: the screen, the status bar and any dialog.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m Model) render() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	h := m.height - 1
	var body string
	switch m.phase {
	case phaseLoading:
		body = center("Loading plan…", m.width, h)
	case phasePickPlan:
		body = m.planPicker(m.width, h)
	case phaseError:
		body = center(errorStyle.Render("ynab-cli could not start")+"\n\n"+
			lipgloss.NewStyle().Width(min(80, m.width-4)).Render(m.fatal)+
			"\n\n"+tabStyle.Render("Press Q to quit."), m.width, h)
	default:
		body = m.activeScreen().View(m.width, h)
	}

	st := m.status
	st.Staged = m.log.Len()
	if (m.pulling || m.pushing) && st.Info == "" {
		st.Info = "syncing…"
	}
	if m.phase == phaseReady && m.active == screenTransactions {
		c, u := m.tx.reg.Balances()
		st.Balances = &Balances{Cleared: c, Uncleared: u}
		st.Filters = m.tx.reg.Filters()
		if msg, isErr := m.tx.reg.Message(); isErr {
			st.Err = joinNonEmpty(msg, st.Err)
		} else if msg != "" {
			st.Info = msg
		}
	}
	out := body + "\n" + statusBar(st, m.active, m.width)

	switch {
	case m.confirmQuit:
		out = overlay(out, dialog("Quit", fmt.Sprintf("%d changes not pushed. Quit? y/n", m.log.Len())), m.width, m.height)
	case m.confirmUndoAll:
		out = overlay(out, dialog("Undo all", fmt.Sprintf("Undo all %d staged changes? y/n", m.log.Len())), m.width, m.height)
	case m.confirmSwitch:
		out = overlay(out, dialog("Switch plan", fmt.Sprintf("Switching plans discards %d staged changes. Continue? y/n", m.log.Len())), m.width, m.height)
	case m.showHelp:
		out = overlay(out, dialog("Keys", m.helpView()), m.width, m.height)
	}
	return out
}

func joinNonEmpty(a, b string) string {
	if a == "" || b == "" {
		return a + b
	}
	return a + "; " + b
}

// helpView lays the keymap's groups out two columns wide, so the help box
// fits an 80-column terminal.
func (m Model) helpView() string {
	g := m.keys.FullHelp()
	var rows []string
	for i := 0; i < len(g); i += 2 {
		rows = append(rows, m.help.FullHelpView(g[i:min(i+2, len(g))]))
	}
	return strings.Join(rows, "\n\n")
}

// dialog draws a titled, bordered box.
func dialog(title, body string) string {
	return dialogStyle.Render(dialogTitleStyle.Render(title) + "\n\n" + body)
}

// center places the block s, its lines left-aligned, in the middle of a
// width x height area.
func center(s string, width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
		lipgloss.NewStyle().Width(lipgloss.Width(s)).Render(s))
}
