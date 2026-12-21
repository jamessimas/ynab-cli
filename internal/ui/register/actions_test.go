package register

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
)

func ptr[T any](v T) *T { return &v }

func upd(id string, p stage.Patch) stage.Op { return stage.Op{Kind: stage.Update, TxID: id, Fields: p} }

func del(id string) stage.Op { return stage.Op{Kind: stage.Delete, TxID: id} }

func TestRowActions(t *testing.T) {
	tests := []struct {
		name    string
		keys    []string
		want    []stage.Op
		wantMsg string
	}{
		{name: "c clears an uncleared row", keys: []string{"c"},
			want: []stage.Op{upd("t1", stage.Patch{Cleared: ptr("cleared")})}},
		{name: "c unclears a cleared row", keys: []string{"j", "c"},
			want: []stage.Op{upd("t2", stage.Patch{Cleared: ptr("uncleared")})}},
		{name: "c twice toggles back", keys: []string{"c", "c"},
			want: []stage.Op{upd("t1", stage.Patch{Cleared: ptr("cleared")}), upd("t1", stage.Patch{Cleared: ptr("uncleared")})}},
		{name: "c on reconciled does nothing", keys: []string{"G", "c"},
			wantMsg: "reconciled rows can't be uncleared"},
		{name: "f then 2 flags orange", keys: []string{"f", "2"},
			want: []stage.Op{upd("t1", stage.Patch{FlagColor: ptr("orange")})}},
		{name: "f then 1 flags an unflagged row red", keys: []string{"j", "f", "1"},
			want: []stage.Op{upd("t2", stage.Patch{FlagColor: ptr("red")})}},
		{name: "f then 0 clears", keys: []string{"f", "0"},
			want: []stage.Op{upd("t1", stage.Patch{FlagColor: ptr("")})}},
		{name: "f then the current flag does nothing", keys: []string{"f", "1"}},
		{name: "f then esc closes", keys: []string{"f", "esc", "j"}},
		{name: "flag menu ignores other keys", keys: []string{"f", "j", "9", "6"},
			want: []stage.Op{upd("t1", stage.Patch{FlagColor: ptr("purple")})}},
		{name: "A approves", keys: []string{"j", "j", "j", "A"},
			want: []stage.Op{upd("t4", stage.Patch{Approved: ptr(true)})}},
		{name: "A on an approved row does nothing", keys: []string{"A"}},
		{name: "d asks first", keys: []string{"d"}, wantMsg: "Delete 1 transaction? y/n"},
		{name: "d then y deletes", keys: []string{"d", "y"}, want: []stage.Op{del("t1")}},
		{name: "d then n cancels", keys: []string{"d", "n"}},
		{name: "d then esc cancels", keys: []string{"d", "esc"}},
		{name: "confirm ignores other keys", keys: []string{"d", "j"}, wantMsg: "Delete 1 transaction? y/n"},
		{name: "flag cell acts like f", keys: []string{"h", "i", "2"},
			want: []stage.Op{upd("t1", stage.Patch{FlagColor: ptr("orange")})}},
		{name: "cleared cell acts like c", keys: []string{"G", "k", "l", "l", "l", "l", "l", "l", "enter"},
			want: []stage.Op{upd("t5", stage.Patch{Cleared: ptr("uncleared")})}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").keys(tt.keys...)
			assert.Equal(t, tt.want, x.log.Ops())
			assert.Equal(t, len(tt.want), x.changed, "one ChangedMsg per staged op")
			assert.Equal(t, tt.wantMsg, x.msg())
		})
	}
}

func TestActionUpdatesView(t *testing.T) {
	x := newTM(t, "chk").keys("c")
	assert.Equal(t, "cleared", x.m.rows[0].cleared)
	assert.True(t, x.m.rows[0].staged)
	c, u := x.m.Balances()
	assert.Equal(t, int64(3_517_990-54_200), int64(c))
	assert.Zero(t, u)

	x.keys("d", "y")
	assert.NotContains(t, x.ids(), "t1")
	assert.Equal(t, "t2", x.curID(), "cursor moves to the next row")
}

func TestBusyBlocksEdits(t *testing.T) {
	x := newTM(t, "chk")
	x.m = x.m.SetBusy(true)
	for _, k := range []string{"c", "f", "A", "d", "a"} {
		x.keys(k)
		assert.Equal(t, "sync in progress", x.msg(), k)
	}
	x.keys("i")
	assert.Nil(t, x.m.edit)
	assert.Zero(t, x.log.Len())
}

