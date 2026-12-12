# Task 0.2: CI workflow

Phase 0: Scaffolding · Depends on: 0.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Run format, vet, lint and tests on every push and pull request, on Linux and Windows.

## Scope

Packages and files: `.github/workflows/ci.yml`

## Steps

1. Matrix: `ubuntu-latest`, `windows-latest`. Use `actions/setup-go` with `go-version-file: go.mod` and module caching.
2. Steps: `gofmt -l .` must print nothing (Linux only); `go vet ./...`; `go run honnef.co/go/tools/cmd/staticcheck@<pinned version> ./...`; `go test ./...`; on Linux also `go test -race ./...`.
3. Add a job step for integration tests: `go test -tags integration ./test/integration/...` (it passes trivially until 9.1).
4. Pin action versions by major tag.

## Done when

- [ ] CI is green on a branch with the 0.1 skeleton.
- [ ] A deliberately misformatted file fails the gofmt step (verify locally, do not commit it).
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
