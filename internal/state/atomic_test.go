package state

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteFileAtomic(t *testing.T) {
	cases := []struct {
		name     string
		existing string // written first when non-empty
		perm     os.FileMode
	}{
		{name: "new file", perm: 0o600},
		{name: "replaces existing", existing: "old contents", perm: 0o600},
		{name: "applies perm", perm: 0o640},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "f.json")
			if tc.existing != "" {
				require.NoError(t, os.WriteFile(path, []byte(tc.existing), 0o644))
			}

			require.NoError(t, WriteFileAtomic(path, []byte("new"), tc.perm))

			got, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, "new", string(got))
			info, err := os.Stat(path)
			require.NoError(t, err)
			assert.Equal(t, tc.perm, info.Mode().Perm())
			assertOnlyFile(t, dir, "f.json")
		})
	}
}

func TestWriteFileAtomicCreatesParent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "x", "y")
	require.NoError(t, WriteFileAtomic(filepath.Join(dir, "f"), []byte("data"), 0o600))

	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}

func TestWriteFileAtomicFailedRenameKeepsOld(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.json")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o600))

	rename = func(string, string) error { return errors.New("boom") }
	t.Cleanup(func() { rename = os.Rename })

	err := WriteFileAtomic(path, []byte("new"), 0o600)
	require.ErrorContains(t, err, "boom")

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "old", string(got))
	assertOnlyFile(t, dir, "f.json")
}

func TestWriteFileAtomicReadOnlyDirKeepsOld(t *testing.T) {
	skipIfRoot(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "f.json")
	require.NoError(t, os.WriteFile(path, []byte("old"), 0o600))
	require.NoError(t, os.Chmod(dir, 0o500))
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	err := WriteFileAtomic(path, []byte("new"), 0o600)
	require.ErrorContains(t, err, "create temp file")

	got, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "old", string(got))
	assertOnlyFile(t, dir, "f.json")
}

// assertOnlyFile checks that dir holds just the named file: no temp files left.
func assertOnlyFile(t *testing.T, dir, name string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	assert.Equal(t, []string{name}, names)
}
