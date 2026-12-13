// Package paths resolves the config, state and cache locations used by ynab-cli.
//
// Paths follow the XDG Base Directory spec on every OS, so a macOS dev machine
// uses the same layout as Linux. The XDG variables are read directly instead of
// through os.UserConfigDir and os.UserCacheDir, which differ on macOS.
package paths

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const appName = "ynab-cli"

// ConfigFile returns $XDG_CONFIG_HOME/ynab-cli/init.json,
// defaulting to ~/.config/ynab-cli/init.json.
func ConfigFile() (string, error) {
	dir, err := xdgDir("XDG_CONFIG_HOME", ".config")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "init.json"), nil
}

// StateDir returns $XDG_STATE_HOME/ynab-cli, defaulting to ~/.local/state/ynab-cli.
func StateDir() (string, error) {
	return xdgDir("XDG_STATE_HOME", filepath.Join(".local", "state"))
}

// CacheDir returns $XDG_CACHE_HOME/ynab-cli, defaulting to ~/.cache/ynab-cli.
func CacheDir() (string, error) {
	return xdgDir("XDG_CACHE_HOME", ".cache")
}

// EnsureDir creates path and any missing parents with mode 0700.
func EnsureDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create directory %s: %w", path, err)
	}
	return nil
}

// xdgDir returns $name/ynab-cli when $name is an absolute path. Otherwise it
// returns $HOME/fallback/ynab-cli. Relative values are ignored, per the spec.
func xdgDir(name, fallback string) (string, error) {
	if v := os.Getenv(name); filepath.IsAbs(v) {
		return filepath.Join(v, appName), nil
	}
	home := os.Getenv("HOME")
	if home == "" {
		return "", errors.New("$HOME is not set")
	}
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("$HOME must be an absolute path, got %q", home)
	}
	return filepath.Join(home, fallback, appName), nil
}
