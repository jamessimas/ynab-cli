package stage

import (
	"slices"

	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// Batch is a log squashed into the fewest API requests: one POST of
// Creates, one PATCH of Updates and one DELETE per entry of Deletes.
//
// CreateOps[i], UpdateOps[i] and DeleteOps[i] list the indexes (into
// Log.Ops) of the ops folded into Creates[i], Updates[i] and Deletes[i];
// when that request item succeeds, those ops leave the log. Noops lists ops
// that need no request, such as a create later deleted; they can leave the
// log at once.
type Batch struct {
	Creates   []ynab.SaveTransaction
	Updates   []ynab.SaveTransactionWithID
	Deletes   []string
	CreateOps [][]int
	UpdateOps [][]int
	DeleteOps [][]int
	Noops     []int
}

// Empty reports whether the batch has no requests to send.
func (b Batch) Empty() bool {
	return len(b.Creates) == 0 && len(b.Updates) == 0 && len(b.Deletes) == 0
}

// pending is the squashed state of one transaction id.
type pending struct {
	kind  Kind   // Create, Update or Delete
	new   NewTx  // a create's transaction, with later updates merged in
	patch Patch  // an update's fields, last value per field
	ops   []int  // op indexes folded in
	id    string // transaction id
}

// Squash turns the log into a Batch. Per transaction id, in log order:
// a create and its updates become one create with the fields merged; a
// create later deleted becomes nothing; updates become one update with the
// last value of each field; updates followed by a delete become the delete.
// Updates or deletes of a local id with no staged create, and ops after a
// delete, are noops. Requests are ordered by each id's first op.
func Squash(l *Log) Batch {
	var order []*pending
	byID := make(map[string]*pending)
	var b Batch

	for i, op := range l.ops {
		p := byID[op.TxID]
		switch {
		case p == nil && op.Kind == Create:
			if op.New == nil {
				b.Noops = append(b.Noops, i)
				continue
			}
			p = &pending{kind: Create, new: *op.New, id: op.TxID}
		case p == nil && IsLocal(op.TxID):
			// The create is gone (or never staged): nothing to send.
			b.Noops = append(b.Noops, i)
			continue
		case p == nil:
			p = &pending{kind: op.Kind, id: op.TxID}
			if op.Kind == Update {
				p.patch = op.Fields
			}
		case p.kind == Delete || op.Kind == Create:
			// Ops after a delete, or a second create of one id, are
			// unreachable through the UI; send nothing for them.
			b.Noops = append(b.Noops, i)
			continue
		case op.Kind == Delete && p.kind == Create:
			// A create later deleted never reaches the server.
			b.Noops = append(b.Noops, p.ops...)
			b.Noops = append(b.Noops, i)
			delete(byID, op.TxID)
			continue
		case op.Kind == Delete:
			p.kind = Delete
			p.patch = Patch{}
		case p.kind == Create:
			op.Fields.applyNew(&p.new)
		default:
			p.patch = p.patch.merge(op.Fields)
		}
		if byID[op.TxID] == nil {
			byID[op.TxID] = p
			order = append(order, p)
		}
		p.ops = append(p.ops, i)
	}

	for _, p := range order {
		if byID[p.id] != p {
			continue // dropped by a later delete
		}
		switch p.kind {
		case Create:
			b.Creates = append(b.Creates, p.new.save())
			b.CreateOps = append(b.CreateOps, p.ops)
		case Update:
			b.Updates = append(b.Updates, ynab.SaveTransactionWithID{ID: p.id, SaveTransaction: p.patch.save()})
			b.UpdateOps = append(b.UpdateOps, p.ops)
		case Delete:
			b.Deletes = append(b.Deletes, p.id)
			b.DeleteOps = append(b.DeleteOps, p.ops)
		}
	}
	return b
}

// merge returns p with the fields set in q replacing p's. A payee id and a
// new payee name exclude each other, so setting one clears the other.
func (p Patch) merge(q Patch) Patch {
	replace(&p.Date, q.Date)
	replace(&p.Amount, q.Amount)
	replace(&p.CategoryID, q.CategoryID)
	replace(&p.Memo, q.Memo)
	replace(&p.Cleared, q.Cleared)
	replace(&p.Approved, q.Approved)
	replace(&p.FlagColor, q.FlagColor)
	replace(&p.SubTransactions, q.SubTransactions)
	if q.PayeeID != nil {
		p.PayeeID, p.PayeeName = q.PayeeID, nil
	}
	if q.PayeeName != nil {
		p.PayeeName, p.PayeeID = q.PayeeName, nil
	}
	return p
}

// replace sets *dst to v when v is set.
func replace[T any](dst **T, v *T) {
	if v != nil {
		*dst = v
	}
}

// applyNew merges the patch into a staged create.
func (p Patch) applyNew(n *NewTx) {
	set(&n.Date, p.Date)
	set(&n.Amount, p.Amount)
	set(&n.CategoryID, p.CategoryID)
	set(&n.Memo, p.Memo)
	set(&n.Cleared, p.Cleared)
	set(&n.Approved, p.Approved)
	set(&n.FlagColor, p.FlagColor)
	if p.SubTransactions != nil {
		n.SubTransactions = slices.Clone(*p.SubTransactions)
	}
	if p.PayeeID != nil {
		n.PayeeID, n.PayeeName = *p.PayeeID, ""
	}
	if p.PayeeName != nil {
		n.PayeeName, n.PayeeID = *p.PayeeName, ""
	}
}

// save turns a patch into an update body carrying only the changed fields.
// SubTransactions is never sent: the API cannot change an existing split's
// lines, and only staged creates have them. An emptied category is not sent: the API takes no empty id, and the only
// way the UI empties one is a transfer between plan accounts, which YNAB
// leaves uncategorized itself.
func (p Patch) save() ynab.SaveTransaction {
	s := ynab.SaveTransaction{
		Date:       clone(p.Date),
		Amount:     clone(p.Amount),
		PayeeID:    clone(p.PayeeID),
		PayeeName:  clone(p.PayeeName),
		CategoryID: nonEmptyPtr(p.CategoryID),
		Memo:       clone(p.Memo),
		Cleared:    clone(p.Cleared),
		Approved:   clone(p.Approved),
	}
	if p.FlagColor != nil {
		s.FlagColor = ptr(ynab.Flag(*p.FlagColor))
	}
	return s
}

// save turns a staged create into a create body. Empty optional fields are
// not sent; a new payee name is sent in place of a payee id.
func (n NewTx) save() ynab.SaveTransaction {
	s := ynab.SaveTransaction{
		AccountID:  ptr(n.AccountID),
		Date:       ptr(n.Date),
		Amount:     ptr(n.Amount),
		PayeeID:    nonEmpty(n.PayeeID),
		PayeeName:  nonEmpty(n.PayeeName),
		CategoryID: nonEmpty(n.CategoryID),
		Memo:       nonEmpty(n.Memo),
		Cleared:    nonEmpty(n.Cleared),
		Approved:   ptr(n.Approved),
	}
	if s.PayeeName != nil {
		s.PayeeID = nil
	}
	if n.FlagColor != "" {
		s.FlagColor = ptr(ynab.Flag(n.FlagColor))
	}
	for _, sub := range n.SubTransactions {
		s.SubTransactions = append(s.SubTransactions, ynab.SaveSubTransaction{
			Amount:     sub.Amount,
			PayeeID:    nonEmpty(sub.PayeeID),
			PayeeName:  nonEmpty(sub.PayeeName),
			CategoryID: nonEmpty(sub.CategoryID),
			Memo:       nonEmpty(sub.Memo),
		})
	}
	return s
}

func ptr[T any](v T) *T { return &v }

// clone returns a pointer to a copy of *v, or nil, so a batch never shares
// memory with the log.
func clone[T any](v *T) *T {
	if v == nil {
		return nil
	}
	return ptr(*v)
}

// nonEmptyPtr is clone for a string pointer, with "" treated as unset.
func nonEmptyPtr(s *string) *string {
	if s == nil {
		return nil
	}
	return nonEmpty(*s)
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
