// Package stage holds the log of staged (not yet pushed) transaction edits
// and the overlay view of the store with those edits applied, squashes the
// log into API requests, and saves it to the state directory.
package stage

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// Kind is the kind of a staged op.
type Kind int

// Op kinds.
const (
	Create Kind = iota + 1
	Update
	Delete
)

// LocalPrefix starts the temporary id of a staged create.
const LocalPrefix = "local-"

// IsLocal reports whether id is the temporary id of a staged create.
func IsLocal(id string) bool { return strings.HasPrefix(id, LocalPrefix) }

// Op is one staged edit. TxID is the transaction it acts on; for a create it
// is a temporary local id ("local-<n>"), which later updates and deletes may
// target. Fields holds an update's changed fields; New holds a create's
// transaction. Err is the error of a failed push, empty otherwise.
type Op struct {
	Kind   Kind   `json:"kind"`
	TxID   string `json:"tx_id"`
	Fields Patch  `json:"fields,omitzero"`
	New    *NewTx `json:"new,omitempty"`
	Err    string `json:"err,omitempty"`
}

// Patch holds the changed fields of an update. Nil fields are unchanged.
// PayeeName names a payee to create on push and replaces PayeeID.
// FlagColor "" clears the flag. SubTransactions replaces the lines of a
// staged create's split; it only applies to staged creates and is never
// sent in an update, as the API cannot change an existing split's lines.
type Patch struct {
	Date       *string `json:"date,omitempty"`
	Amount     *int64  `json:"amount,omitempty"`
	PayeeID    *string `json:"payee_id,omitempty"`
	PayeeName  *string `json:"payee_name,omitempty"`
	CategoryID *string `json:"category_id,omitempty"`
	Memo       *string `json:"memo,omitempty"`
	Cleared    *string `json:"cleared,omitempty"`
	Approved   *bool   `json:"approved,omitempty"`
	FlagColor  *string `json:"flag_color,omitempty"`

	SubTransactions *[]NewSubTx `json:"subtransactions,omitempty"`
}

// NewTx is a transaction to create. PayeeName, when set, names a payee to
// create on push. A split has SubTransactions and no CategoryID.
type NewTx struct {
	AccountID       string     `json:"account_id"`
	Date            string     `json:"date"`
	Amount          int64      `json:"amount"`
	PayeeID         string     `json:"payee_id,omitempty"`
	PayeeName       string     `json:"payee_name,omitempty"`
	CategoryID      string     `json:"category_id,omitempty"`
	Memo            string     `json:"memo,omitempty"`
	Cleared         string     `json:"cleared"`
	Approved        bool       `json:"approved"`
	FlagColor       string     `json:"flag_color,omitempty"`
	SubTransactions []NewSubTx `json:"subtransactions,omitempty"`
}

// NewSubTx is one line of a new split.
type NewSubTx struct {
	Amount     int64  `json:"amount"`
	PayeeID    string `json:"payee_id,omitempty"`
	PayeeName  string `json:"payee_name,omitempty"`
	CategoryID string `json:"category_id,omitempty"`
	Memo       string `json:"memo,omitempty"`
}

// Log is the ordered list of staged ops. The zero value is empty and ready
// to use.
type Log struct {
	ops  []Op
	next int // last local id number handed out or seen
}

// NewLocalID returns a temporary id for a new create, unique within the log.
func (l *Log) NewLocalID() string {
	l.next++
	return LocalPrefix + strconv.Itoa(l.next)
}

// Append adds op to the end of the log. A create without a TxID gets a new
// local id.
func (l *Log) Append(op Op) {
	if op.Kind == Create && op.TxID == "" {
		op.TxID = l.NewLocalID()
	}
	// Keep local ids unique when ops are appended from a saved log.
	if IsLocal(op.TxID) {
		if n, err := strconv.Atoi(strings.TrimPrefix(op.TxID, LocalPrefix)); err == nil {
			l.next = max(l.next, n)
		}
	}
	l.ops = append(l.ops, op)
}

// Undo removes and returns the last op. It reports false when the log is
// empty.
func (l *Log) Undo() (Op, bool) {
	if len(l.ops) == 0 {
		return Op{}, false
	}
	op := l.ops[len(l.ops)-1]
	l.ops = l.ops[:len(l.ops)-1]
	return op, true
}

// Clear removes every op. Local ids are not reused.
func (l *Log) Clear() { l.ops = nil }

// Len returns the number of ops.
func (l *Log) Len() int { return len(l.ops) }

// Clone returns a copy of the log that can be changed, saved or pushed in
// another goroutine without touching l. Ops are values, so a shallow copy of
// the slice is enough: nothing changes an op's pointed-to fields in place.
func (l *Log) Clone() *Log { return &Log{ops: slices.Clone(l.ops), next: l.next} }

// Ops returns a copy of the ops, oldest first.
func (l *Log) Ops() []Op { return slices.Clone(l.ops) }

