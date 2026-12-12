# Task 2.2: YNAB types and reads

Phase 2: YNAB client · Depends on: 2.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Typed reads for plans and the full or delta plan export.

## Scope

Packages and files: `internal/ynab`

## Steps

1. Types mirroring the spec for: PlanSummary, Account, Payee, CategoryGroup, Category, Month (with categories), Transaction, SubTransaction. Amounts as `int64` milliunits. Include `Deleted bool` everywhere the API has it, and `TransferAccountID` on payees.
2. `ListPlans(ctx) ([]PlanSummary, error)` → `GET /plans`.
3. `GetPlan(ctx, planID string, since *int64) (PlanDetail, serverKnowledge int64, error)` → `GET /plans/{id}` with `last_knowledge_of_server` when `since` is set.
4. Fixtures in `testdata/`: a small full plan (2 accounts, 1 split, 1 transfer, 2 months) and a delta (1 changed, 1 deleted, 1 new). Hand-write them; no real data.

## Done when

- [ ] Tests decode both fixtures and assert counts, a split's subtransactions, and that `last_knowledge_of_server` is sent only when `since` is set.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
