//go:build windows

package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

func configDir() (string, error) { return under("AppData") }

func stateDir() (string, error) { return under("LocalAppData", "state") }

// cacheDir gets its own subdirectory so it does not mix with state under
// %LocalAppData%\ynab-cli.
func cacheDir() (string, error) { return under("LocalAppData", "cache") }

// under returns %name%\ynab-cli joined with elem. The variable is required.
func under(name string, elem ...string) (string, error) {
	base := os.Getenv(name)
	if base == "" {
		return "", fmt.Errorf("%%%s%% is not set", name)
	}
	return filepath.Join(append([]string{base, appName}, elem...)...), nil
}
