package ynab

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeRequest is what writeServer saw.
type writeRequest struct {
	Method string
	Path   string // escaped
	Body   string
}

// writeServer replies with status and fixture and records the last request.
func writeServer(t *testing.T, status int, fixtureName string) (*Client, *writeRequest) {
	t.Helper()
	body := fixture(t, fixtureName)
	got := &writeRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		*got = writeRequest{Method: r.Method, Path: r.URL.EscapedPath(), Body: string(b)}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return New(secret, WithBaseURL(srv.URL), WithHTTPClient(srv.Client())), got
}

func TestFlagMarshal(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want string
	}{
		{name: "color", in: Flag("red"), want: `"red"`},
		{name: "none is null", in: FlagNone, want: `null`},
		{name: "nil pointer omitted", in: SaveTransaction{}, want: `{}`},
		{name: "pointer to none is null", in: SaveTransaction{FlagColor: new(FlagNone)}, want: `{"flag_color":null}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(tt.in)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(b))
		})
	}
}

func TestUpdateTransactionsBody(t *testing.T) {
	tests := []struct {
		name string
		in   []SaveTransactionWithID
		want string
	}{
		{
			name: "cleared toggle",
			in:   []SaveTransactionWithID{{ID: "txn-1", SaveTransaction: SaveTransaction{Cleared: new(ClearedCleared)}}},
			want: `{"transactions":[{"id":"txn-1","cleared":"cleared"}]}`,
		},
		{
			name: "flag clear",
			in:   []SaveTransactionWithID{{ID: "txn-1", SaveTransaction: SaveTransaction{FlagColor: new(FlagNone)}}},
			want: `{"transactions":[{"id":"txn-1","flag_color":null}]}`,
		},
		{
			name: "flag set, memo cleared, approved false",
			in: []SaveTransactionWithID{{ID: "txn-1", SaveTransaction: SaveTransaction{
				FlagColor: new(Flag("blue")), Memo: new(""), Approved: new(false),
			}}},
			want: `{"transactions":[{"id":"txn-1","flag_color":"blue","memo":"","approved":false}]}`,
		},
		{
			name: "bulk",
			in: []SaveTransactionWithID{
				{ID: "txn-1", SaveTransaction: SaveTransaction{Approved: new(true)}},
				{ID: "txn-2", SaveTransaction: SaveTransaction{Amount: new(int64(-1500))}},
			},
			want: `{"transactions":[{"id":"txn-1","approved":true},{"id":"txn-2","amount":-1500}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := writeServer(t, http.StatusOK, "transactions_save.json")

			txns, knowledge, err := c.UpdateTransactions(context.Background(), "plan-1", tt.in)
			require.NoError(t, err)

			assert.Equal(t, http.MethodPatch, got.Method)
			assert.Equal(t, "/plans/plan-1/transactions", got.Path)
			assert.JSONEq(t, tt.want, got.Body)
			assert.Equal(t, int64(205), knowledge)
			require.Len(t, txns, 1)
		})
	}
}

