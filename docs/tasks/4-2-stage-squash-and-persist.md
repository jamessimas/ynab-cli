# Task 4.2: stage: squash and persist

Phase 4: Staging and sync · Depends on: 4.1, 1.3

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Turn the log into the minimum set of API requests, and survive restarts.

## Scope

Packages and files: `internal/stage`

## Steps

1. `Squash(log) Batch` where `Batch{Creates []ynab.SaveTransaction; Updates []ynab.SaveTransactionWithID; Deletes []string}` and a map from each request item back to op indexes.
2. Rules: create+updates → one create with merged fields; create+delete → nothing; updates on same id → one update with last value per field; update+delete → delete.
3. `SaveLog(dir, log)` / `LoadLog(dir)` as `staged.json` in the state dir via `state.WriteFileAtomic`.

## Done when

- [ ] Table tests for each squash rule; round-trip of a log with all op kinds.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
