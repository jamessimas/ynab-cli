# Task 6.5: Fuzzy matcher and picker

Phase 6: Register (daily loop) · Depends on: 6.4

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Pick payees and categories by typing.

## Scope

Packages and files: `internal/fuzzy`, `internal/ui/picker`, `internal/ui/register`

## Steps

1. `fuzzy.Match(query string, items []string) []Result` with subsequence scoring (consecutive and word-start bonuses), case-insensitive. Keep it about 60 to 100 lines.
2. Picker: popup under the cell, top 8 results, `ctrl-n`/`ctrl-p` or arrows to move, `enter` choose, `esc` cancel.
3. Payee picker includes transfer payees ("Transfer : <account>"). Typing a name with no match offers "Create payee '<name>'" (staged as `payee_name`).
4. Category picker shows "Group: Category" and excludes hidden and deleted categories.
5. Choosing a transfer payee to an on-budget account clears the category.

## Done when

- [ ] Scoring tests (order of results for typical queries).
- [ ] Picker golden tests; test for the create-payee option and transfer handling.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
