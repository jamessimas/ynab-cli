package register

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
)

// flagCycle is the order f steps through; "" is no flag.
var flagCycle = []string{"", "red", "orange", "yellow", "green", "blue", "purple"}

// targets returns the rows an action applies to: the selection in visual
// mode, else the cursor row. A split's lines are not targets themselves:
// they stand for their transaction, once.
func (m *Model) targets() []*row {
	if len(m.vis) == 0 {
		return nil
	}
	lo, hi := m.cur, m.cur
	if m.visual {
		lo, hi = min(m.anchor, m.cur), max(m.anchor, m.cur)
	}
	out := make([]*row, 0, hi-lo+1)
	for vi := lo; vi <= hi; vi++ {
		r := &m.rows[m.vis[vi]]
		if r.child {
			r = m.rowByKey(r.id)
		}
		if len(out) == 0 || out[len(out)-1] != r {
			out = append(out, r)
		}
	}
	return out
}

// canEdit reports whether the log may change now, setting a message if not.
func (m *Model) canEdit() bool {
	if m.busy {
		m.setMsg("sync in progress", true)
	}
	return !m.busy
}

// stage appends ops to the log, leaves visual mode and shows the result.
// It returns nil when there are no ops.
func (m *Model) stage(ops ...stage.Op) tea.Cmd {
	m.visual = false
	if len(ops) == 0 {
		return nil
	}
	for _, op := range ops {
		m.log.Append(op)
	}
	m.refresh()
	return changed
}

func update(id string, p stage.Patch) stage.Op {
	return stage.Op{Kind: stage.Update, TxID: id, Fields: p}
}

// toggleCleared marks the targets cleared, or uncleared when all are
// already cleared. Reconciled rows are left alone.
func (m Model) toggleCleared() (Model, tea.Cmd) {
	if !m.canEdit() {
		return m, nil
	}
	rows := m.targets()
	to := cleared
	if !anyRow(rows, func(r *row) bool { return r.cleared == uncleared }) {
		to = uncleared
	}
	var ops []stage.Op
	for _, r := range rows {
		if r.cleared != reconciled && r.cleared != to {
			ops = append(ops, update(r.id, stage.Patch{Cleared: &to}))
		}
	}
	if len(ops) == 0 && anyRow(rows, func(r *row) bool { return r.cleared == reconciled }) {
		m.setMsg("reconciled rows can't be uncleared", false)
	}
	return m, m.stage(ops...)
}

// cycleFlag sets the targets to the flag after the first target's flag.
func (m Model) cycleFlag() (Model, tea.Cmd) {
	rows := m.targets()
	if len(rows) == 0 || !m.canEdit() {
		return m, nil
	}
	next := flagCycle[0]
	for i, f := range flagCycle {
		if f == rows[0].flag {
			next = flagCycle[(i+1)%len(flagCycle)]
		}
	}
	var ops []stage.Op
	for _, r := range rows {
		if r.flag != next {
			ops = append(ops, update(r.id, stage.Patch{FlagColor: &next}))
		}
	}
	return m, m.stage(ops...)
}

// approve approves the targets that are not yet approved.
func (m Model) approve() (Model, tea.Cmd) {
	if !m.canEdit() {
		return m, nil
	}
	yes := true
	var ops []stage.Op
	for _, r := range m.targets() {
		if !r.approved {
			ops = append(ops, update(r.id, stage.Patch{Approved: &yes}))
		}
	}
	return m, m.stage(ops...)
}

// askDelete asks to confirm deleting the targets. On a line of a new
// split it removes that line instead, without asking.
func (m Model) askDelete() (Model, tea.Cmd) {
	rows := m.targets()
	if len(rows) == 0 || !m.canEdit() {
		return m, nil
	}
	if r := m.curRow(); !m.visual && r.child && r.local() {
		return m.removeLine(r)
	}
	m.confirm = nil
	for _, r := range rows {
		m.confirm = append(m.confirm, r.id)
	}
	m.setMsg(deletePrompt(len(rows)), false)
	return m, nil
}

func deletePrompt(n int) string {
	if n == 1 {
		return "Delete 1 transaction? y/n"
	}
	return fmt.Sprintf("Delete %d transactions? y/n", n)
}

// confirmKey answers the delete confirm: y stages one delete per row.
func (m Model) confirmKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(k, m.keys.Yes):
		var ops []stage.Op
		for _, id := range m.confirm {
			ops = append(ops, stage.Op{Kind: stage.Delete, TxID: id})
		}
		m.confirm = nil
		return m, m.stage(ops...)
	case key.Matches(k, m.keys.No):
		m.confirm = nil
		return m, nil
	}
	m.setMsg(deletePrompt(len(m.confirm)), false)
	return m, nil
}

func anyRow(rows []*row, f func(*row) bool) bool {
	for _, r := range rows {
		if f(r) {
			return true
		}
	}
	return false
}
