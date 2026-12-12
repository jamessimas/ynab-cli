# Task 6.1: Register: read-only grid

Phase 6: Register (daily loop) · Depends on: 5.3

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

The transaction grid with a cell cursor.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. Columns: Flag, Date, Payee, Category, Memo, Outflow, Inflow, Cleared. Widths adapt to terminal width; Memo and Payee shrink first with `…`.
2. Cleared column: `✓` cleared, `·` uncleared, `R` reconciled. Flag column shows a colored `●`. Split parents show `▸` and "(split)" category. Staged rows show a marker.
3. Cell cursor with `h`/`j`/`k`/`l`, `g`/`G`, `ctrl-d`/`ctrl-u`.
4. Render only visible rows. Data comes from `stage.View`.
5. Status bar shows cleared/uncleared balances for the account.

## Done when

- [ ] Golden tests at 120x30 and 80x24.
- [ ] Benchmark: `View()` with 10,000 rows under 5 ms per frame on CI hardware (report the number).
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
