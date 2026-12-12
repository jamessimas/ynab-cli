# Task 6.7: Filter and outstanding

Phase 6: Register (daily loop) · Depends on: 6.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Narrow the register.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. `/` opens a filter input; matches payee, category, memo, or amount text (case-insensitive substring). `enter` applies, `esc` clears.
2. `o` toggles outstanding-only (uncleared or unapproved). Both filters combine. Status bar shows active filters.

## Done when

- [ ] Tests for each filter and both combined; cursor stays valid when rows disappear.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
