# Task 3.2: store: delta merge

Phase 3: Store and cache · Depends on: 3.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Apply a delta response to the store.

## Scope

Packages and files: `internal/store`

## Steps

1. `(*Store).Merge(ynab.PlanDetail, sk int64)`: upsert every entity by id; remove entities with `Deleted`; for transactions, replace subtransactions as a whole set and drop deleted ones.
2. Set `ServerKnowledge` to the new value only after merge.
3. Merge must be idempotent.

## Done when

- [ ] Tests with the 2.2 delta fixture: changed, deleted and new transactions; split change; applying the same delta twice gives the same store.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
