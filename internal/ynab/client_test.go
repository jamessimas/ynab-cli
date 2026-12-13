package ynab

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "s3cret-token-value"

type plansResp struct {
	Plans []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"plans"`
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return b
}

// serve starts a server that replies with status, body and optional
// X-Rate-Limit header, and returns a Client pointed at it.
func serve(t *testing.T, status int, body []byte, rateLimit string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rateLimit != "" {
			w.Header().Set("X-Rate-Limit", rateLimit)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return New(secret, WithBaseURL(srv.URL+"/"), WithHTTPClient(srv.Client()))
}

func TestDoSuccess(t *testing.T) {
	var got *http.Request
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("X-Rate-Limit", "36/200")
		_, _ = w.Write(fixture(t, "plans.json"))
	}))
	defer srv.Close()
	c := New(secret, WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))

	var out plansResp
	err := c.do(context.Background(), http.MethodPost, "/plans", map[string]string{"k": "v"}, &out)
	require.NoError(t, err)

	require.Len(t, out.Plans, 1)
	assert.Equal(t, "plan-1", out.Plans[0].ID)
	assert.Equal(t, "Household", out.Plans[0].Name)

	assert.Equal(t, http.MethodPost, got.Method)
	assert.Equal(t, "/plans", got.URL.Path)
	assert.Equal(t, "Bearer "+secret, got.Header.Get("Authorization"))
	assert.Equal(t, "application/json", got.Header.Get("Accept"))
	assert.Equal(t, "application/json", got.Header.Get("Content-Type"))
	assert.JSONEq(t, `{"k":"v"}`, string(gotBody))

	used, limit := c.RateLimit()
	assert.Equal(t, 36, used)
	assert.Equal(t, 200, limit)
}

func TestDoNoBodyNoOut(t *testing.T) {
	var contentType string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	defer srv.Close()
	c := New(secret, WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))

	require.NoError(t, c.do(context.Background(), http.MethodDelete, "/x", nil, nil))
	assert.Empty(t, contentType)
}

func TestDoAPIErrors(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		body        []byte
		want        APIError
		rateLimited bool
	}{
		{
			name:   "401",
			status: http.StatusUnauthorized,
			body:   fixture(t, "error_401.json"),
			want:   APIError{Status: 401, ID: "401", Name: "unauthorized", Detail: "Unauthorized"},
		},
		{
			name:   "404",
			status: http.StatusNotFound,
			body:   fixture(t, "error_404.json"),
			want:   APIError{Status: 404, ID: "404.2", Name: "resource_not_found", Detail: "Resource not found"},
		},
		{
			name:        "429",
			status:      http.StatusTooManyRequests,
			body:        fixture(t, "error_429.json"),
			want:        APIError{Status: 429, ID: "429", Name: "too_many_requests", Detail: "Too many requests"},
			rateLimited: true,
		},
		{
			name:   "non-JSON error body",
			status: http.StatusBadGateway,
			body:   []byte("<html>bad gateway</html>"),
			want:   APIError{Status: 502, Detail: "Bad Gateway"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := serve(t, tc.status, tc.body, "")
			err := c.do(context.Background(), http.MethodGet, "/plans", nil, &plansResp{})
			require.Error(t, err)

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tc.want, *apiErr)
			assert.Equal(t, tc.rateLimited, errors.Is(err, ErrRateLimited))
		})
	}
}

func TestDoMalformedJSON(t *testing.T) {
	c := serve(t, http.StatusOK, []byte(`{"data":{"plans":[`), "")
	err := c.do(context.Background(), http.MethodGet, "/plans", nil, &plansResp{})
	require.Error(t, err)
	var apiErr *APIError
	assert.False(t, errors.As(err, &apiErr))
	assert.Contains(t, err.Error(), "decode")
}

func TestDoContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	c := New(secret, WithBaseURL(srv.URL), WithHTTPClient(srv.Client()))

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(20*time.Millisecond, cancel)
	err := c.do(ctx, http.MethodGet, "/plans", nil, &plansResp{})
	require.Error(t, err)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestRateLimitHeader(t *testing.T) {
	cases := []struct {
		header          string
		wantUsed, wantL int
	}{
		{"", 0, 0},
		{"12/200", 12, 200},
		{" 5/200 ", 5, 200},
		{"garbage", 0, 0},
		{"a/200", 0, 0},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%q", tc.header), func(t *testing.T) {
			c := serve(t, http.StatusOK, []byte(`{"data":{}}`), tc.header)
			require.NoError(t, c.do(context.Background(), http.MethodGet, "/", nil, nil))
			used, limit := c.RateLimit()
			assert.Equal(t, tc.wantUsed, used)
			assert.Equal(t, tc.wantL, limit)
		})
	}
}

func TestRateLimitRecordedOnError(t *testing.T) {
	c := serve(t, http.StatusTooManyRequests, fixture(t, "error_429.json"), "200/200")
	require.Error(t, c.do(context.Background(), http.MethodGet, "/plans", nil, nil))
	used, limit := c.RateLimit()
	assert.Equal(t, 200, used)
	assert.Equal(t, 200, limit)
}

func TestTokenNeverInErrors(t *testing.T) {
	var errs []error

	for _, status := range []int{401, 404, 429, 500} {
		c := serve(t, status, []byte(`{"error":{"id":"x","name":"y","detail":"z"}}`), "")
		errs = append(errs, c.do(context.Background(), http.MethodGet, "/plans", nil, nil))
	}

	c := serve(t, http.StatusOK, []byte(`not json`), "")
	errs = append(errs, c.do(context.Background(), http.MethodGet, "/plans", nil, &plansResp{}))

	// Encode failure.
	errs = append(errs, c.do(context.Background(), http.MethodPost, "/plans", make(chan int), nil))

	// Transport failure: nothing listening.
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	c = New(secret, WithBaseURL(dead.URL))
	errs = append(errs, c.do(context.Background(), http.MethodGet, "/plans", nil, nil))

	// Cancelled context.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	errs = append(errs, c.do(ctx, http.MethodGet, "/plans", nil, nil))

	for _, err := range errs {
		require.Error(t, err)
		assert.NotContains(t, err.Error(), secret)
		assert.NotContains(t, fmt.Sprintf("%+v %#v", err, err), secret)
	}
	assert.NotContains(t, fmt.Sprintf("%v %+v %#v", c, c, c), secret)
}

func TestNewDefaults(t *testing.T) {
	c := New(secret)
	assert.Equal(t, DefaultBaseURL, c.baseURL)
	require.NotNil(t, c.http)
	assert.Equal(t, defaultTimeout, c.http.Timeout)
}
