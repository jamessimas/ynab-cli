# Task 4.3: sync engine

Phase 4: Staging and sync · Depends on: 4.2, 3.3, 2.3

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Push staged edits, then pull deltas.

## Scope

Packages and files: `internal/sync`

## Steps

1. `Push(ctx, client, planID, log) (Result, error)`: send creates (one POST), updates (one PATCH), deletes (one DELETE each). Remove succeeded ops from the log; keep failed ones with `Err` set.
2. `Pull(ctx, client, store) error`: `GetPlan` with `since = store.ServerKnowledge` (nil if 0), `Merge`, `Save` cache.
3. `Refresh` = Push then Pull. Return a result with counts and the rate-limit numbers.
4. Define a small interface for the client methods used so tests can fake it.

## Done when

- [ ] Tests with a fake client: all succeed; PATCH fails and the ops stay staged with errors; pull merges and advances server knowledge; zero ops makes no write calls.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
