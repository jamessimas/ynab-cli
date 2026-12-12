# Task 9.2: Live smoke test

Phase 9: Integration and release · Depends on: 9.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Optional test against a real throwaway YNAB plan.

## Scope

Packages and files: `test/integration`, `.github/workflows`

## Steps

1. Skipped unless `YNAB_TEST_TOKEN` and `YNAB_TEST_PLAN_ID` are set.
2. Create a transaction, update it, clear it, delete it; verify with delta pulls. Keep total requests under 15.
3. A `workflow_dispatch`-only workflow runs it with repository secrets. Never on pull requests.
4. Document in README "Running tests".

## Done when

- [ ] Runs locally against a test plan (the human runs it) and leaves no transactions behind.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
