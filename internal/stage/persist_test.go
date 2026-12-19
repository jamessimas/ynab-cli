package stage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/ynab"
)

func TestSaveLoadLogRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{
		AccountID: "chk", Date: "2026-12-12", Amount: -3000, PayeeName: "New Shop",
		Cleared: ynab.ClearedUncleared, FlagColor: "blue",
		SubTransactions: []NewSubTx{{Amount: -1000, CategoryID: "c1"}, {Amount: -2000, Memo: "m"}},
	}})
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{
		Date: ptr("2026-12-01"), Amount: ptr(int64(-5)), PayeeID: ptr("p2"), CategoryID: ptr("c2"),
		Memo: ptr(""), Cleared: ptr(ynab.ClearedReconciled), Approved: ptr(false), FlagColor: ptr(""),
	}, Err: "boom"})
	l.Append(Op{Kind: Delete, TxID: "t2"})
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk"}})
	l.Undo() // local-2 is handed out but no longer in the log

	require.NoError(t, SaveLog(dir, &l))
	info, err := os.Stat(filepath.Join(dir, LogFileName))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	got, err := LoadLog(dir)
	require.NoError(t, err)
	assert.Equal(t, l.Ops(), got.Ops())
	assert.Equal(t, "local-3", got.NewLocalID(), "local ids are not reused after reload")
}

func TestLoadLogMissingIsEmpty(t *testing.T) {
	l, err := LoadLog(t.TempDir())
	require.NoError(t, err)
	assert.Zero(t, l.Len())
}

func TestLoadLogErrors(t *testing.T) {
	tests := []struct {
		name, data, want string
	}{
		{"corrupt", `{"version":`, "decode staged log"},
		{"unknown version", `{"version":99,"ops":[]}`, "unsupported version 99"},
		{"unknown kind", `{"version":1,"ops":[{"kind":"merge","tx_id":"t1"}]}`, `unknown op kind "merge"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, LogFileName), []byte(tt.data), 0o600))
			_, err := LoadLog(dir)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

func TestSaveLogUnknownKind(t *testing.T) {
	l := Log{ops: []Op{{Kind: Kind(42), TxID: "t1"}}}
	err := SaveLog(t.TempDir(), &l)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown op kind 42")
}
