package state

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	cases := []struct {
		name string
		s    State
	}{
		{"both set", State{PlanID: "plan-1", AccountID: "acct-1"}},
		{"plan only", State{PlanID: "plan-1"}},
		{"zero", State{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, Save(dir, tc.s))

			got, err := Load(dir)
			require.NoError(t, err)
			assert.Equal(t, tc.s, got)
		})
	}
}

func TestSaveOverwrites(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, Save(dir, State{PlanID: "old", AccountID: "old"}))
	require.NoError(t, Save(dir, State{PlanID: "new"}))

	got, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, State{PlanID: "new"}, got)
}

func TestSaveCreatesDirAndFileMode(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	require.NoError(t, Save(dir, State{PlanID: "p"}))

	info, err := os.Stat(filepath.Join(dir, FileName))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestLoadMissing(t *testing.T) {
	cases := map[string]string{
		"missing file": t.TempDir(),
		"missing dir":  filepath.Join(t.TempDir(), "nope"),
	}
	for name, dir := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := Load(dir)
			require.NoError(t, err)
			assert.Equal(t, State{}, got)
		})
	}
}

func TestLoadCorrupt(t *testing.T) {
	cases := []struct {
		name string
		data string
	}{
		{"garbage", "not json"},
		{"truncated", `{"plan_id": "p`},
		{"empty", ""},
		{"wrong type", `{"plan_id": 42}`},
		{"not an object", `["p"]`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, FileName), []byte(tc.data), 0o600))

			got, err := Load(dir)
			require.NoError(t, err)
			assert.Equal(t, State{}, got)
		})
	}
}

func TestLoadIgnoresUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	data := `{"plan_id": "p", "account_id": "a", "future": true}`
	require.NoError(t, os.WriteFile(filepath.Join(dir, FileName), []byte(data), 0o600))

	got, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, State{PlanID: "p", AccountID: "a"}, got)
}

func TestLoadUnreadable(t *testing.T) {
	skipIfRoot(t)
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	require.NoError(t, os.WriteFile(path, []byte(`{"plan_id":"p"}`), 0o000))

	_, err := Load(dir)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read state")
}

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("permission checks do not apply to root")
	}
}
