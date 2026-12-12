# Task 5.1: UI root model

Phase 5: TUI shell · Depends on: 0.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

The app frame: screens, keymap, status bar, help, quit.

## Scope

Packages and files: `internal/ui`

## Steps

1. Root `Model` implementing Bubble Tea v2 `Init/Update/View`. Child screens behind a small interface.
2. Keymap in one place using `bubbles/key`, matching DESIGN.md exactly. `1`/`2` switch screens, `?` toggles a help overlay built from the keymap, `Q` quits.
3. `Q` with staged changes shows a confirm ("N changes not pushed. Quit? y/n").
4. Status bar: screen tabs, balances slot, staged count, last sync time, error slot, rate-limit slot.
5. Use placeholder child screens for now. Styles in one `styles.go` with Lip Gloss.

## Done when

- [ ] Golden tests for the frame, help overlay and quit confirm at 100x30.
- [ ] Key tests: `1`, `2`, `?`, `Q` with and without staged changes.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
