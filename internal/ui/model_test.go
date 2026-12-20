package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

// cachedStart is a model that opened plan-1 from the testdata cache.
func cachedStart(log *stage.Log) *driver {
	return start(Options{
		Backend: &fakeBackend{cacheDir: "testdata"},
		State:   stateFor("plan-1", "chk"),
		Log:     log,
	})
}

func stagedLog(n int) *stage.Log {
	l := &stage.Log{}
	for range n {
		l.Append(stage.Op{Kind: stage.Delete, TxID: "t1"})
	}
	return l
}

func TestGoldenFrame(t *testing.T) {
	tests := []struct {
		name string
		d    func() *driver
	}{
		{"frame", func() *driver { return cachedStart(nil) }},
		{"frame_plan", func() *driver { return cachedStart(nil).keys("2") }},
		{"help", func() *driver { return cachedStart(nil).keys("?") }},
		{"quit_confirm", func() *driver { return cachedStart(stagedLog(3)).keys("Q") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			golden.Assert(t, tt.name, tt.d().view())
		})
	}
}

func TestKeys(t *testing.T) {
	tests := []struct {
		name        string
		staged      int
		keys        []string
		wantScreen  screenID
		wantHelp    bool
		wantConfirm bool
		wantQuit    bool
	}{
		{name: "starts on transactions", wantScreen: screenTransactions},
		{name: "2 shows plan", keys: []string{"2"}, wantScreen: screenPlan},
		{name: "1 shows transactions", keys: []string{"2", "1"}, wantScreen: screenTransactions},
		{name: "? opens help", keys: []string{"?"}, wantHelp: true},
		{name: "? closes help", keys: []string{"?", "?"}},
		{name: "esc closes help", keys: []string{"?", "esc"}},
		{name: "help swallows screen keys", keys: []string{"?", "2"}, wantHelp: true},
		{name: "Q quits when nothing staged", keys: []string{"Q"}, wantQuit: true},
		{name: "Q asks when staged", staged: 2, keys: []string{"Q"}, wantConfirm: true},
		{name: "y confirms quit", staged: 2, keys: []string{"Q", "y"}, wantConfirm: true, wantQuit: true},
		{name: "n cancels quit", staged: 2, keys: []string{"Q", "n"}},
		{name: "esc cancels quit", staged: 2, keys: []string{"Q", "esc"}},
		{name: "confirm ignores other keys", staged: 2, keys: []string{"Q", "2"}, wantConfirm: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := cachedStart(stagedLog(tt.staged)).keys(tt.keys...)
			assert.Equal(t, tt.wantScreen, d.m.active)
			assert.Equal(t, tt.wantHelp, d.m.showHelp)
			assert.Equal(t, tt.wantConfirm, d.m.confirmQuit)
			assert.Equal(t, tt.wantQuit, d.quit)
		})
	}
}