// Overlay is the store seen through the log.
type Overlay struct {
	// Transactions are staged creates first (newest on top), then the
	// remaining transactions sorted by date descending and then by id.
	// Deleted ones are hidden.
	Transactions []ynab.Transaction
	// Staged holds the ids of visible transactions with staged ops.
	Staged map[string]bool
	// PayeeNames maps a transaction id to the name of a payee that will be
	// created on push; such a transaction has no PayeeID.
	PayeeNames map[string]string
	// Balances include staged changes. Reconciled counts as cleared.
	Cleared, Uncleared, Working money.Milli
}

// View returns the transactions of an account (all accounts when accountID
// is empty) with the log's ops applied in order: updates merged, deletes
// hidden, creates shown at the top. Ops on transactions not in the store
// are ignored.
func View(s *store.Store, l *Log, accountID string) Overlay {
	base := s.Transactions(accountID)
	txs := make(map[string]*ynab.Transaction, len(base))
	for i := range base {
		txs[base[i].ID] = &base[i]
	}
	names := make(map[string]string)
	var created []*ynab.Transaction
	touched := make(map[string]bool)

	for _, op := range l.ops {
		switch op.Kind {
		case Create:
			if op.New == nil || (accountID != "" && op.New.AccountID != accountID) {
				continue
			}
			t := op.New.transaction(op.TxID)
			if op.New.PayeeName != "" {
				names[op.TxID] = op.New.PayeeName
			}
			txs[op.TxID] = &t
			created = append(created, &t)
		case Update:
			t, ok := txs[op.TxID]
			if !ok {
				continue
			}
			op.Fields.apply(t, names)
		case Delete:
			delete(txs, op.TxID)
			delete(names, op.TxID)
		}
		touched[op.TxID] = true
	}

	o := Overlay{Staged: make(map[string]bool), PayeeNames: names}
	for i := len(created) - 1; i >= 0; i-- {
		if t, ok := txs[created[i].ID]; ok && t == created[i] {
			o.Transactions = append(o.Transactions, *t)
		}
	}
	nCreated := len(o.Transactions)
	for _, t := range txs {
		if !IsLocal(t.ID) {
			o.Transactions = append(o.Transactions, *t)
		}
	}
	slices.SortFunc(o.Transactions[nCreated:], func(a, b ynab.Transaction) int {
		return cmp.Or(strings.Compare(b.Date, a.Date), strings.Compare(a.ID, b.ID))
	})

	for _, t := range o.Transactions {
		if touched[t.ID] {
			o.Staged[t.ID] = true
		}
		if t.Cleared == ynab.ClearedUncleared {
			o.Uncleared += money.Milli(t.Amount)
		} else {
			o.Cleared += money.Milli(t.Amount)
		}
	}
	o.Working = o.Cleared + o.Uncleared
	return o
}

// transaction turns a staged create into the transaction shown for it.
func (n *NewTx) transaction(id string) ynab.Transaction {
	t := ynab.Transaction{
		ID:         id,
		Date:       n.Date,
		Amount:     n.Amount,
		Memo:       n.Memo,
		Cleared:    n.Cleared,
		Approved:   n.Approved,
		FlagColor:  n.FlagColor,
		AccountID:  n.AccountID,
		PayeeID:    n.PayeeID,
		CategoryID: n.CategoryID,
	}
	if n.PayeeName != "" {
		t.PayeeID = ""
	}
	t.SubTransactions = subTransactions(id, n.SubTransactions)
	return t
}

// subTransactions turns the lines of a staged split into the
// subtransactions shown for transaction id.
func subTransactions(id string, subs []NewSubTx) []ynab.SubTransaction {
	var out []ynab.SubTransaction
	for i, sub := range subs {
		out = append(out, ynab.SubTransaction{
			ID:            id + "-" + strconv.Itoa(i),
			TransactionID: id,
			Amount:        sub.Amount,
			Memo:          sub.Memo,
			PayeeID:       sub.PayeeID,
			CategoryID:    sub.CategoryID,
		})
	}
	return out
}

// apply merges the patch into t. A payee name replaces the payee id and is
// recorded in names; a payee id drops any pending name.
func (p Patch) apply(t *ynab.Transaction, names map[string]string) {
	set(&t.Date, p.Date)
	set(&t.Amount, p.Amount)
	set(&t.CategoryID, p.CategoryID)
	set(&t.Memo, p.Memo)
	set(&t.Cleared, p.Cleared)
	set(&t.Approved, p.Approved)
	set(&t.FlagColor, p.FlagColor)
	if p.SubTransactions != nil && IsLocal(t.ID) {
		t.SubTransactions = subTransactions(t.ID, *p.SubTransactions)
	}
	if p.PayeeID != nil {
		t.PayeeID = *p.PayeeID
		delete(names, t.ID)
	}
	if p.PayeeName != nil {
		t.PayeeID = ""
		names[t.ID] = *p.PayeeName
	}
}

func set[T any](dst *T, v *T) {
	if v != nil {
		*dst = *v
	}
}
