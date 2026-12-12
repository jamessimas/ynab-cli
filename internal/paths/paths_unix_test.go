//go:build !windows

package paths_test

import (
	"path/filepath"
	"testing"
)

func TestPathsXDG(t *testing.T) {
	j := filepath.Join
	runPathCases(t, []pathCase{
		{
			name:   "XDG vars set",
			env:    map[string]string{"HOME": "/home/u", "XDG_CONFIG_HOME": "/xdg/config", "XDG_STATE_HOME": "/xdg/state", "XDG_CACHE_HOME": "/xdg/cache"},
			config: j("/xdg/config", "ynab-cli", "init.json"),
			state:  j("/xdg/state", "ynab-cli"),
			cache:  j("/xdg/cache", "ynab-cli"),
		},
		{
			name:   "HOME fallback",
			env:    map[string]string{"HOME": "/home/u"},
			config: j("/home/u", ".config", "ynab-cli", "init.json"),
			state:  j("/home/u", ".local", "state", "ynab-cli"),
			cache:  j("/home/u", ".cache", "ynab-cli"),
		},
		{
			name: "relative XDG vars",
			env:  map[string]string{"HOME": "/home/u", "XDG_CONFIG_HOME": "rel", "XDG_STATE_HOME": "rel", "XDG_CACHE_HOME": "rel"},
		},
		{
			name: "no HOME",
			env:  map[string]string{"AppData": `C:\roam`, "LocalAppData": `C:\local`},
		},
	})
}
