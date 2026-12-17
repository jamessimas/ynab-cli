package ynab

// Types mirror the YNAB OpenAPI spec, keeping only the fields the app uses.
// Amounts are int64 milliunits (1.00 = 1000). Dates are ISO "YYYY-MM-DD"
// strings; timestamps are RFC 3339 strings. Nullable strings decode to "".

// Cleared status values.
const (
	ClearedCleared    = "cleared"
	ClearedUncleared  = "uncleared"
	ClearedReconciled = "reconciled"
)

// PlanSummary is one entry of GET /plans.
type PlanSummary struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	LastModifiedOn string `json:"last_modified_on,omitempty"`
	FirstMonth     string `json:"first_month,omitempty"`
	LastMonth      string `json:"last_month,omitempty"`
}

// PlanDetail is the plan export from GET /plans/{id}. On a delta pull it
// holds only entities changed since the given server knowledge; entities with
// Deleted set must be removed.
//
// Transactions and subtransactions are flat lists, as in the API: a split's
// subtransactions are those whose TransactionID is the split's ID.
type PlanDetail struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	LastModifiedOn  string           `json:"last_modified_on,omitempty"`
	FirstMonth      string           `json:"first_month,omitempty"`
	LastMonth       string           `json:"last_month,omitempty"`
	Accounts        []Account        `json:"accounts"`
	Payees          []Payee          `json:"payees"`
	CategoryGroups  []CategoryGroup  `json:"category_groups"`
	Categories      []Category       `json:"categories"`
	Months          []Month          `json:"months"`
	Transactions    []Transaction    `json:"transactions"`
	SubTransactions []SubTransaction `json:"subtransactions"`
}

// Account is a plan account. Balances are milliunits.
type Account struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Type             string `json:"type"`
	OnBudget         bool   `json:"on_budget"`
	Closed           bool   `json:"closed"`
	Note             string `json:"note,omitempty"`
	Balance          int64  `json:"balance"`
	ClearedBalance   int64  `json:"cleared_balance"`
	UnclearedBalance int64  `json:"uncleared_balance"`
	TransferPayeeID  string `json:"transfer_payee_id,omitempty"`
	LastReconciledAt string `json:"last_reconciled_at,omitempty"`
	Deleted          bool   `json:"deleted"`
}

// Payee is a plan payee. TransferAccountID is set for "Transfer : <account>"
// payees.
type Payee struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	TransferAccountID string `json:"transfer_account_id,omitempty"`
	Deleted           bool   `json:"deleted"`
}

// CategoryGroup is a group of categories.
type CategoryGroup struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Hidden   bool   `json:"hidden"`
	Internal bool   `json:"internal"`
	Deleted  bool   `json:"deleted"`
}

// Category is a category. Budgeted (shown as Assigned), Activity and Balance
// (shown as Available) are for the month it belongs to; at the top level of
// the export that is the current month.
type Category struct {
	ID              string `json:"id"`
	CategoryGroupID string `json:"category_group_id"`
	Name            string `json:"name"`
	Hidden          bool   `json:"hidden"`
	Internal        bool   `json:"internal"`
	Note            string `json:"note,omitempty"`
	Budgeted        int64  `json:"budgeted"`
	Activity        int64  `json:"activity"`
	Balance         int64  `json:"balance"`
	Deleted         bool   `json:"deleted"`
}

// Month is a plan month with its category amounts. Month is the first day of
// the month, e.g. "2026-12-01".
type Month struct {
	Month        string     `json:"month"`
	Note         string     `json:"note,omitempty"`
	Income       int64      `json:"income"`
	Budgeted     int64      `json:"budgeted"`
	Activity     int64      `json:"activity"`
	ToBeBudgeted int64      `json:"to_be_budgeted"`
	Categories   []Category `json:"categories"`
	Deleted      bool       `json:"deleted"`
}

// Transaction is a transaction as it appears in the plan export. A split
// has its subtransactions in PlanDetail.SubTransactions. Cleared is one of
// the Cleared* constants; FlagColor is a color name or "".
// SubTransactions is set only in transaction write responses.
type Transaction struct {
	ID                    string `json:"id"`
	Date                  string `json:"date"`
	Amount                int64  `json:"amount"`
	Memo                  string `json:"memo,omitempty"`
	Cleared               string `json:"cleared"`
	Approved              bool   `json:"approved"`
	FlagColor             string `json:"flag_color,omitempty"`
	AccountID             string `json:"account_id"`
	PayeeID               string `json:"payee_id,omitempty"`
	CategoryID            string `json:"category_id,omitempty"`
	TransferAccountID     string `json:"transfer_account_id,omitempty"`
	TransferTransactionID string `json:"transfer_transaction_id,omitempty"`
	ImportID              string `json:"import_id,omitempty"`
	Deleted               bool   `json:"deleted"`

	SubTransactions []SubTransaction `json:"subtransactions,omitempty"`
}

// SubTransaction is one line of a split transaction.
type SubTransaction struct {
	ID                    string `json:"id"`
	TransactionID         string `json:"transaction_id"`
	Amount                int64  `json:"amount"`
	Memo                  string `json:"memo,omitempty"`
	PayeeID               string `json:"payee_id,omitempty"`
	CategoryID            string `json:"category_id,omitempty"`
	TransferAccountID     string `json:"transfer_account_id,omitempty"`
	TransferTransactionID string `json:"transfer_transaction_id,omitempty"`
	Deleted               bool   `json:"deleted"`
}
