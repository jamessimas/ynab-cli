# Task 6.4: Register: inline editing

Phase 6: Register (daily loop) · Depends on: 6.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Edit Date, Memo, Outflow and Inflow cells in place.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. `i` or `enter` opens a `bubbles/textinput` in the cell with the current value.
2. In edit: `enter` saves and leaves; `esc` discards and leaves without confirm; `tab` saves and moves to the next editable cell.
3. Validation: date with the configured format and not in the future; amounts via `money.Parse`. On error keep the editor open and show the message in the status bar.
4. Outflow and Inflow are exclusive: saving one sets the other to zero.
5. On existing split parents, only Memo is editable here (date and amount are blocked with "split amounts can't be edited").

## Done when

- [ ] Tests: valid edits stage the right fields; invalid date/amount; esc discards; tab moves; outflow/inflow exclusivity; split block.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
