package paths_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/paths"
)

// pathCase is one environment and the paths it should resolve to. An empty
// want field means that function must return an error.
type pathCase struct {
	name   string
	env    map[string]string
	config string
	state  string
	cache  string
}

// runPathCases sets each case's environment, with every variable the package
// reads cleared first, and checks the three exported path functions.
func runPathCases(t *testing.T, tests []pathCase) {
	t.Helper()
	vars := []string{"HOME", "AppData", "LocalAppData", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range vars {
				t.Setenv(k, "")
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			check(t, "ConfigFile", paths.ConfigFile, tt.config)
			check(t, "StateDir", paths.StateDir, tt.state)
			check(t, "CacheDir", paths.CacheDir, tt.cache)
		})
	}
}

func check(t *testing.T, name string, fn func() (string, error), want string) {
	t.Helper()
	got, err := fn()
	if want == "" {
		assert.Error(t, err, name)
		return
	}
	require.NoError(t, err, name)
	assert.Equal(t, want, got, name)
}

func TestEnsureDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	require.NoError(t, paths.EnsureDir(dir))

	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
	}

	require.NoError(t, paths.EnsureDir(dir), "existing directory is not an error")
}

func TestEnsureDirError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	assert.Error(t, paths.EnsureDir(filepath.Join(file, "sub")))
}
