// Package paths resolves the config, state and cache locations used by ynab-cli.
//
// Windows uses %AppData% and %LocalAppData%. Every other OS follows the XDG base
// directory spec, falling back to the usual directories under $HOME. The OS
// specific parts live in paths_windows.go and paths_unix.go.
package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

const appName = "ynab-cli"

// ConfigFile returns the path of init.json.
func ConfigFile() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", fmt.Errorf("config directory: %w", err)
	}
	return filepath.Join(dir, "init.json"), nil
}

// StateDir returns the directory for app state such as staged edits.
func StateDir() (string, error) {
	dir, err := stateDir()
	if err != nil {
		return "", fmt.Errorf("state directory: %w", err)
	}
	return dir, nil
}

// CacheDir returns the directory for the cached plan data.
func CacheDir() (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", fmt.Errorf("cache directory: %w", err)
	}
	return dir, nil
}

// EnsureDir creates path and any missing parents with mode 0700.
func EnsureDir(path string) error {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return fmt.Errorf("create directory %s: %w", path, err)
	}
	return nil
}
