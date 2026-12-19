# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

`ynab-cli` is a keyboard-driven terminal client for YNAB (Go, Bubble Tea v2). It is being built task by
task from a written plan:

- `docs/tasks/DESIGN.md`: the agreed design (dependencies, package layout, API facts, sync model, keys).
  Read it before any change. The human reviewer (James) decides open questions.
- `docs/tasks/README.md`: the 33 tasks, their dependencies and parallel waves. Each `docs/tasks/<n>-<m>-*.md`
  file is one task = one PR, with a "Done when" checklist. Branches are named `task-<n>-<m>-<slug>`.

Check the git log to see which tasks are already merged; many packages in DESIGN.md do not exist yet.

## Commands

These match CI (`.github/workflows/ci.yml`, Linux only):

```sh
gofmt -l .                                              # must print nothing
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
go test -tags integration ./test/integration/...        # end-to-end tests against a fake YNAB server
```

Single test: `go test ./internal/money -run '^TestParse$' -v`.
UI golden files are rewritten with `go test ./... -update` (once UI packages exist).

## Architecture rules (from DESIGN.md)

- Layering: `ynab` knows HTTP and JSON only; `store` knows data only; `ui` never imports `ynab`.
  `cmd/ynab-cli/main.go` does the wiring (`run(args, stdout, stderr) int` is the testable entry point).
- Amounts are `int64` milliunits (`money.Milli`, 1.00 = 1000) everywhere. Only `internal/money` parses or formats them.
- Every network call runs in a `tea.Cmd` and returns a message; the UI never blocks. The register renders only visible rows.
- Sync: edits append ops to a staged log (saved in the state dir after each change); the UI shows store + log overlay.
  `r` squashes the log into at most one POST, one PATCH and N DELETEs, pushes, then pulls deltas
  (`last_knowledge_of_server`). Push before pull so staged edits win.
- Files: config `$XDG_CONFIG_HOME/ynab-cli/init.json`, state `$XDG_STATE_HOME/ynab-cli/`, cache
  `$XDG_CACHE_HOME/ynab-cli/`, all resolved by `internal/paths` (XDG on every OS; never `os.UserConfigDir`).
  App-written files go through `state.WriteFileAtomic`.
- The API token must never leak: `config.Config` and `ynab.Client` redact it in `String`/`GoString`, and tests
  assert it never appears in error strings. Keep that true for new types that hold it.
- YNAB API uses `/plans` (not `/budgets`); say "plan", not "budget". 200 requests/hour; no retries in v1.

## Rules for every change

- Dependencies are limited to Bubble Tea v2, Lip Gloss v2, Bubbles v2 (`charm.land/...` import paths, v2 APIs)
  and testify. Anything else needs approval. Dev tools run via `go run`, not as module deps.
- Touch only the packages the task names; call out any small change elsewhere in the PR.
- Tests: table-driven with testify (`require` for fatal checks); the `ynab` client uses `httptest.Server` with
  fixtures in `testdata/`; UI models are tested by sending key messages to `Update` and comparing `View` to
  golden files (no teatest).
- Keep a PR under about 400 changed lines (excluding fixtures and goldens). PR description: what changed, how it
  was tested, what is left. Brief.
- Target is Linux (macOS works for development but is not tested in CI).