func TestFlagMenu(t *testing.T) {
	x := newTM(t, "chk").keys("f")
	assert.True(t, x.m.CapturesInput(), "open")
	x.keys("3")
	assert.False(t, x.m.CapturesInput(), "a digit closes it")
	assert.Equal(t, []stage.Op{upd("t1", stage.Patch{FlagColor: ptr("yellow")})}, x.log.Ops())

	x = newTM(t, "chk").keys("j", "f", "esc")
	assert.False(t, x.m.CapturesInput(), "esc closes it")
	assert.Equal(t, "t2", x.curID())
}

func TestVisualExtend(t *testing.T) {
	x := newTM(t, "chk").keys("j", "v", "j", "j")
	assert.Equal(t, []string{"t2", "t3", "t4"}, rowIDs(x.m.targets()), "extends down")

	x = newTM(t, "chk").keys("G", "v", "k", "k")
	assert.Equal(t, []string{"t4", "t5", "t6"}, rowIDs(x.m.targets()), "extends up")

	x = newTM(t, "chk").keys("j", "j", "v", "k", "j", "j")
	assert.Equal(t, []string{"t3", "t4"}, rowIDs(x.m.targets()), "crosses the anchor")

	x.keys("esc")
	assert.False(t, x.m.visual, "esc cancels")
	assert.Equal(t, []string{"t4"}, rowIDs(x.m.targets()))

	x.keys("v", "v")
	assert.False(t, x.m.visual, "v again cancels")
}

func TestVisualBulk(t *testing.T) {
	x := newTM(t, "chk").keys("v", "j", "j", "c")
	assert.Equal(t, []stage.Op{upd("t1", stage.Patch{Cleared: ptr("cleared")})}, x.log.Ops(),
		"bulk clear only changes the uncleared row")
	assert.False(t, x.m.visual, "leaves visual mode")

	x = newTM(t, "chk").keys("j", "v", "j", "c")
	assert.Equal(t, []stage.Op{
		upd("t2", stage.Patch{Cleared: ptr("uncleared")}), upd("t3", stage.Patch{Cleared: ptr("uncleared")}),
	}, x.log.Ops(), "all cleared: bulk unclear")

	x = newTM(t, "chk").keys("j", "v", "G", "c")
	assert.Equal(t, []stage.Op{
		upd("t2", stage.Patch{Cleared: ptr("uncleared")}), upd("t3", stage.Patch{Cleared: ptr("uncleared")}),
		upd("t4", stage.Patch{Cleared: ptr("uncleared")}), upd("t5", stage.Patch{Cleared: ptr("uncleared")}),
	}, x.log.Ops(), "reconciled rows are skipped")

	x = newTM(t, "chk").keys("v", "j", "f", "2")
	assert.Equal(t, []stage.Op{
		upd("t1", stage.Patch{FlagColor: ptr("orange")}), upd("t2", stage.Patch{FlagColor: ptr("orange")}),
	}, x.log.Ops(), "bulk flag")

	x = newTM(t, "chk").keys("v", "G", "A")
	assert.Equal(t, []stage.Op{upd("t4", stage.Patch{Approved: ptr(true)})}, x.log.Ops())
}

func TestVisualDelete(t *testing.T) {
	x := newTM(t, "chk").keys("j", "v", "j", "j", "d")
	assert.Equal(t, "Delete 3 transactions? y/n", x.msg(), "confirms once with the count")
	assert.True(t, x.m.CapturesInput())
	x.keys("y")
	assert.Equal(t, []stage.Op{del("t2"), del("t3"), del("t4")}, x.log.Ops())
	assert.Equal(t, []string{"t1", "t5", "t6"}, x.ids())
	assert.False(t, x.m.visual)

	x = newTM(t, "chk").keys("v", "j", "d", "n")
	assert.Zero(t, x.log.Len())
	assert.True(t, x.m.visual, "n keeps the selection")
}

func TestVisualUndoOneRowAtATime(t *testing.T) {
	x := newTM(t, "chk").keys("j", "v", "j", "j", "d", "y")
	require.Equal(t, 3, x.log.Len())
	for _, want := range [][]string{
		{"t1", "t4", "t5", "t6"},
		{"t1", "t3", "t4", "t5", "t6"},
		{"t1", "t2", "t3", "t4", "t5", "t6"},
	} {
		x.log.Undo()
		x.m = x.m.SetData(x.m.store, x.log, "chk")
		assert.Equal(t, want, x.ids())
	}
}

func rowIDs(rows []*row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.id)
	}
	return out
}
