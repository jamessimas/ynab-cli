package paths_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/paths"
)

func TestDirs(t *testing.T) {
	funcs := []struct {
		name    string
		env     string
		fn      func() (string, error)
		xdgWant string // result when env is /xdg
		defWant string // result when falling back to HOME=/home/u
	}{
		{"ConfigFile", "XDG_CONFIG_HOME", paths.ConfigFile, "/xdg/ynab-cli/init.json", "/home/u/.config/ynab-cli/init.json"},
		{"StateDir", "XDG_STATE_HOME", paths.StateDir, "/xdg/ynab-cli", "/home/u/.local/state/ynab-cli"},
		{"CacheDir", "XDG_CACHE_HOME", paths.CacheDir, "/xdg/ynab-cli", "/home/u/.cache/ynab-cli"},
	}
	cases := []struct {
		name   string
		xdg    string
		useXDG bool // expect the XDG path rather than the HOME fallback
	}{
		{name: "set", xdg: "/xdg", useXDG: true},
		{name: "set with trailing slash", xdg: "/xdg/", useXDG: true},
		{name: "unset", xdg: ""},
		{name: "relative is ignored", xdg: "xdg"},
		{name: "dot relative is ignored", xdg: "./xdg"},
	}
	for _, f := range funcs {
		for _, tc := range cases {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) {
				t.Setenv("HOME", "/home/u")
				t.Setenv(f.env, tc.xdg)

				got, err := f.fn()
				require.NoError(t, err)
				want := f.defWant
				if tc.useXDG {
					want = f.xdgWant
				}
				assert.Equal(t, want, got)
			})
		}
	}
}

func TestDirsHomeErrors(t *testing.T) {
	fns := map[string]func() (string, error){
		"ConfigFile": paths.ConfigFile,
		"StateDir":   paths.StateDir,
		"CacheDir":   paths.CacheDir,
	}
	homes := map[string]string{
		"HOME unset":    "",
		"HOME relative": "home/u",
	}
	for fname, fn := range fns {
		for hname, home := range homes {
			t.Run(fname+"/"+hname, func(t *testing.T) {
				t.Setenv("HOME", home)
				t.Setenv("XDG_CONFIG_HOME", "")
				t.Setenv("XDG_STATE_HOME", "")
				t.Setenv("XDG_CACHE_HOME", "")

				_, err := fn()
				require.Error(t, err)
			})
		}
	}
}

func TestDirsXDGSetWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("XDG_CACHE_HOME", "/xdg")

	got, err := paths.CacheDir()
	require.NoError(t, err)
	assert.Equal(t, "/xdg/ynab-cli", got)
}

func TestEnsureDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")

	require.NoError(t, paths.EnsureDir(dir))
	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())

	// Calling it again on an existing directory is fine.
	require.NoError(t, paths.EnsureDir(dir))
}

func TestEnsureDirFailsOnFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "f")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	require.Error(t, paths.EnsureDir(file))
}
