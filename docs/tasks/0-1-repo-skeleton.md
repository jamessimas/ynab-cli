# Task 0.1: Repo skeleton

Phase 0: Scaffolding · Depends on: none

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Create a buildable module with a minimal entry point.

## Scope

Packages and files: `go.mod`, `cmd/ynab-cli`, `README.md`, `.gitignore`

## Steps

1. `go mod init github.com/jamessimas/ynab-cli`; pin the latest stable Go in `go.mod`.
2. `cmd/ynab-cli/main.go`: `--version` prints a version set via `-ldflags "-X main.version=..."` (default `dev`). Without flags, print a short usage and exit 0 for now.
3. Use only the stdlib `flag` package.
4. README.md: one-paragraph description, install from source (`go install`), and an empty "Running tests" section with `go test ./...`.
5. `.gitignore` for Go binaries and `dist/`. Keep the existing MIT LICENSE.

## Done when

- [ ] `go build ./...` and `go vet ./...` pass.
- [ ] A test in `cmd/ynab-cli` checks `--version` output (run `main` logic via a `run(args, stdout) int` function).
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
