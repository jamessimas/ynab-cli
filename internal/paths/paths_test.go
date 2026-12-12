package paths

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// clearEnv unsets every variable the resolver reads, so the host
// environment cannot leak into a test case.
func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"HOME", "AppData", "LocalAppData", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(k, "")
	}
}

func TestResolve(t *testing.T) {
	j := filepath.Join
	tests := []struct {
		name    string
		goos    string
		env     map[string]string
		config  string
		state   string
		cache   string
		wantErr bool
	}{
		{
			name:   "linux XDG vars set",
			goos:   "linux",
			env:    map[string]string{"HOME": "/home/u", "XDG_CONFIG_HOME": "/xdg/config", "XDG_STATE_HOME": "/xdg/state", "XDG_CACHE_HOME": "/xdg/cache"},
			config: j("/xdg/config", "ynab-cli", "init.json"),
			state:  j("/xdg/state", "ynab-cli"),
			cache:  j("/xdg/cache", "ynab-cli"),
		},
		{
			name:   "linux HOME fallback",
			goos:   "linux",
			env:    map[string]string{"HOME": "/home/u"},
			config: j("/home/u", ".config", "ynab-cli", "init.json"),
			state:  j("/home/u", ".local", "state", "ynab-cli"),
			cache:  j("/home/u", ".cache", "ynab-cli"),
		},
		{
			name:    "linux relative XDG var",
			goos:    "linux",
			env:     map[string]string{"HOME": "/home/u", "XDG_CONFIG_HOME": "rel", "XDG_STATE_HOME": "rel", "XDG_CACHE_HOME": "rel"},
			wantErr: true,
		},
		{
			name:    "linux no HOME",
			goos:    "linux",
			wantErr: true,
		},
		{
			name:   "windows",
			goos:   "windows",
			env:    map[string]string{"AppData": `C:\Users\u\AppData\Roaming`, "LocalAppData": `C:\Users\u\AppData\Local`, "XDG_STATE_HOME": "/ignored"},
			config: j(`C:\Users\u\AppData\Roaming`, "ynab-cli", "init.json"),
			state:  j(`C:\Users\u\AppData\Local`, "ynab-cli", "state"),
			cache:  j(`C:\Users\u\AppData\Local`, "ynab-cli", "cache"),
		},
		{
			name:    "windows vars unset",
			goos:    "windows",
			env:     map[string]string{"HOME": "/home/u"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			r := resolver{goos: tt.goos, getenv: os.Getenv}

			config, cerr := r.configFile()
			state, serr := r.stateDir()
			cache, kerr := r.cacheDir()
			if tt.wantErr {
				assert.Error(t, cerr)
				assert.Error(t, serr)
				assert.Error(t, kerr)
				return
			}
			require.NoError(t, cerr)
			require.NoError(t, serr)
			require.NoError(t, kerr)
			assert.Equal(t, tt.config, config)
			assert.Equal(t, tt.state, state)
			assert.Equal(t, tt.cache, cache)
		})
	}
}

// TestExported checks the public functions use the host OS branch.
func TestExported(t *testing.T) {
	clearEnv(t)
	var config, state, cache string
	if runtime.GOOS == "windows" {
		t.Setenv("AppData", `C:\roam`)
		t.Setenv("LocalAppData", `C:\local`)
		config = filepath.Join(`C:\roam`, "ynab-cli", "init.json")
		state = filepath.Join(`C:\local`, "ynab-cli", "state")
		cache = filepath.Join(`C:\local`, "ynab-cli", "cache")
	} else {
		t.Setenv("HOME", "/home/u")
		t.Setenv("XDG_STATE_HOME", "/xdg/state")
		config = filepath.Join("/home/u", ".config", "ynab-cli", "init.json")
		state = filepath.Join("/xdg/state", "ynab-cli")
		cache = filepath.Join("/home/u", ".cache", "ynab-cli")
	}

	got, err := ConfigFile()
	require.NoError(t, err)
	assert.Equal(t, config, got)

	got, err = StateDir()
	require.NoError(t, err)
	assert.Equal(t, state, got)

	got, err = CacheDir()
	require.NoError(t, err)
	assert.Equal(t, cache, got)
}

func TestEnsureDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "a", "b")
	require.NoError(t, EnsureDir(dir))

	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0o700), info.Mode().Perm())
	}

	require.NoError(t, EnsureDir(dir), "existing directory is not an error")
}

func TestEnsureDirError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	assert.Error(t, EnsureDir(filepath.Join(file, "sub")))
}
