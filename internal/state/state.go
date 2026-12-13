// Package state persists small app state between runs, such as the last
// opened plan and account, and provides an atomic file write helper.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// FileName is the name of the state file inside the state directory.
const FileName = "state.json"

// State is the app state remembered between runs.
type State struct {
	PlanID    string `json:"plan_id"`
	AccountID string `json:"account_id"`
}

// Load reads the state file from dir. A missing or corrupt file yields a zero
// State and no error: state is a convenience and is rebuilt as the app runs.
// Other read errors, such as permission denied, are returned.
func Load(dir string) (State, error) {
	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("read state: %w", err)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, nil
	}
	return s, nil
}

// Save writes s to the state file in dir atomically, creating dir if needed.
func Save(dir string, s State) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("encode state: %w", err)
	}
	if err := WriteFileAtomic(filepath.Join(dir, FileName), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("save state: %w", err)
	}
	return nil
}
