package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jamessimas/ynab-cli/internal/state"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// SchemaVersion is the cache file format version. Bump it whenever the
// format or the meaning of a stored field changes; older files are then
// ignored and rebuilt from a full load.
const SchemaVersion = 1

// ErrNoCache means there is no usable cache file for the plan: it is
// missing, corrupt, for another plan or of another schema version. The
// caller does a full load.
var ErrNoCache = errors.New("no usable cache")

// cacheFile is the on-disk form of a Store: plain JSON of its maps.
type cacheFile struct {
	SchemaVersion   int                           `json:"schema_version"`
	PlanID          string                        `json:"plan_id"`
	ServerKnowledge int64                         `json:"server_knowledge"`
	Accounts        map[string]ynab.Account       `json:"accounts"`
	Payees          map[string]ynab.Payee         `json:"payees"`
	CategoryGroups  map[string]ynab.CategoryGroup `json:"category_groups"`
	Categories      map[string]ynab.Category      `json:"categories"`
	Months          map[string]ynab.Month         `json:"months"`
	Transactions    map[string]ynab.Transaction   `json:"transactions"`
}

// cachePath is the cache file of a plan inside dir.
func cachePath(dir, planID string) string {
	return filepath.Join(dir, planID+".json")
}

// Save writes the store to <dir>/<planID>.json atomically, creating dir if
// needed.
func (s *Store) Save(dir string) error {
	data, err := json.Marshal(cacheFile{
		SchemaVersion:   SchemaVersion,
		PlanID:          s.PlanID,
		ServerKnowledge: s.ServerKnowledge,
		Accounts:        s.accounts,
		Payees:          s.payees,
		CategoryGroups:  s.groups,
		Categories:      s.categories,
		Months:          s.months,
		Transactions:    s.transactions,
	})
	if err != nil {
		return fmt.Errorf("encode cache: %w", err)
	}
	if err := state.WriteFileAtomic(cachePath(dir, s.PlanID), data, 0o600); err != nil {
		return fmt.Errorf("save cache: %w", err)
	}
	return nil
}

// Load reads the cache file of planID from dir. It returns ErrNoCache when
// the file is missing, corrupt, for another plan or of another schema
// version. Other read errors, such as permission denied, are returned
// wrapped; the caller may treat them like ErrNoCache.
func Load(dir, planID string) (*Store, error) {
	data, err := os.ReadFile(cachePath(dir, planID))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNoCache
	}
	if err != nil {
		return nil, fmt.Errorf("read cache: %w", err)
	}
	var f cacheFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, ErrNoCache
	}
	if f.SchemaVersion != SchemaVersion || f.PlanID != planID {
		return nil, ErrNoCache
	}
	return &Store{
		PlanID:          f.PlanID,
		ServerKnowledge: f.ServerKnowledge,
		accounts:        orEmpty(f.Accounts),
		payees:          orEmpty(f.Payees),
		groups:          orEmpty(f.CategoryGroups),
		categories:      orEmpty(f.Categories),
		months:          orEmpty(f.Months),
		transactions:    orEmpty(f.Transactions),
	}, nil
}

// orEmpty returns m, or an empty map when m is nil, so a loaded store can be
// merged into.
func orEmpty[T any](m map[string]T) map[string]T {
	if m == nil {
		return map[string]T{}
	}
	return m
}
