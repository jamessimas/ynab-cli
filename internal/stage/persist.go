package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jamessimas/ynab-cli/internal/state"
)

// LogFileName is the name of the staged log file inside the state directory.
const LogFileName = "staged.json"

// logVersion is the version of the staged log file format.
const logVersion = 1

// logFile is the on-disk form of a Log.
type logFile struct {
	Version int  `json:"version"`
	NextID  int  `json:"next_id"`
	Ops     []Op `json:"ops"`
}

var kindNames = map[Kind]string{Create: "create", Update: "update", Delete: "delete"}

// MarshalText writes the kind as "create", "update" or "delete".
func (k Kind) MarshalText() ([]byte, error) {
	name, ok := kindNames[k]
	if !ok {
		return nil, fmt.Errorf("unknown op kind %d", int(k))
	}
	return []byte(name), nil
}

// UnmarshalText reads a kind written by MarshalText.
func (k *Kind) UnmarshalText(b []byte) error {
	for kind, name := range kindNames {
		if name == string(b) {
			*k = kind
			return nil
		}
	}
	return fmt.Errorf("unknown op kind %q", b)
}

// SaveLog writes l to staged.json in dir atomically, creating dir if needed.
func SaveLog(dir string, l *Log) error {
	data, err := json.MarshalIndent(logFile{Version: logVersion, NextID: l.next, Ops: l.ops}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode staged log: %w", err)
	}
	if err := state.WriteFileAtomic(filepath.Join(dir, LogFileName), append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("save staged log: %w", err)
	}
	return nil
}

// LoadLog reads staged.json from dir. A missing file yields an empty log.
// Unlike app state, staged edits are the user's unsent work, so a corrupt
// or unknown-version file is an error rather than silently dropped.
func LoadLog(dir string) (*Log, error) {
	data, err := os.ReadFile(filepath.Join(dir, LogFileName))
	if errors.Is(err, fs.ErrNotExist) {
		return &Log{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read staged log: %w", err)
	}
	var f logFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("decode staged log: %w", err)
	}
	if f.Version != logVersion {
		return nil, fmt.Errorf("staged log: unsupported version %d", f.Version)
	}
	l := &Log{next: f.NextID}
	for _, op := range f.Ops {
		l.Append(op)
	}
	return l, nil
}
