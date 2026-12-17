package ynab

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// Flag is a flag color for a transaction write. A nil *Flag leaves the flag
// unchanged; a pointer to FlagNone sends an explicit null, which clears it.
type Flag string

// FlagNone clears a transaction's flag.
const FlagNone Flag = ""

// MarshalJSON writes FlagNone as null and any other value as a string.
func (f Flag) MarshalJSON() ([]byte, error) {
	if f == FlagNone {
		return []byte("null"), nil
	}
	return json.Marshal(string(f))
}

// SaveTransaction is the body of one transaction write. Nil fields are not
// sent, so an update carries only the fields that changed. To create a new
// payee, set PayeeName instead of PayeeID. Subtransactions make a split and
// are only honored on create.
type SaveTransaction struct {
	AccountID       *string              `json:"account_id,omitempty"`
	Date            *string              `json:"date,omitempty"`
	Amount          *int64               `json:"amount,omitempty"`
	PayeeID         *string              `json:"payee_id,omitempty"`
	PayeeName       *string              `json:"payee_name,omitempty"`
	CategoryID      *string              `json:"category_id,omitempty"`
	Memo            *string              `json:"memo,omitempty"`
	Cleared         *string              `json:"cleared,omitempty"`
	Approved        *bool                `json:"approved,omitempty"`
	FlagColor       *Flag                `json:"flag_color,omitempty"`
	SubTransactions []SaveSubTransaction `json:"subtransactions,omitempty"`
}

// SaveTransactionWithID is one entry of a bulk update.
type SaveTransactionWithID struct {
	ID string `json:"id"`
	SaveTransaction
}

// SaveSubTransaction is one line of a new split. Amount is required.
type SaveSubTransaction struct {
	Amount     int64   `json:"amount"`
	PayeeID    *string `json:"payee_id,omitempty"`
	PayeeName  *string `json:"payee_name,omitempty"`
	CategoryID *string `json:"category_id,omitempty"`
	Memo       *string `json:"memo,omitempty"`
}

// saveTransactionsResponse is the data of a POST or PATCH to /transactions.
type saveTransactionsResponse struct {
	Transactions    []Transaction `json:"transactions"`
	ServerKnowledge int64         `json:"server_knowledge"`
}

// CreateTransactions creates txns (POST /plans/{id}/transactions) and returns
// the saved transactions and the server knowledge after the write.
func (c *Client) CreateTransactions(ctx context.Context, planID string, txns []SaveTransaction) ([]Transaction, int64, error) {
	return c.saveTransactions(ctx, http.MethodPost, planID, txns)
}

// UpdateTransactions updates txns by ID (PATCH /plans/{id}/transactions) and
// returns the saved transactions and the server knowledge after the write.
func (c *Client) UpdateTransactions(ctx context.Context, planID string, txns []SaveTransactionWithID) ([]Transaction, int64, error) {
	return c.saveTransactions(ctx, http.MethodPatch, planID, txns)
}

func (c *Client) saveTransactions(ctx context.Context, method, planID string, txns any) ([]Transaction, int64, error) {
	body := struct {
		Transactions any `json:"transactions"`
	}{txns}
	var out saveTransactionsResponse
	if err := c.do(ctx, method, transactionsPath(planID), body, &out); err != nil {
		return nil, 0, err
	}
	return out.Transactions, out.ServerKnowledge, nil
}

// DeleteTransaction deletes one transaction
// (DELETE /plans/{id}/transactions/{tid}).
func (c *Client) DeleteTransaction(ctx context.Context, planID, id string) error {
	return c.do(ctx, http.MethodDelete, transactionsPath(planID)+"/"+url.PathEscape(id), nil, nil)
}

func transactionsPath(planID string) string {
	return "/plans/" + url.PathEscape(planID) + "/transactions"
}
