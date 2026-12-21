package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

func ptr[T any](v T) *T { return &v }

func upd(id string, p stage.Patch) stage.Op { return stage.Op{Kind: stage.Update, TxID: id, Fields: p} }

// started opens plan-1 on Checking with b.
func started(b *fakeBackend) *driver {
	b.cacheDir = "testdata"
	return start(Options{Backend: b, State: stateFor("plan-1", "chk")})
}

func TestGoldenRegisterSizes(t *testing.T) {
	for _, size := range []struct {
		name string
		w, h int
	}{{"register_120x30", 120, 30}, {"register_80x24", 80, 24}} {
		t.Run(size.name, func(t *testing.T) {
			d := started(&fakeBackend{}).send(tea.WindowSizeMsg{Width: size.w, Height: size.h})
			golden.Assert(t, size.name, d.view())
		})
	}
}

func TestStagedChangeSavesLog(t *testing.T) {
	b := &fakeBackend{}
	d := started(b).keys("c")
	want := []stage.Op{upd("t1", stage.Patch{Cleared: ptr("cleared")})}
	assert.Equal(t, want, d.m.log.Ops())
	require.NotEmpty(t, b.savedLogs)
	assert.Equal(t, want, b.savedLogs[len(b.savedLogs)-1], "each staged change saves the log")
	assert.Contains(t, d.view(), "1 staged")
	assert.Contains(t, d.view(), "Cleared 4,156.13  Uncleared 0.00")
	assert.Contains(t, d.view(), "Checking     4,156.13", "accounts pane includes staged changes")
}

func TestUndo(t *testing.T) {
	b := &fakeBackend{}
	d := started(b)
	before := d.view()
	d.keys("c", "j", "f", "1")
	require.Equal(t, 2, d.m.log.Len())

	d.keys("u")
	assert.Equal(t, []stage.Op{upd("t1", stage.Patch{Cleared: ptr("cleared")})}, d.m.log.Ops())
	assert.Equal(t, d.m.log.Ops(), b.savedLogs[len(b.savedLogs)-1], "undo saves the log")

	d.keys("u")
	assert.Zero(t, d.m.log.Len())
	assert.Empty(t, b.savedLogs[len(b.savedLogs)-1])
	d.keys("k")
	assert.Equal(t, before, d.view(), "undo restores the view")

	d.keys("u")
	assert.Contains(t, d.view(), "nothing to undo")
}

func TestUndoAll(t *testing.T) {
	b := &fakeBackend{}
	d := started(b).keys("c", "j", "f", "1", "U")
	assert.True(t, d.m.confirmUndoAll)
	golden.Assert(t, "undo_all_confirm", d.view())

	d.keys("n")
	assert.Equal(t, 2, d.m.log.Len(), "n keeps the changes")

	d.keys("U", "y")
	assert.Zero(t, d.m.log.Len())
	assert.Empty(t, b.savedLogs[len(b.savedLogs)-1])
	assert.NotContains(t, d.view(), "staged")

	d.keys("U")
	assert.False(t, d.m.confirmUndoAll, "nothing to undo: no confirm")
}

func TestRefresh(t *testing.T) {
	b := &fakeBackend{failIDs: map[string]bool{"t2": true}}
	d := started(b).send(tea.WindowSizeMsg{Width: 140, Height: 30}).keys("c", "j", "f", "1")
	require.Equal(t, 2, d.m.log.Len())

	m, cmd := d.m.Update(press("r"))
	d.m = m.(Model)
	require.NotNil(t, cmd)
	assert.Contains(t, d.view(), "syncing…")
	d.keys("c")
	assert.Equal(t, 2, d.m.log.Len(), "edits wait while pushing")
	assert.Contains(t, d.view(), "sync in progress")
	d.keys("u")
	assert.Equal(t, 2, d.m.log.Len(), "undo waits while pushing")

	d.run(cmd)
	require.Equal(t, 1, d.m.log.Len(), "the sent op left the log")
	op := d.m.log.Ops()[0]
	assert.Equal(t, "t2", op.TxID)
	assert.Equal(t, "update transactions: boom", op.Err, "the failed op stays staged")
	assert.Equal(t, d.m.log.Ops(), b.savedLogs[len(b.savedLogs)-1], "the log is saved after a refresh")
	assert.Contains(t, d.view(), "pushed 1")
	assert.Contains(t, d.view(), "1 staged")
	assert.Contains(t, d.view(), "update transactions: boom")
	assert.Equal(t, int64(102), d.m.store.ServerKnowledge, "the pulled store replaces the old one")

	b.failIDs = nil
	d.keys("r")
	assert.Zero(t, d.m.log.Len())
	assert.Contains(t, d.view(), "pushed 1")
	assert.NotContains(t, d.view(), "boom")
	assert.Contains(t, d.view(), "synced 12:44")

	d.keys("c")
	assert.Equal(t, 1, d.m.log.Len(), "edits work again")
}

func TestRefreshWaitsForPull(t *testing.T) {
	d := started(&fakeBackend{})
	d.m.pulling = true
	d.keys("r")
	assert.Contains(t, d.view(), "sync in progress")
	assert.False(t, d.m.pushing)
}

func TestEditCapturesRootKeys(t *testing.T) {
	d := started(&fakeBackend{}).keys("l", "l", "l", "i", "2", "u", "Q")
	assert.Equal(t, screenTransactions, d.m.active, "keys go to the editor")
	assert.False(t, d.quit)
	d.keys("esc", "tab")
	assert.True(t, d.m.tx.focusAccounts, "tab switches panes outside edit")
}

func TestRegisterMessagesInStatusBar(t *testing.T) {
	d := started(&fakeBackend{}).keys("G", "c")
	assert.Contains(t, d.view(), "reconciled rows can't be uncleared")
	d.keys("o")
	assert.Contains(t, d.view(), "outstanding")
	d.keys("d")
	assert.Contains(t, d.view(), "Delete 1 transaction? y/n")
}

func TestPushBlockedByUnbalancedSplit(t *testing.T) {
	l := &stage.Log{}
	l.Append(stage.Op{Kind: stage.Create, New: &stage.NewTx{
		AccountID: "chk", Date: "2026-12-01", Amount: -10_000, Cleared: "uncleared",
		SubTransactions: []stage.NewSubTx{{Amount: -4_000}},
	}})
	b := &fakeBackend{cacheDir: "testdata"}
	d := start(Options{Backend: b, State: stateFor("plan-1", "chk"), Log: l}).keys("r")
	assert.False(t, d.m.pushing)
	assert.NotContains(t, b.calls, "Refresh", "nothing is sent")
	assert.Contains(t, d.view(), "push blocked: -6.00 left in a split")
}
