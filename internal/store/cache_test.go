package store

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/ynab"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := withDeleted(t)
	require.NoError(t, s.Save(dir))

	got, err := Load(dir, "plan-1")
	require.NoError(t, err)
	assert.Equal(t, s, got)
	assert.Equal(t, s.Transactions(""), got.Transactions(""))
	assert.Equal(t, s.Categories(), got.Categories())

	info, err := os.Stat(filepath.Join(dir, "plan-1.json"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestSaveOverwrites(t *testing.T) {
	dir := t.TempDir()
	s := withDeleted(t)
	require.NoError(t, s.Save(dir))

	delta, sk := loadPlan(t, "plan_delta.json")
	s.Merge(delta, sk)
	require.NoError(t, s.Save(dir))

	got, err := Load(dir, "plan-1")
	require.NoError(t, err)
	assert.Equal(t, s, got)
}

func TestLoadNoCache(t *testing.T) {
	tests := []struct {
		name string
		data string // "" means no file
	}{
		{name: "missing"},
		{name: "not json", data: "not json"},
		{name: "truncated", data: `{"schema_version":1,"plan_id":"plan-1","accounts":{`},
		{name: "wrong type", data: `{"schema_version":"1","plan_id":"plan-1"}`},
		{name: "old schema", data: fmt.Sprintf(`{"schema_version":%d,"plan_id":"plan-1"}`, SchemaVersion-1)},
		{name: "no schema", data: `{"plan_id":"plan-1"}`},
		{name: "other plan", data: fmt.Sprintf(`{"schema_version":%d,"plan_id":"plan-2"}`, SchemaVersion)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.data != "" {
				require.NoError(t, os.WriteFile(filepath.Join(dir, "plan-1.json"), []byte(tt.data), 0o600))
			}
			s, err := Load(dir, "plan-1")
			require.ErrorIs(t, err, ErrNoCache)
			assert.Nil(t, s)
		})
	}
}

func TestLoadMissingMapsCanMerge(t *testing.T) {
	dir := t.TempDir()
	data := fmt.Sprintf(`{"schema_version":%d,"plan_id":"plan-1","server_knowledge":5}`, SchemaVersion)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "plan-1.json"), []byte(data), 0o600))

	s, err := Load(dir, "plan-1")
	require.NoError(t, err)
	assert.Equal(t, int64(5), s.ServerKnowledge)
	assert.Empty(t, s.Accounts())

	p, sk := fullPlan(t)
	s.Merge(p, sk)
	assert.Equal(t, FromPlan(p, sk).Transactions(""), s.Transactions(""))
}

func TestLoadUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any file")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "plan-1.json")
	require.NoError(t, os.WriteFile(path, []byte("{}"), 0o000))

	_, err := Load(dir, "plan-1")
	require.Error(t, err)
	assert.NotErrorIs(t, err, ErrNoCache)
}

func TestSaveError(t *testing.T) {
	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o600))

	err := withDeleted(t).Save(filepath.Join(blocker, "cache"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "save cache")
}

// bigStore builds a store with n transactions spread over a few accounts,
// payees and categories, every tenth one a split.
func bigStore(n int) *Store {
	p := ynab.PlanDetail{ID: "plan-big"}
	for i := range 5 {
		p.Accounts = append(p.Accounts, ynab.Account{ID: fmt.Sprintf("acct-%d", i), Name: fmt.Sprintf("Account %d", i)})
	}
	for i := range 500 {
		p.Payees = append(p.Payees, ynab.Payee{ID: fmt.Sprintf("payee-%d", i), Name: fmt.Sprintf("Payee %d", i)})
	}
	for i := range 100 {
		p.Categories = append(p.Categories, ynab.Category{ID: fmt.Sprintf("cat-%d", i), Name: fmt.Sprintf("Category %d", i)})
	}
	for i := range n {
		id := fmt.Sprintf("txn-%06d", i)
		p.Transactions = append(p.Transactions, ynab.Transaction{
			ID:         id,
			Date:       fmt.Sprintf("20%02d-%02d-%02d", 20+i%7, 1+i%12, 1+i%28),
			Amount:     -int64(i * 10),
			Memo:       "memo text for a transaction",
			Cleared:    ynab.ClearedCleared,
			Approved:   true,
			AccountID:  fmt.Sprintf("acct-%d", i%5),
			PayeeID:    fmt.Sprintf("payee-%d", i%500),
			CategoryID: fmt.Sprintf("cat-%d", i%100),
		})
		if i%10 == 0 {
			for j := range 2 {
				p.SubTransactions = append(p.SubTransactions, ynab.SubTransaction{
					ID: fmt.Sprintf("%s-sub-%d", id, j), TransactionID: id, Amount: -int64(i * 5),
				})
			}
		}
	}
	return FromPlan(p, 1)
}

func BenchmarkLoad10k(b *testing.B) {
	dir := b.TempDir()
	require.NoError(b, bigStore(10_000).Save(dir))
	info, err := os.Stat(filepath.Join(dir, "plan-big.json"))
	require.NoError(b, err)
	b.SetBytes(info.Size())

	for b.Loop() {
		if _, err := Load(dir, "plan-big"); err != nil {
			b.Fatal(err)
		}
	}
}
