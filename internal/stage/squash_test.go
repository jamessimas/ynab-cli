package stage

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/ynab"
)

func flag(f ynab.Flag) *ynab.Flag { return &f }

func TestSquash(t *testing.T) {
	newTx := func() *NewTx {
		return &NewTx{AccountID: "chk", Date: "2026-12-12", Amount: -1000, PayeeID: "p1", Cleared: ynab.ClearedUncleared}
	}
	tests := []struct {
		name string
		ops  []Op
		want Batch
	}{
		{name: "empty log", want: Batch{}},
		{
			name: "create alone",
			ops:  []Op{{Kind: Create, New: newTx()}},
			want: Batch{
				Creates: []ynab.SaveTransaction{{
					AccountID: ptr("chk"), Date: ptr("2026-12-12"), Amount: ptr(int64(-1000)),
					PayeeID: ptr("p1"), Cleared: ptr(ynab.ClearedUncleared), Approved: ptr(false),
				}},
				CreateOps: [][]int{{0}},
			},
		},
		{
			name: "create then updates merge into one create",
			ops: []Op{
				{Kind: Create, New: newTx()},
				{Kind: Update, TxID: "local-1", Fields: Patch{Memo: ptr("a"), PayeeName: ptr("New Shop")}},
				{Kind: Update, TxID: "local-1", Fields: Patch{Memo: ptr("b"), FlagColor: ptr("red"), Approved: ptr(true)}},
			},
			want: Batch{
				Creates: []ynab.SaveTransaction{{
					AccountID: ptr("chk"), Date: ptr("2026-12-12"), Amount: ptr(int64(-1000)),
					PayeeName: ptr("New Shop"), Memo: ptr("b"), Cleared: ptr(ynab.ClearedUncleared),
					Approved: ptr(true), FlagColor: flag("red"),
				}},
				CreateOps: [][]int{{0, 1, 2}},
			},
		},
		{
			name: "create then delete is nothing",
			ops: []Op{
				{Kind: Create, New: newTx()},
				{Kind: Update, TxID: "local-1", Fields: Patch{Memo: ptr("a")}},
				{Kind: Delete, TxID: "local-1"},
			},
			want: Batch{Noops: []int{0, 1, 2}},
		},
		{
			name: "updates on same id keep last value per field",
			ops: []Op{
				{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("a"), Cleared: ptr(ynab.ClearedCleared), PayeeName: ptr("Shop")}},
				{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("b"), FlagColor: ptr(""), PayeeID: ptr("p2")}},
			},
			want: Batch{
				Updates: []ynab.SaveTransactionWithID{{ID: "t1", SaveTransaction: ynab.SaveTransaction{
					Memo: ptr("b"), Cleared: ptr(ynab.ClearedCleared), FlagColor: flag(ynab.FlagNone), PayeeID: ptr("p2"),
				}}},
				UpdateOps: [][]int{{0, 1}},
			},
		},
		{
			name: "update then delete is delete",
			ops: []Op{
				{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("a")}},
				{Kind: Delete, TxID: "t1"},
				{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("b")}},
			},
			want: Batch{Deletes: []string{"t1"}, DeleteOps: [][]int{{0, 1}}, Noops: []int{2}},
		},
		{
			name: "ops on a local id with no create are noops",
			ops: []Op{
				{Kind: Update, TxID: "local-9", Fields: Patch{Memo: ptr("a")}},
				{Kind: Delete, TxID: "local-9"},
			},
			want: Batch{Noops: []int{0, 1}},
		},
		{
			name: "mixed ids keep first-op order and split by kind",
			ops: []Op{
				{Kind: Update, TxID: "t2", Fields: Patch{Approved: ptr(true)}},
				{Kind: Delete, TxID: "t3"},
				{Kind: Create, New: newTx()},
				{Kind: Update, TxID: "t1", Fields: Patch{Amount: ptr(int64(5))}},
				{Kind: Update, TxID: "t2", Fields: Patch{Approved: ptr(false)}},
			},
			want: Batch{
				Creates: []ynab.SaveTransaction{{
					AccountID: ptr("chk"), Date: ptr("2026-12-12"), Amount: ptr(int64(-1000)),
					PayeeID: ptr("p1"), Cleared: ptr(ynab.ClearedUncleared), Approved: ptr(false),
				}},
				CreateOps: [][]int{{2}},
				Updates: []ynab.SaveTransactionWithID{
					{ID: "t2", SaveTransaction: ynab.SaveTransaction{Approved: ptr(false)}},
					{ID: "t1", SaveTransaction: ynab.SaveTransaction{Amount: ptr(int64(5))}},
				},
				UpdateOps: [][]int{{0, 4}, {3}},
				Deletes:   []string{"t3"},
				DeleteOps: [][]int{{1}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var l Log
			for _, op := range tt.ops {
				l.Append(op)
			}
			got := Squash(&l)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.want.Empty(), got.Empty())
		})
	}
}

