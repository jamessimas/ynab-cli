# Task 7.1: Show splits

Phase 7: Splits and reconcile · Depends on: 6.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Display split transactions.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. Split parents show `▸` collapsed and `▾` expanded; `enter` on a parent (not in edit) toggles.
2. Child rows are indented, show Payee (if different), Category, Memo, amounts; they are not selectable for row actions.

## Done when

- [ ] Golden tests collapsed and expanded; cursor movement skips or enters child rows consistently (document the choice).
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
