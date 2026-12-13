// Package ynab is a thin HTTP client for the YNAB API. It knows HTTP and JSON
// only.
//
// Errors never include the access token.
package ynab

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the YNAB API root.
const DefaultBaseURL = "https://api.ynab.com/v1"

// defaultTimeout bounds a whole request when no *http.Client is supplied.
const defaultTimeout = 30 * time.Second

// maxErrorBody caps how much of a failed response is read.
const maxErrorBody = 64 << 10

// ErrRateLimited matches (via errors.Is) an *APIError for HTTP 429.
var ErrRateLimited = errors.New("ynab: rate limited")

// APIError is a non-2xx response from the API.
type APIError struct {
	Status int    // HTTP status code
	ID     string // YNAB error id, e.g. "404.2"
	Name   string // YNAB error name, e.g. "resource_not_found"
	Detail string // human-readable detail
}

func (e *APIError) Error() string {
	msg := fmt.Sprintf("ynab: HTTP %d", e.Status)
	if e.Name != "" {
		msg += " " + e.Name
	}
	if e.Detail != "" {
		msg += ": " + e.Detail
	}
	return msg
}

// Unwrap returns ErrRateLimited for a 429 so errors.Is works.
func (e *APIError) Unwrap() error {
	if e.Status == http.StatusTooManyRequests {
		return ErrRateLimited
	}
	return nil
}

// Client calls the YNAB API. It is safe for concurrent use.
type Client struct {
	token   string
	baseURL string
	http    *http.Client

	mu        sync.Mutex
	rateUsed  int
	rateLimit int
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL overrides the API root (default DefaultBaseURL).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") }
}

// WithHTTPClient sets the *http.Client used for requests.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.http = hc }
}

// New returns a Client that authenticates with token.
func New(token string, opts ...Option) *Client {
	c := &Client{
		token:   token,
		baseURL: DefaultBaseURL,
		http:    &http.Client{Timeout: defaultTimeout},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// String hides the token so a Client is safe to print.
func (c *Client) String() string {
	return fmt.Sprintf("ynab.Client{baseURL: %q, token: <redacted>}", c.baseURL)
}

// GoString hides the token from %#v as well.
func (c *Client) GoString() string { return c.String() }

// RateLimit returns the last X-Rate-Limit header seen ("used/limit").
// Both are zero until a response carries the header.
func (c *Client) RateLimit() (used, limit int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.rateUsed, c.rateLimit
}

// do sends a request to path (relative to the base URL). A non-nil body is
// sent as JSON. On success the response's "data" member is decoded into out,
// if out is non-nil.
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("ynab: encode %s %s request: %w", method, path, err)
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return fmt.Errorf("ynab: build %s %s request: %w", method, path, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("ynab: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	c.recordRateLimit(resp.Header.Get("X-Rate-Limit"))

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return decodeError(resp)
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	envelope := struct {
		Data any `json:"data"`
	}{Data: out}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return fmt.Errorf("ynab: decode %s %s response: %w", method, path, err)
	}
	return nil
}

// decodeError builds an *APIError from a failed response. A body that is not
// YNAB's error shape still yields an APIError with the HTTP status.
func decodeError(resp *http.Response) error {
	apiErr := &APIError{Status: resp.StatusCode}
	var envelope struct {
		Error struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Detail string `json:"detail"`
		} `json:"error"`
	}
	data, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
	if json.Unmarshal(data, &envelope) == nil {
		apiErr.ID = envelope.Error.ID
		apiErr.Name = envelope.Error.Name
		apiErr.Detail = envelope.Error.Detail
	}
	if apiErr.Detail == "" {
		apiErr.Detail = http.StatusText(resp.StatusCode)
	}
	return apiErr
}

// recordRateLimit stores a "used/limit" header value. Malformed values are
// ignored.
func (c *Client) recordRateLimit(h string) {
	usedStr, limitStr, ok := strings.Cut(strings.TrimSpace(h), "/")
	if !ok {
		return
	}

	used, err := strconv.Atoi(usedStr)
	if err != nil {
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		return
	}

	c.mu.Lock()
	c.rateUsed, c.rateLimit = used, limit
	c.mu.Unlock()
}