func TestSquashSplitCreate(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{
		AccountID: "chk", Date: "2026-12-12", Amount: -3000, Cleared: ynab.ClearedCleared,
		SubTransactions: []NewSubTx{
			{Amount: -1000, CategoryID: "c1"},
			{Amount: -2000, CategoryID: "c2", Memo: "m"},
		},
	}})
	b := Squash(&l)
	require.Len(t, b.Creates, 1)
	assert.Nil(t, b.Creates[0].CategoryID)
	assert.Equal(t, []ynab.SaveSubTransaction{
		{Amount: -1000, CategoryID: ptr("c1")},
		{Amount: -2000, CategoryID: ptr("c2"), Memo: ptr("m")},
	}, b.Creates[0].SubTransactions)
}

func TestSquashDoesNotShareMemoryWithLog(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("a")}})
	b := Squash(&l)
	*b.Updates[0].Memo = "changed"
	assert.Equal(t, "a", *l.Ops()[0].Fields.Memo)
}

func TestSquashFlagClearSendsNull(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{FlagColor: ptr("")}})
	data, err := json.Marshal(Squash(&l).Updates)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":"t1","flag_color":null}]`, string(data))
}

func TestSquashEmptyCategoryNotSent(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{PayeeID: ptr("tsav"), CategoryID: ptr("")}})
	data, err := json.Marshal(Squash(&l).Updates)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":"t1","payee_id":"tsav"}]`, string(data))
}

func TestSquashSplitLinesPatch(t *testing.T) {
	var l Log
	l.Append(Op{Kind: Create, New: &NewTx{AccountID: "chk", Date: "2026-12-12", Amount: -3000, CategoryID: "c1"}})
	one := []NewSubTx{{Amount: -3000, CategoryID: "c1"}}
	two := []NewSubTx{{Amount: -1000, CategoryID: "c1"}, {Amount: -2000, CategoryID: "c2"}}
	l.Append(Op{Kind: Update, TxID: "local-1", Fields: Patch{CategoryID: ptr(""), SubTransactions: &one}})
	l.Append(Op{Kind: Update, TxID: "local-1", Fields: Patch{SubTransactions: &two}})
	l.Append(Op{Kind: Update, TxID: "t1", Fields: Patch{Memo: ptr("x"), SubTransactions: &two}})
	b := Squash(&l)
	require.Len(t, b.Creates, 1)
	assert.Nil(t, b.Creates[0].CategoryID)
	assert.Equal(t, []ynab.SaveSubTransaction{
		{Amount: -1000, CategoryID: ptr("c1")}, {Amount: -2000, CategoryID: ptr("c2")},
	}, b.Creates[0].SubTransactions)
	data, err := json.Marshal(b.Updates)
	require.NoError(t, err)
	assert.JSONEq(t, `[{"id":"t1","memo":"x"}]`, string(data), "lines are never sent in an update")
}
