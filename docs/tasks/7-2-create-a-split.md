# Task 7.2: Create a split

Phase 7: Splits and reconcile · Depends on: 7.1, 6.5

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Split a new (staged, not yet pushed) transaction.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. `s` on a staged create row adds child lines; each child has Category (picker), Memo, Outflow/Inflow.
2. Show the remaining amount to assign; pushing is blocked (status message) while children don't sum to the parent.
3. `s` on an existing pushed transaction shows "Only new transactions can be split in v1".

## Done when

- [ ] Tests: sum check, staged create has `subtransactions` and null category, blocked message on existing rows.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
