# Task 6.3: Register: multi-select

Phase 6: Register (daily loop) · Depends on: 6.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Visual mode for bulk actions.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. `v` starts selection at the cursor; `j`/`k` extend; `esc` cancels.
2. `c`, `f`, `A`, `d` apply to all selected rows (one op per row; `d` confirms once with the count), then leave visual mode.

## Done when

- [ ] Tests for extending up and down, bulk clear, bulk delete confirm, and `u` undoing one row at a time.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
