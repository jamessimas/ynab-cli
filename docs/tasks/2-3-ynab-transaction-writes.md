# Task 2.3: YNAB transaction writes

Phase 2: YNAB client · Depends on: 2.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Create, bulk update and delete transactions.

## Scope

Packages and files: `internal/ynab`

## Steps

1. `CreateTransactions(ctx, planID, []SaveTransaction) ([]Transaction, serverKnowledge, error)` → POST with `{"transactions":[...]}`.
2. `UpdateTransactions(ctx, planID, []SaveTransactionWithID) ([]Transaction, serverKnowledge, error)` → PATCH.
3. `DeleteTransaction(ctx, planID, id) error` → DELETE.
4. `SaveTransaction` uses pointer fields so only changed fields are sent (`omitempty` on pointers). `flag_color` must be able to send explicit `null` to clear a flag: use a small custom type for that.
5. Support `payee_name` (for new payees), `payee_id`, `subtransactions` on create.

## Done when

- [ ] Tests assert exact JSON request bodies for: a cleared toggle (only `id` and `cleared`), a flag clear (explicit null), a new split create, a new payee by name.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
