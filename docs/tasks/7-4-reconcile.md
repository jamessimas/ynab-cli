# Task 7.4: Reconcile

Phase 7: Splits and reconcile · Depends on: 6.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Reconcile an account.

## Scope

Packages and files: `internal/ui/reconcile`, `internal/ui/register`

## Steps

1. `E` opens a prompt for the statement balance (money.Parse). Disabled on "All accounts".
2. If it equals the cleared balance (from the staged view): stage `reconciled` on all cleared rows of the account and show "Reconciled, press r to push".
3. Otherwise show the difference with two choices: go back, or create an adjustment (stage a cleared transaction for the difference with payee name "Reconciliation Balance Adjustment", no category, then stage reconciled on all cleared rows).

## Done when

- [ ] Tests: match, mismatch-back, mismatch-adjust; staged ops are correct.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
