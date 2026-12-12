# Task 5.2: Startup flow

Phase 5: TUI shell · Depends on: 5.1, 4.3, 1.2

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Wire config, cache, state and background sync into the UI.

## Scope

Packages and files: `internal/ui`, `cmd/ynab-cli`

## Steps

1. `main`: load config (show error screen on failure; print warnings in the status bar), load state, load cache.
2. Plan selection: config plan id, else state, else if one plan use it, else show a plan picker (simple list).
3. With cache: render immediately and start a background `Pull` command. Without cache: loading screen, full load, then render.
4. Sync results arrive as messages and update store, status bar and errors.
5. Load the staged log from the state dir on start.

## Done when

- [ ] Tests drive the root model with a fake sync: no config, no cache, cached start, pull error shown in status bar.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
