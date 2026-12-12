//go:build !windows

package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

func configDir() (string, error) { return xdg("XDG_CONFIG_HOME", ".config") }

func stateDir() (string, error) { return xdg("XDG_STATE_HOME", filepath.Join(".local", "state")) }

func cacheDir() (string, error) { return xdg("XDG_CACHE_HOME", ".cache") }

// xdg returns $name/ynab-cli if $name is set, else $HOME/fallback/ynab-cli.
// Like the os package, a relative $name is an error.
func xdg(name, fallback string) (string, error) {
	if v := os.Getenv(name); v != "" {
		if !filepath.IsAbs(v) {
			return "", fmt.Errorf("$%s must be an absolute path, got %q", name, v)
		}
		return filepath.Join(v, appName), nil
	}
	home := os.Getenv("HOME")
	if home == "" {
		return "", fmt.Errorf("neither $%s nor $HOME is set", name)
	}
	return filepath.Join(home, fallback, appName), nil
}