func TestCreateTransactionsBody(t *testing.T) {
	tests := []struct {
		name string
		in   []SaveTransaction
		want string
	}{
		{
			name: "new split",
			in: []SaveTransaction{{
				AccountID: new("acct-checking"),
				Date:      new("2026-12-09"),
				Amount:    new(int64(-180000)),
				PayeeID:   new("payee-costco"),
				Cleared:   new(ClearedCleared),
				Approved:  new(true),
				SubTransactions: []SaveSubTransaction{
					{Amount: -120000, CategoryID: new("cat-groceries"), Memo: new("food")},
					{Amount: -60000, CategoryID: new("cat-household")},
				},
			}},
			want: `{"transactions":[{
				"account_id":"acct-checking","date":"2026-12-09","amount":-180000,
				"payee_id":"payee-costco","cleared":"cleared","approved":true,
				"subtransactions":[
					{"amount":-120000,"category_id":"cat-groceries","memo":"food"},
					{"amount":-60000,"category_id":"cat-household"}
				]}]}`,
		},
		{
			name: "new payee by name",
			in: []SaveTransaction{{
				AccountID:  new("acct-checking"),
				Date:       new("2026-12-11"),
				Amount:     new(int64(-54200)),
				PayeeName:  new("Corner Bakery"),
				CategoryID: new("cat-groceries"),
			}},
			want: `{"transactions":[{
				"account_id":"acct-checking","date":"2026-12-11","amount":-54200,
				"payee_name":"Corner Bakery","category_id":"cat-groceries"}]}`,
		},
		{
			name: "zero amount is sent",
			in:   []SaveTransaction{{AccountID: new("acct-checking"), Date: new("2026-12-11"), Amount: new(int64(0))}},
			want: `{"transactions":[{"account_id":"acct-checking","date":"2026-12-11","amount":0}]}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := writeServer(t, http.StatusCreated, "transactions_save.json")

			_, _, err := c.CreateTransactions(context.Background(), "plan-1", tt.in)
			require.NoError(t, err)

			assert.Equal(t, http.MethodPost, got.Method)
			assert.Equal(t, "/plans/plan-1/transactions", got.Path)
			assert.JSONEq(t, tt.want, got.Body)
		})
	}
}

func TestCreateTransactionsResponse(t *testing.T) {
	c, _ := writeServer(t, http.StatusCreated, "transactions_save.json")

	txns, knowledge, err := c.CreateTransactions(context.Background(), "plan-1", []SaveTransaction{{}})
	require.NoError(t, err)

	assert.Equal(t, int64(205), knowledge)
	require.Len(t, txns, 1)
	assert.Equal(t, Transaction{
		ID:        "txn-new",
		Date:      "2026-12-09",
		Amount:    -180000,
		Cleared:   ClearedCleared,
		Approved:  true,
		AccountID: "acct-checking",
		PayeeID:   "payee-costco",
		SubTransactions: []SubTransaction{
			{ID: "sub-1", TransactionID: "txn-new", Amount: -120000, Memo: "food", CategoryID: "cat-groceries"},
			{ID: "sub-2", TransactionID: "txn-new", Amount: -60000, CategoryID: "cat-household"},
		},
	}, txns[0])
}

func TestDeleteTransaction(t *testing.T) {
	tests := []struct {
		name     string
		planID   string
		id       string
		wantPath string
	}{
		{name: "plain", planID: "plan-1", id: "txn-1", wantPath: "/plans/plan-1/transactions/txn-1"},
		{name: "ids are escaped", planID: "a/b", id: "c?d", wantPath: "/plans/a%2Fb/transactions/c%3Fd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, got := writeServer(t, http.StatusOK, "transaction_delete.json")

			require.NoError(t, c.DeleteTransaction(context.Background(), tt.planID, tt.id))

			assert.Equal(t, http.MethodDelete, got.Method)
			assert.Equal(t, tt.wantPath, got.Path)
			assert.Empty(t, got.Body)
		})
	}
}

func TestTransactionWriteErrors(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(*Client) error{
		"create": func(c *Client) error {
			_, _, err := c.CreateTransactions(ctx, "plan-1", []SaveTransaction{{}})
			return err
		},
		"update": func(c *Client) error {
			_, _, err := c.UpdateTransactions(ctx, "plan-1", []SaveTransactionWithID{{ID: "txn-1"}})
			return err
		},
		"delete": func(c *Client) error { return c.DeleteTransaction(ctx, "plan-1", "txn-1") },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			c, _ := writeServer(t, http.StatusNotFound, "error_404.json")

			err := call(c)

			var apiErr *APIError
			require.True(t, errors.As(err, &apiErr), "got %v", err)
			assert.Equal(t, http.StatusNotFound, apiErr.Status)
			assert.NotContains(t, err.Error(), secret)
		})
	}
}
