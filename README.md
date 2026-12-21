# ynab-cli

A fast, keyboard-driven terminal client for [YNAB](https://www.ynab.com/). It keeps your plan cached
locally, lets you create, edit and delete transactions with Vim-style keys, stages your changes and
syncs them with the YNAB API when you are ready. Runs on Linux.

![Screenshot of the register](docs/screenshot.png) <!-- placeholder: screenshot to come -->

## Install

### From a release

Each [release](https://github.com/jamessimas/ynab-cli/releases) has static binaries for Linux on
amd64 and arm64, macOS on Apple silicon (arm64), and a `checksums.txt` file.

```sh
TAG=v1.0.0       # the release you want
OS=linux         # or darwin (arm64 only)
ARCH=amd64       # or arm64
curl -LO "https://github.com/jamessimas/ynab-cli/releases/download/$TAG/ynab-cli_${TAG}_${OS}_${ARCH}"
curl -LO "https://github.com/jamessimas/ynab-cli/releases/download/$TAG/checksums.txt"
sha256sum --check --ignore-missing checksums.txt   # macOS: shasum -a 256 --check --ignore-missing checksums.txt
install -m 755 "ynab-cli_${TAG}_${OS}_${ARCH}" ~/.local/bin/ynab-cli
```

### From source

Requires the Go version named in `go.mod`.

```sh
go install github.com/jamessimas/ynab-cli/cmd/ynab-cli@latest
```

## Configuration

Create a personal access token in YNAB under **Account Settings → Developer Settings**, then write it
to `$XDG_CONFIG_HOME/ynab-cli/init.json` (by default `~/.config/ynab-cli/init.json`):

```json
{
  "token": "your-personal-access-token",
  "plan": "last-used",
  "date_format": "2006-01-02"
}
```

| Key | Required | Meaning |
| --- | --- | --- |
| `token` | yes | Your YNAB personal access token. |
| `plan` | no | `last-used` (the default) or a plan id. With several plans and none used yet, ynab-cli asks. Press `P` to switch plans; with a plan id set here, the next start goes back to that plan. |
| `date_format` | no | How dates are shown and typed, as a [Go time layout](https://pkg.go.dev/time#pkg-constants). Default `2006-01-02`; for example `01/02/2006` for US style. |

Unknown keys are an error. The token gives full access to your YNAB data, so keep the file private:

```sh
chmod 600 ~/.config/ynab-cli/init.json
```

ynab-cli warns when the file allows group or other access. It keeps its cache in
`$XDG_CACHE_HOME/ynab-cli/` (default `~/.cache/ynab-cli/`), and its state, including changes not yet
pushed, in `$XDG_STATE_HOME/ynab-cli/` (default `~/.local/state/ynab-cli/`).

## Usage

```sh
ynab-cli            # start
ynab-cli --version  # print the version
```

Startup shows the cached plan at once and pulls changes from YNAB in the background. Every edit is
staged locally, and the status bar counts staged changes. Press `r` to push them, then pull. If a
push fails, the failed changes stay staged and the error shows in the status bar. YNAB allows 200
API requests an hour; the status bar shows how many you have used.

### Keys

| Key | Where | Action |
| --- | --- | --- |
| `h` `j` `k` `l` | Register | Move the cell cursor |
| `j` `k` | Plan | Move through the month |
| `h` `l` | Plan | Previous or next month |
| `tab` | Transactions | Switch between the accounts pane and the register |
| `g` `G` | Lists | Top or bottom |
| `ctrl-d` `ctrl-u` | Lists | Half page down or up |
| `i` or `enter` | Register cell | Edit the cell. While editing, `enter` saves, `esc` discards and `tab` saves and moves to the next cell |
| `a` | Register | Add a transaction |
| `c` | Register | Toggle cleared |
| `f` | Register | Cycle the flag color |
| `A` | Register | Approve |
| `d` | Register | Delete, after a confirm |
| `v` | Register | Select rows; then `c`, `A`, `f` and `d` act on all of them |
| `enter` | Split row | Expand or collapse its lines |
| `s` | Register | Split a new transaction, or add a line to its split |
| `/` | Register | Filter by text |
| `o` | Register | Show only outstanding rows (uncleared or unapproved) |
| `E` | Register | Reconcile the account |
| `enter` | Plan group | Collapse or expand the group |
| `u` | Anywhere | Undo the last staged change |
| `U` | Anywhere | Undo all staged changes, after a confirm |
| `r` | Anywhere | Push staged changes, then pull |
| `1` `2` | Anywhere | Transactions or Plan |
| `P` | Anywhere | Switch plan. This clears the app's state: staged changes (after a confirm), the selected account and screen positions |
| `?` | Anywhere | Help |
| `Q` | Anywhere | Quit; asks first if changes are still staged |

Payee and Category cells open a fuzzy picker. Typing a payee name that doesn't exist creates the
payee on push. Splits that already exist in YNAB can only have their flag, memo, cleared and approved
state changed; only new transactions can be split.

## Running tests

Unit tests:

```sh
go test ./...
```

UI views are compared to golden files under `testdata/`. After an intended UI change, rewrite them
with:

```sh
go test ./... -update
```

Integration tests run the whole app, driven by key presses, against a fake YNAB server:

```sh
go test -tags integration ./test/integration/...
```

Their golden files are rewritten with `go test -tags integration ./test/integration/... -update`.

### Live smoke test

`TestLiveSmoke` creates, updates, clears and deletes one transaction in a real YNAB plan, using
fewer than 15 API requests and leaving nothing behind. Use a throwaway plan with at least one open
account. It is skipped unless both variables are set:

```sh
YNAB_TEST_TOKEN=... YNAB_TEST_PLAN_ID=... \
  go test -tags integration -run '^TestLiveSmoke$' -count=1 -v ./test/integration/...
```

In GitHub, the **Live smoke test** workflow runs it on demand (Actions → Live smoke test → Run
workflow), using the `YNAB_TEST_TOKEN` and `YNAB_TEST_PLAN_ID` repository secrets. It never runs on
pull requests.

## Releasing

Push a `v*` tag. The release workflow runs the tests, builds Linux amd64 and arm64 and macOS arm64
binaries with the tag as the version, and uploads them with `checksums.txt` to the GitHub release for the tag.

## License

MIT; see [LICENSE](LICENSE).
