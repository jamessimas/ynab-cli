# Task 9.1: Integration suite

Phase 9: Integration and release · Depends on: 6.6, 7.4

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

End-to-end tests of the daily loop against a fake server.

## Scope

Packages and files: `test/integration`

## Steps

1. Stateful fake YNAB server on `httptest` implementing the endpoints in DESIGN.md, including `server_knowledge` deltas and deletes.
2. Drive the root UI model with key messages (no real terminal).
3. Scenario: start with cache, pull a delta, clear 3 rows, edit a payee, add a new split, delete a row, press `r`; assert exact requests (1 POST, 1 PATCH, 1 DELETE, 1 GET) and the final view.
4. Scenario: a PATCH failure keeps ops staged and shows the error.
5. Build tag `integration`. Update README "Running tests".

## Done when

- [ ] Suite passes locally and in CI on both OSes.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
