# Task 1.2: config package

Phase 1: Config and paths · Depends on: 1.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Load and validate `init.json`.

## Scope

Packages and files: `internal/config`

## Steps

1. `type Config struct { Token, Plan, DateFormat string }` with JSON tags `token`, `plan`, `date_format`.
2. `Load(path string) (Config, []Warning, error)`. Decode with `DisallowUnknownFields`. Defaults: `plan` = `last-used`, `date_format` = `2006-01-02`.
3. Errors with a clear, user-facing message: file missing (include the expected path and an example), bad JSON (with line if possible), missing token, unknown key.
4. Linux only: if `mode & 0o077 != 0`, return a warning suggesting `chmod 600 <path>`. Skip on Windows.
5. Never log or print the token.

## Done when

- [ ] Tests for: valid file, missing file, bad JSON, missing token, unknown key, defaults applied, mode 0644 warning (Linux), mode 0600 no warning.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
