# Task 3.1: store: build and balances

Phase 3: Store and cache · Depends on: 2.2, 0.3

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

In-memory plan data with indexes and balances.

## Scope

Packages and files: `internal/store`

## Steps

1. `type Store struct` holding maps by id for accounts, payees, categories, groups, months, transactions; plus `ServerKnowledge int64` and `PlanID`.
2. `FromPlan(ynab.PlanDetail, sk int64) *Store`.
3. Queries: `Accounts()` (open first, sorted by name; closed excluded), `Transactions(accountID string)` sorted date desc then id (empty accountID = all accounts), `Payees()`, `Categories()` grouped, `Month(yyyy-mm)`.
4. `Balances(accountID) (cleared, uncleared, working money.Milli)` computed from transactions (reconciled counts as cleared).
5. The store does not import `ui` or `sync`.

## Done when

- [ ] Tests with the 2.2 full fixture assert sort order, balances per account, and that deleted entities are excluded.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
