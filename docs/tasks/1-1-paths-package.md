# Task 1.1: paths package

Phase 1: Config and paths · Depends on: 0.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Resolve config, state and cache directories using the XDG Base Directory spec.

## Scope

Packages and files: `internal/paths`

## Steps

1. `ConfigFile() (string, error)`: `$XDG_CONFIG_HOME/ynab-cli/init.json`, default `~/.config/ynab-cli/init.json`.
2. `StateDir() (string, error)`: `$XDG_STATE_HOME/ynab-cli`, default `~/.local/state/ynab-cli`.
3. `CacheDir() (string, error)`: `$XDG_CACHE_HOME/ynab-cli`, default `~/.cache/ynab-cli`.
4. `EnsureDir(path)` creates with mode 0700.
5. Read the XDG variables directly (not `os.UserConfigDir`/`os.UserCacheDir`, which differ on macOS) so paths are the same on Linux and on a macOS dev machine. Relative XDG values are ignored, per the spec.

## Done when

- [ ] Tests use `t.Setenv` to set XDG vars and HOME and assert paths.
- [ ] Tests cover set, unset and relative XDG values.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
