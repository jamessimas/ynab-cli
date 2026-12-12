# Task 1.1: paths package

Phase 1: Config and paths · Depends on: 0.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Resolve config, state and cache directories for Linux and Windows.

## Scope

Packages and files: `internal/paths`

## Steps

1. `ConfigFile() (string, error)`: `os.UserConfigDir()` + `ynab-cli/init.json`.
2. `StateDir() (string, error)`: Linux `$XDG_STATE_HOME/ynab-cli` or `~/.local/state/ynab-cli`; Windows `%LocalAppData%\ynab-cli\state`.
3. `CacheDir() (string, error)`: `os.UserCacheDir()` + `ynab-cli` (Windows: `%LocalAppData%\ynab-cli\cache`).
4. `EnsureDir(path)` creates with mode 0700.
5. Split OS logic with build tags or `runtime.GOOS` so tests can run each branch.

## Done when

- [ ] Tests use `t.Setenv` to set XDG vars and HOME/LocalAppData and assert paths.
- [ ] Tests pass on both CI OSes.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
