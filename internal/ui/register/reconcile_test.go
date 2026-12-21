package register

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
)

// reconciledOps are the ops that reconcile chk's cleared rows. Cleared
// balance is 3,517.99: t2, t3, t4 and t5, plus t6, already reconciled.
func reconciledOps(ids ...string) []stage.Op {
	var out []stage.Op
	for _, id := range append(ids, "t2", "t3", "t4", "t5") {
		out = append(out, upd(id, stage.Patch{Cleared: ptr(reconciled)}))
	}
	return out
}

func TestReconcile(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		keys    []string
		want    []stage.Op
		open    bool
		wantMsg string
	}{
		{name: "match", text: "3,517.99", keys: []string{"enter"},
			want: reconciledOps(), wantMsg: "Reconciled, press r to push"},
		{name: "mismatch waits for a choice", text: "3500", keys: []string{"enter"}, open: true},
		{name: "mismatch then back", text: "3500", keys: []string{"enter", "b"}, open: true},
		{name: "mismatch, back, then esc cancels", text: "3500", keys: []string{"enter", "esc", "esc"}},
		{name: "mismatch then adjust", text: "3520", keys: []string{"enter", "a"},
			want: append([]stage.Op{{Kind: stage.Create, TxID: "local-1", New: &stage.NewTx{
				AccountID: "chk", Date: "2026-12-20", Amount: 2_010,
				PayeeName: "Reconciliation Balance Adjustment", Cleared: cleared, Approved: true,
			}}}, reconciledOps("local-1")...),
			wantMsg: "Reconciled, press r to push"},
		{name: "esc cancels", text: "3500", keys: []string{"esc"}},
		{name: "bad amount keeps the prompt", text: "abc", keys: []string{"enter"}, open: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").keys("E")
			require.NotNil(t, x.m.rec)
			assert.True(t, x.m.CapturesInput())
			x.typeText(tt.text).keys(tt.keys...)
			assert.Equal(t, tt.want, x.log.Ops())
			assert.Equal(t, tt.open, x.m.rec != nil)
			assert.Equal(t, tt.wantMsg, x.msg())
		})
	}
}

func TestReconcileAdjustBalances(t *testing.T) {
	x := newTM(t, "chk").keys("E").typeText("3400").keys("enter", "a")
	c, _ := x.m.Balances()
	assert.Equal(t, int64(3_400_000), int64(c), "cleared balance now matches the statement")
	assert.Equal(t, "Reconciliation Balance Adjustment", x.m.rowByKey("local-1").payee)
	assert.Equal(t, "117.99", x.m.rowByKey("local-1").outflow)
}

func TestReconcileNeedsAnAccount(t *testing.T) {
	x := newTM(t, "").keys("E")
	assert.Nil(t, x.m.rec)
	assert.Equal(t, "select an account to reconcile", x.msg())
}
