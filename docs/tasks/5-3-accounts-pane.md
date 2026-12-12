# Task 5.3: Accounts pane

Phase 5: TUI shell · Depends on: 5.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Left pane listing accounts.

## Scope

Packages and files: `internal/ui/accounts`, `internal/ui`

## Steps

1. "All accounts" first, then open accounts grouped as in YNAB (on-budget, then tracking), with working balance.
2. `j`/`k`, `g`/`G` move; `tab` switches focus with the register; moving selection updates the register and saves `AccountID` to state.
3. Opens on the last opened account from state.

## Done when

- [ ] Golden tests for the pane focused and unfocused.
- [ ] Test that changing selection saves state.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
