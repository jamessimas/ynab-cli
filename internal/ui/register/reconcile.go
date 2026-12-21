package register

import (
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/ui/reconcile"
)

// adjustmentPayee is the payee of the transaction that makes up the
// difference when a statement doesn't match.
const adjustmentPayee = "Reconciliation Balance Adjustment"

// startReconcile opens the reconcile prompt for the account in view.
func (m Model) startReconcile() Model {
	switch {
	case m.account == "":
		m.setMsg("select an account to reconcile", true)
	case m.canEdit():
		rec := reconcile.New(m.ov.Cleared)
		m.rec = &rec
	}
	return m
}

// reconcileKey passes a key to the reconcile prompt and stages its result:
// reconciled on every cleared row of the account, after an adjustment for
// the difference when asked.
func (m Model) reconcileKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	rec, a := m.rec.Update(k)
	m.rec = &rec
	switch a {
	case reconcile.None:
		return m, nil
	case reconcile.Canceled:
		m.rec = nil
		return m, nil
	}
	m.rec = nil
	to := reconciled
	var ops []stage.Op
	if a == reconcile.Adjust {
		id := m.log.NewLocalID()
		ops = append(ops, stage.Op{Kind: stage.Create, TxID: id, New: &stage.NewTx{
			AccountID: m.account, Date: m.today(), Amount: int64(rec.Difference()),
			PayeeName: adjustmentPayee, Cleared: cleared, Approved: true,
		}}, update(id, stage.Patch{Cleared: &to}))
	}
	for _, t := range m.ov.Transactions {
		if t.Cleared == cleared {
			ops = append(ops, update(t.ID, stage.Patch{Cleared: &to}))
		}
	}
	m.setMsg("Reconciled, press r to push", false)
	return m, m.stage(ops...)
}
