# Task 2.1: YNAB HTTP core

Phase 2: YNAB client · Depends on: 0.1

Read `DESIGN.md` first. It holds the agreed design, dependencies and rules for every task.

## Goal

A small HTTP client with auth, timeouts and error decoding.

## Scope

Packages and files: `internal/ynab`

## Steps

1. `type Client struct` with `New(token string, opts ...Option)`; options for base URL (default `https://api.ynab.com/v1`) and `*http.Client`.
2. Internal `do(ctx, method, path string, body, out any) error`: sets `Authorization: Bearer`, `Accept`, JSON content type; decodes `{"data": ...}` into `out`.
3. Errors: decode YNAB's `{"error":{"id","name","detail"}}` into `*APIError{Status, ID, Name, Detail}`. 429 returns `ErrRateLimited` (wrapped in APIError).
4. Record the `X-Rate-Limit` header (format `used/limit`) if present; expose `RateLimit() (used, limit int)`.
5. No retries in v1.

## Done when

- [ ] httptest tests for 200 decode, 401, 404, 429, malformed JSON, context cancel.
- [ ] A test asserts the token never appears in error strings.
- [ ] `gofmt -l .` prints nothing; `go vet ./...` and `go test ./...` pass.
- [ ] PR is under about 400 changed lines (excluding fixtures and goldens), with a brief description: what changed, how it was tested, what is left.
