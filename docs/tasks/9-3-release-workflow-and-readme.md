# Task 9.3: Release workflow and README

Phase 9: Integration and release · Depends on: 9.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Ship binaries and document usage.

## Scope

Packages and files: `.github/workflows/release.yml`, `README.md`

## Steps

1. On `v*` tags: `go build` with `-trimpath -ldflags "-s -w -X main.version=<tag>"` for linux and windows on amd64 and arm64; `.exe` suffix on Windows; SHA-256 checksums file; upload to the GitHub release.
2. README: install, config file setup (path per OS, example, `chmod 600`), key reference table, screenshots placeholder, "Running tests".

## Done when

- [ ] A test tag on a fork produces 4 binaries and a checksums file.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
