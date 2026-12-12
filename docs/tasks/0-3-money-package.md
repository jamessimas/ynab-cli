# Task 0.3: money package

Phase 0: Scaffolding · Depends on: 0.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

Parse and format YNAB milliunit amounts.

## Scope

Packages and files: `internal/money`

## Steps

1. `type Milli int64`.
2. `Format(m Milli) string`: two decimals, thousands separators, leading `-` for negatives (e.g. `-1,234.50`). Milliunits beyond cents are rounded half away from zero.
3. `Parse(s string) (Milli, error)`: accepts `12`, `12.3`, `12.34`, `1,234.56`, `-5`, leading `+`. Rejects empty, letters, more than 3 decimals, multiple dots.
4. `SplitFlow(m Milli) (outflow, inflow Milli)` and `FromFlow(outflow, inflow Milli) Milli` for the two register columns (outflow is stored as negative).

## Done when

- [ ] Table-driven tests with testify cover every case above including rounding and zero.
- [ ] 100% statement coverage for the package.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
