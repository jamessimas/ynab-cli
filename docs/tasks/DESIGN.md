# ynab-cli design reference

Agents read this file before every task. It is the condensed, agreed design. Source of truth for
questions: the human reviewer (James).

- Repo: `github.com/jamessimas/ynab-cli` (module path), MIT license already present.
- Target: Linux only (it should also run on macOS for development, but macOS is not tested in CI). Go version pinned in `go.mod` (latest stable).
- v1 goal: create, read, update, delete transactions fast. Plan view is read-only.

## Dependencies (only these)

| Module | Use |
| --- | --- |
| `charm.land/bubbletea/v2` | Event loop, input, async commands |
| `charm.land/lipgloss/v2` | Styling and layout |
| `charm.land/bubbles/v2` | `textinput`, `key`, `help` |
| `github.com/stretchr/testify` | Test assertions (`assert`, `require`) |

Bubble Tea v2 (stable Feb 2026) uses `charm.land/...` import paths. Use v2 APIs, not v1 examples.
Everything else is the standard library. Adding any other module requires approval. Dev tools
(e.g. `staticcheck`) run via `go run` in CI and are not module dependencies.

## Package layout

```
cmd/ynab-cli/main.go     wiring: load config, open store, start UI
internal/
  paths/      config, cache and state dirs per OS
  config/     load and validate init.json, permission check
  state/      last plan and account, staged edits on disk
  money/      milliunits parse and format
  ynab/       thin HTTP client: types, GETs with deltas, transaction writes
  store/      in-memory plan data, indexes, balances, delta merge, cache file
  stage/      staged edit log, overlay view, undo
  sync/       push staged edits, then pull deltas
  fuzzy/      subsequence matcher for pickers
  ui/         root model, keymap, status bar, help
    register/   transaction grid and inline editing
    accounts/   accounts pane
    plan/       read-only month view
    picker/     fuzzy payee and category picker
    reconcile/  reconcile prompt
test/integration/  end-to-end tests against a fake YNAB server (build tag `integration`)
.github/workflows/ ci.yml, release.yml
```

Rules:
- `ynab` knows HTTP and JSON only. `store` knows data only. `ui` never imports `ynab`.
- Amounts are `int64` milliunits everywhere (1.00 = 1000). Only `money` formats or parses them.
- Every network call runs in a `tea.Cmd` and returns a message. The UI never blocks.
- The register renders only visible rows.

## YNAB API

Base `https://api.ynab.com/v1`. Paths use `/plans` (formerly `/budgets`). Auth: `Authorization: Bearer <token>`.
Rate limit: 200 requests per hour; HTTP 429 when exceeded.

| Purpose | Request |
| --- | --- |
| List plans | `GET /plans` |
| Full load and delta pull | `GET /plans/{id}?last_knowledge_of_server=N` (omit N for full) |
| Create transactions (incl. splits) | `POST /plans/{id}/transactions` with `{"transactions":[...]}` |
| Update transactions | `PATCH /plans/{id}/transactions` with `{"transactions":[...]}` |
| Delete one transaction | `DELETE /plans/{id}/transactions/{tid}` |

API facts that constrain the UI:
- Subtransactions of an existing split cannot be updated. A split's date and amount cannot change.
  v1: on existing splits only Flag, Memo, Cleared, Approved are editable.
- Future-dated transactions cannot be created (they are scheduled transactions).
- `cleared`: `cleared` | `uncleared` | `reconciled`.
- `flag_color`: `red` `orange` `yellow` `green` `blue` `purple` or null.
- Delta responses include changed entities only; entities with `deleted: true` must be removed.
- Transfers: payees with `transfer_account_id` set ("Transfer : <account>"). They appear in the payee picker.

The OpenAPI spec: https://github.com/ynab/ynab-sdk-js/blob/main/open_api_spec.yaml

## Files

| File | Path | Written by |
| --- | --- | --- |
| Config | `$XDG_CONFIG_HOME/ynab-cli/init.json` (default `~/.config`) | User |
| State | `$XDG_STATE_HOME/ynab-cli/` (default `~/.local/state`) | App |
| Cache | `$XDG_CACHE_HOME/ynab-cli/` (default `~/.cache`) | App |

Paths follow the XDG Base Directory spec on every OS; do not use `os.UserConfigDir`.

`init.json`:

```json
{
  "token": "your-personal-access-token",
  "plan": "last-used",
  "date_format": "2006-01-02"
}
```

- `token` required. `plan` is `last-used` (default) or a plan id. `date_format` is a Go layout, default `2006-01-02`.
- Unknown keys are an error.
- Warn if the file mode allows group or other access; suggest `chmod 600`.
- All app-written files are written atomically (temp file in same dir, then rename).

## Sync model

