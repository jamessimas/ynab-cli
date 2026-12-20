package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/store"
)

const testWidth, testHeight = 100, 30

// testNow is the fixed clock of every test model.
var testNow = time.Date(2026, 12, 20, 12, 44, 0, 0, time.UTC)

// fakeBackend serves plans and the testdata cache, and records calls.
type fakeBackend struct {
	plans    []Plan
	plansErr error
	cacheDir string // LoadCache reads <cacheDir>/<plan>.json
	full     string // FullLoad reads this plan's testdata cache
	fullErr  error
	pullErr  error
	saveErr  error

	calls []string
	saved []state.State
}

func (f *fakeBackend) Plans(context.Context) ([]Plan, error) {
	f.calls = append(f.calls, "Plans")
	return f.plans, f.plansErr
}

func (f *fakeBackend) LoadCache(planID string) (*store.Store, error) {
	f.calls = append(f.calls, "LoadCache "+planID)
	return store.Load(f.cacheDir, planID)
}

func (f *fakeBackend) FullLoad(_ context.Context, planID string) (*store.Store, error) {
	f.calls = append(f.calls, "FullLoad "+planID)
	if f.fullErr != nil {
		return nil, f.fullErr
	}
	return store.Load("testdata", f.full)
}

func (f *fakeBackend) Pull(_ context.Context, s *store.Store) error {
	f.calls = append(f.calls, "Pull "+s.PlanID)
	if f.pullErr != nil {
		return f.pullErr
	}
	s.ServerKnowledge++
	return nil
}

func (f *fakeBackend) RateLimit() (int, int) { return len(f.calls), 200 }

func (f *fakeBackend) SaveState(st state.State) error {
	f.calls = append(f.calls, "SaveState")
	f.saved = append(f.saved, st)
	return f.saveErr
}

// press returns the key message for a key name such as "j", "tab" or "esc".
func press(name string) tea.KeyPressMsg {
	switch name {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

// driver runs a model the way the Bubble Tea runtime would, but
// synchronously: every command is run and its message fed back in.
type driver struct {
	m    Model
	quit bool
}

// start builds a model at the test size and runs Init to completion.
func start(opts Options) *driver {
	if opts.Now == nil {
		opts.Now = func() time.Time { return testNow }
	}
	d := &driver{m: New(opts)}
	d.send(tea.WindowSizeMsg{Width: testWidth, Height: testHeight})
	d.run(d.m.Init())
	return d
}

// send delivers msgs in order, running the commands each one returns.
func (d *driver) send(msgs ...tea.Msg) *driver {
	for _, msg := range msgs {
		m, cmd := d.m.Update(msg)
		d.m = m.(Model)
		d.run(cmd)
	}
	return d
}

// keys presses each named key in order.
func (d *driver) keys(names ...string) *driver {
	for _, n := range names {
		d.send(press(n))
	}
	return d
}

func (d *driver) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil:
	case tea.QuitMsg:
		d.quit = true
	case tea.BatchMsg:
		for _, c := range msg {
			d.run(c)
		}
	default:
		d.send(msg)
	}
}

func (d *driver) view() string { return d.m.View().Content }
