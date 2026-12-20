package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

func TestAccountsPane(t *testing.T) {
	b := &fakeBackend{cacheDir: "testdata"}
	d := start(Options{Backend: b, State: stateFor("plan-1", "chk")})
	assert.Contains(t, d.view(), "3 transactions", "opens on the last opened account")

	d.keys("tab")
	golden.Assert(t, "accounts_focused", d.view())

	d.keys("j")
	assert.Equal(t, "sav", d.m.tx.accts.Selected())
	assert.Equal(t, []state.State{{PlanID: "plan-1", AccountID: "sav"}}, b.saved, "changing selection saves state")
	assert.Contains(t, d.view(), "1 transactions")
	assert.Contains(t, d.view(), "Cleared 10,000.00")

	d.keys("g")
	assert.Equal(t, state.State{PlanID: "plan-1"}, b.saved[len(b.saved)-1])
	assert.Contains(t, d.view(), "6 transactions")

	d.keys("tab", "j")
	assert.Equal(t, "", d.m.tx.accts.Selected(), "j does not move the pane when the register has focus")
}

func TestAccountsPaneUnknownAccount(t *testing.T) {
	d := start(Options{Backend: &fakeBackend{cacheDir: "testdata"}, State: stateFor("plan-1", "gone")})
	assert.Equal(t, "", d.m.tx.accts.Selected())
	assert.Contains(t, d.view(), "All accounts")
}

func TestSaveStateError(t *testing.T) {
	b := &fakeBackend{cacheDir: "testdata", saveErr: errors.New("save state: disk full")}
	d := start(Options{Backend: b, State: stateFor("plan-1", "")}).keys("tab", "j")
	assert.Contains(t, d.view(), "save state: disk full")
}
