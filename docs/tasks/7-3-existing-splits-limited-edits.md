# Task 7.3: Existing splits: limited edits

Phase 7: Splits and reconcile · Depends on: 7.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Enforce the v1 rule for splits that already exist in YNAB.

## Scope

Packages and files: `internal/ui/register`

## Steps

1. Allow only Flag, Memo, Cleared and Approved on existing split parents.
2. Any other cell edit on a split parent or child shows "split amounts can't be edited".
3. Make sure squashed updates for split parents never include `subtransactions`, `amount`, `date` or `category_id`.

## Done when

- [ ] Tests for allowed and blocked cells and the PATCH body shape.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
