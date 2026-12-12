//go:build windows

package paths_test

import (
	"path/filepath"
	"testing"
)

func TestPathsWindows(t *testing.T) {
	j := filepath.Join
	runPathCases(t, []pathCase{
		{
			name:   "AppData and LocalAppData set",
			env:    map[string]string{"AppData": `C:\Users\u\AppData\Roaming`, "LocalAppData": `C:\Users\u\AppData\Local`, "XDG_STATE_HOME": `C:\ignored`},
			config: j(`C:\Users\u\AppData\Roaming`, "ynab-cli", "init.json"),
			state:  j(`C:\Users\u\AppData\Local`, "ynab-cli", "state"),
			cache:  j(`C:\Users\u\AppData\Local`, "ynab-cli", "cache"),
		},
		{
			name: "vars unset",
			env:  map[string]string{"HOME": `C:\Users\u`},
		},
	})
}