- Store holds the whole plan in memory; saved to `<cache>/<plan id>.json` with `server_knowledge`.
- Startup renders from cache, then pulls deltas in the background. No cache: one full load.
- Every edit appends an op (create, update with changed fields only, delete) to the staged log.
  The UI shows the store with the log applied (overlay).
- The log is saved to the state dir after each change.
- `r` squashes the log into at most one POST, one PATCH and N DELETEs, sends them, then pulls deltas.
  Successful ops leave the log; failed ops stay staged and the error shows in the status bar.
- Push happens before pull, so a staged edit wins over a remote change to the same row.

## Screens and keys

Register columns: Flag, Date, Payee, Category, Memo, Outflow, Inflow, Cleared.
Cleared is shown as `✓`; uncleared as `·`; reconciled as a distinct marker (e.g. `R`). Staged rows show a marker.

```
┌ Accounts ────────┐┌ Checking ─────────────────────────────────────────────────────────────┐
│ All accounts     ││ ⚑  Date        Payee         Category     Memo    Outflow  Inflow  C │
│ > Checking       ││ ●  2026-12-11  Grocer        Groceries            54.20           · │
│   Savings        ││    2026-12-10  Employer      Ready to…                   2500.00  ✓ │
│   Visa           ││ ▸  2026-12-09  Costco        (split)             180.00           ✓ │
└──────────────────┘└─────────────────────────────────────────────────────────────────────┘
 1 Transactions  2 Plan │ Cleared 4,210.33  Uncleared -54.20 │ 3 staged │ synced 12:44
```

Startup opens the last opened account. Screens: Transactions (`1`), Plan (`2`, read-only month view of
category groups with Assigned, Activity, Available; groups collapse), Reconcile prompt (`E`), Help (`?`).

| Key | Where | Action |
| --- | --- | --- |
| `h` `j` `k` `l` | Register | Move the cell cursor |
| `j` `k` | Plan | Scroll the month in view |
| `h` `l` | Plan | Previous or next month |
| `tab` | Transactions | Switch between accounts pane and register |
| `g` `G` | Lists | Top or bottom |
| `ctrl-d` `ctrl-u` | Lists | Half page down or up |
| `i` or `enter` | Register cell | Edit the cell. In edit: `enter` saves and leaves, `esc` discards and leaves (no confirm), `tab` saves and moves to the next cell |
| `a` | Register | Add a transaction (new row at top, cursor on Date) |
| `c` | Register | Toggle cleared |
| `f` | Register | Flag menu: `0` clears, `1`-`6` pick a color, `esc` closes |
| `A` | Register | Approve |
| `d` | Register | Delete, after a confirm |
| `v` | Register | Multi-select rows; then `c`, `A`, `f`, `d` act on all |
| `enter` | Split row | Expand or collapse child rows |
| `s` | Register | Split the current (new) transaction |
| `/` | Lists | Filter by text |
| `o` | Register | Show only outstanding rows (uncleared or unapproved) |
| `u` | Anywhere | Undo last staged change |
| `U` | Anywhere | Undo all staged changes, after a confirm |
| `r` | Anywhere | Push staged changes, then pull deltas |
| `E` | Register | Reconcile the account |
| `1` `2` | Anywhere | Transactions or Plan |
| `P` | Anywhere | Switch plan: picker, `esc` cancels. Choosing clears all app state (staged log after a confirm, account, screens) |
| `?` | Anywhere | Help |
| `Q` | Anywhere | Quit; warns if changes are still staged |

Editing rules:
- Payee and Category cells open a fuzzy picker over cached lists. A new payee name is created on push.
- Outflow and Inflow are exclusive: typing in one clears the other.

Reconcile (`E`): user types statement balance. If it equals the cleared balance, stage all cleared rows
in the account as `reconciled`. Otherwise show the difference; user can go back, or stage a balance
adjustment transaction for the difference.

## Testing

- Unit tests per package, table-driven, using `testify` (`require` for fatal checks).
- `ynab` client tested with `httptest.Server` and JSON fixtures under `testdata/`.
- UI models tested by sending key messages to `Update` and comparing `View` to golden files
  (`go test ./... -update` rewrites goldens). No teatest.
- Integration tests: `go test -tags integration ./test/integration/...` against a stateful fake server.
- Live smoke test only when `YNAB_TEST_TOKEN` is set; never on pull requests in CI.
- How to run tests is documented in README.md under the heading "Running tests".

## Rules for every task

- Read this file and your task file first. Touch only the packages your task names, unless a tiny
  change elsewhere is required; call it out in the PR.
- Add tests for everything added. `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- Target under about 400 changed lines (excluding fixtures and goldens).
- No new dependencies beyond those listed above.
- PR description: what changed, how it was tested, anything left for later. Be brief, not verbose.
