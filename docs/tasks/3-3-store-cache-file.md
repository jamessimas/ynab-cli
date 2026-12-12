# Task 3.3: store: cache file

Phase 3: Store and cache · Depends on: 3.2, 1.1, 1.3

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Save and load the store per plan.

## Scope

Packages and files: `internal/store`

## Steps

1. `Save(dir string) error` → `<dir>/<planID>.json` via `state.WriteFileAtomic`, including a `schema_version` int.
2. `Load(dir, planID) (*Store, error)` returns `ErrNoCache` if missing, corrupt or schema mismatch (caller then does a full load).
3. Keep the format plain JSON of the store's maps.

## Done when

- [ ] Round-trip test; corrupt file and old schema return `ErrNoCache`; benchmark load of a 10,000-transaction store and note the time in the PR.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
