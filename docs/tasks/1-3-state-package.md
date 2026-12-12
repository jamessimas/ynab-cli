# Task 1.3: state package

Phase 1: Config and paths · Depends on: 1.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Persist small app state between runs.

## Scope

Packages and files: `internal/state`

## Steps

1. `type State struct { PlanID, AccountID string }` saved as `state.json` in the state dir.
2. `Load(dir) (State, error)` returns a zero State if the file is missing or corrupt (log nothing; corrupt files are ignored).
3. `Save(dir, State) error` writes atomically: temp file in the same dir, `fsync`, rename.
4. Put the atomic write helper in `internal/state/atomic.go` as `WriteFileAtomic(path, data, perm)` so later packages can reuse it (export it).

## Done when

- [ ] Round-trip test, missing file test, corrupt file test, and a test that a failed write leaves the old file intact.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
