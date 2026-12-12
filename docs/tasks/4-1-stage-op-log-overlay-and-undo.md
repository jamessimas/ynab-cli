# Task 4.1: stage: op log, overlay and undo

Phase 4: Staging and sync · Depends on: 3.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Represent staged edits and show the store with them applied.

## Scope

Packages and files: `internal/stage`

## Steps

1. `type Op struct { Kind (Create|Update|Delete); TxID string; Fields Patch; New *NewTx; Err string }`. Creates use a temporary local id (`local-<n>`).
2. `type Log struct` with `Append(Op)`, `Undo() (Op, bool)` (pops last), `Clear()`, `Len()`, `Ops()`.
3. `View(store, log)`: returns transactions for an account with ops applied (updates merged, deletes hidden, creates shown at top) and a set of staged tx ids for row markers. Balances in the view include staged changes.
4. Pure functions; no I/O.

## Done when

- [ ] Tests: update then undo restores; delete hides; create shows; ordering of multiple updates to the same row; balances reflect staged cleared toggles.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
