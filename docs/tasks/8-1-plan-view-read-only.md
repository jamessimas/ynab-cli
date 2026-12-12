# Task 8.1: Plan view (read-only)

Phase 8: Plan view · Depends on: 5.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Read-only month view.

## Scope

Packages and files: `internal/ui/plan`

## Steps

1. Rows: category groups and their categories with Assigned, Activity, Available. Hidden and deleted categories excluded. Negative Available highlighted.
2. `j`/`k` scroll within the month, `g`/`G`, `ctrl-d`/`ctrl-u`. `h`/`l` previous/next month (bounded by months in the store). `enter` on a group collapses or expands.
3. Header shows the month and Ready to Assign.

## Done when

- [ ] Golden tests for two months and a collapsed group.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
