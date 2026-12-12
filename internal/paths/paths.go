// Package paths resolves the config, state and cache locations used by ynab-cli.
//
// Windows uses %AppData% and %LocalAppData%. Every other OS follows the XDG base
// directory spec, falling back to the usual directories under $HOME.
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

const appName = "ynab-cli"

// resolver holds the inputs that decide each path, so tests can run every OS
// branch on any machine.
type resolver struct {
	goos   string
	getenv func(string) string
}

func defaultResolver() resolver {
	return resolver{goos: runtime.GOOS, getenv: os.Getenv}
}

// ConfigFile returns the path of init.json.
func ConfigFile() (string, error) { return defaultResolver().configFile() }

// StateDir returns the directory for app state such as staged edits.
func StateDir() (string, error) { return defaultResolver().stateDir() }

// CacheDir returns the directory for the cached plan data.
func CacheDir() (string, error) { return defaultResolver().cacheDir() }

// EnsureDir creates path and any missing parents with mode 0700.
func EnsureDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create directory %s: %w", path, err)
	}
	return nil
}

// configFile mirrors os.UserConfigDir, then appends ynab-cli/init.json.
func (r resolver) configFile() (string, error) {
	var base string
	var err error
	if r.goos == "windows" {
		base, err = r.env("AppData")
	} else {
		base, err = r.xdg("XDG_CONFIG_HOME", ".config")
	}
	if err != nil {
		return "", fmt.Errorf("config directory: %w", err)
	}
	return filepath.Join(base, appName, "init.json"), nil
}

func (r resolver) stateDir() (string, error) {
	if r.goos == "windows" {
		base, err := r.env("LocalAppData")
		if err != nil {
			return "", fmt.Errorf("state directory: %w", err)
		}
		return filepath.Join(base, appName, "state"), nil
	}
	base, err := r.xdg("XDG_STATE_HOME", filepath.Join(".local", "state"))
	if err != nil {
		return "", fmt.Errorf("state directory: %w", err)
	}
	return filepath.Join(base, appName), nil
}

// cacheDir mirrors os.UserCacheDir. On Windows the cache gets its own
// subdirectory so it does not mix with state under %LocalAppData%\ynab-cli.
func (r resolver) cacheDir() (string, error) {
	if r.goos == "windows" {
		base, err := r.env("LocalAppData")
		if err != nil {
			return "", fmt.Errorf("cache directory: %w", err)
		}
		return filepath.Join(base, appName, "cache"), nil
	}
	base, err := r.xdg("XDG_CACHE_HOME", ".cache")
	if err != nil {
		return "", fmt.Errorf("cache directory: %w", err)
	}
	return filepath.Join(base, appName), nil
}

// env returns a required environment variable.
func (r resolver) env(name string) (string, error) {
	v := r.getenv(name)
	if v == "" {
		return "", fmt.Errorf("%%%s%% is not set", name)
	}
	return v, nil
}

// xdg returns $name if set, else $HOME/fallback. Like the os package, a relative
// $name is an error.
func (r resolver) xdg(name, fallback string) (string, error) {
	if v := r.getenv(name); v != "" {
		if !isAbsUnix(v) {
			return "", fmt.Errorf("$%s must be an absolute path, got %q", name, v)
		}
		return v, nil
	}
	home := r.getenv("HOME")
	if home == "" {
		return "", errors.New("neither $" + name + " nor $HOME is set")
	}
	return filepath.Join(home, fallback), nil
}

// isAbsUnix reports whether p is an absolute Unix path. filepath.IsAbs would
// reject "/home/x" when the tests for the Unix branch run on Windows.
func isAbsUnix(p string) bool { return len(p) > 0 && p[0] == '/' }
