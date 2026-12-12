# Task 6.2: Register: row actions and sync keys

Phase 6: Register (daily loop) · Depends on: 6.1, 4.3

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Single-row actions that stage ops, plus undo and refresh.

## Scope

Packages and files: `internal/ui/register`, `internal/ui`

## Steps

1. `c` toggles cleared/uncleared (reconciled rows: no-op with a status message). `f` cycles none→red→orange→yellow→green→blue→purple→none. `A` approves. `d` asks confirm then stages delete.
2. `u` undo last, `U` confirm then clear all. `r` runs `Refresh` in the background; status bar shows "syncing…" then the result or errors.
3. Each staged change saves the log to disk.

## Done when

- [ ] Tests assert the staged ops after each key and that `u`/`U` restore the view.
- [ ] Test that `r` with a fake sync clears succeeded ops.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
