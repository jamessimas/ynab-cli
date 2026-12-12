# Task 6.6: Add transaction

Phase 6: Register (daily loop) · Depends on: 6.5

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Create a new transaction from the register.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. `a` inserts a staged create row at the top: today's date, current account (when "All accounts" is selected, ask for the account with the picker first), uncleared, approved.
2. The cursor goes to Date in edit mode; `tab` walks Date → Payee → Category → Memo → Outflow → Inflow.
3. `esc` on a new untouched row removes it (undo the create).

## Done when

- [ ] Tests: defaults, the tab walk, removing an untouched row, staged create has the right fields.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
