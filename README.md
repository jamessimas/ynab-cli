# ynab-cli

A fast, keyboard-driven terminal client for [YNAB](https://www.ynab.com/). It keeps your plan cached
locally, lets you create, edit and delete transactions with Vim-style keys, stages your changes and
syncs them with the YNAB API when you are ready. Runs on Linux.

## Install from source

Requires the Go version named in `go.mod`.

```sh
go install github.com/jamessimas/ynab-cli/cmd/ynab-cli@latest
```

## Running tests

```sh
go test ./...
```

UI views are compared to golden files under `testdata/`. After an intended UI change, rewrite them with:

```sh
go test ./internal/ui/... -update
```
