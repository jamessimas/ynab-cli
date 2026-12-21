package register

import (
	"fmt"
	"slices"
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/stage"
)

// split handles s on a new (staged, not pushed) transaction. The first s
// turns it into a split of two lines, the first with its amount and
// category, and leaves the parent without a category; later ones add an
// empty line. The cursor goes to the Category of the last line.
func (m Model) split() (Model, tea.Cmd) {
	r := m.curRow()
	if r == nil || !m.canEdit() {
		return m, nil
	}
	if !r.local() {
		m.setMsg("Only new transactions can be split in v1", true)
		return m, nil
	}
	parent := m.rowByKey(r.id)
	var p stage.Patch
	lines := append(slices.Clone(parent.lines), stage.NewSubTx{})
	if !parent.split {
		lines = []stage.NewSubTx{{Amount: parent.amount, CategoryID: parent.categoryID}, {}}
		none := ""
		p.CategoryID = &none
	}
	p.SubTransactions = &lines
	if parent.id == m.newID {
		m.newID = ""
	}
	id := parent.id
	m.setExpanded(id, true)
	cmd := m.stage(update(id, p))
	m.moveTo(id + "/" + strconv.Itoa(len(lines)-1))
	m.col = colCategory
	return m, cmd
}

// removeLine removes child r's line from its new split.
func (m Model) removeLine(r *row) (Model, tea.Cmd) {
	lines := slices.Delete(slices.Clone(m.rowByKey(r.id).lines), r.sub, r.sub+1)
	if lines == nil {
		lines = []stage.NewSubTx{} // an empty list, not null, survives a save
	}
	return m, m.stage(update(r.id, stage.Patch{SubTransactions: &lines}))
}

// remaining is what is left to assign on the new split under the cursor:
// its amount less the sum of its lines; 0 when balanced or not a new split.
func (m *Model) remaining() int64 {
	r := m.curRow()
	if r == nil || !r.local() {
		return 0
	}
	p := m.rowByKey(r.id)
	if !p.split {
		return 0
	}
	return p.amount - sumLines(p.lines)
}

func sumLines(lines []stage.NewSubTx) int64 {
	var sum int64
	for _, l := range lines {
		sum += l.Amount
	}
	return sum
}

// CheckPush reports whether the staged log can be pushed. When it can't,
// the returned model shows why.
func (m Model) CheckPush() (Model, bool) {
	why := m.PushBlocked()
	if why != "" {
		m.setMsg(why, true)
	}
	return m, why == ""
}

// PushBlocked returns why the staged log can't be pushed yet, or "": a new
// split whose lines don't add up to its amount.
func (m Model) PushBlocked() string {
	if m.store == nil || m.log == nil {
		return ""
	}
	for _, t := range stage.View(m.store, m.log, "").Transactions {
		if !stage.IsLocal(t.ID) {
			break // staged creates come first
		}
		var lines []stage.NewSubTx
		for _, st := range t.SubTransactions {
			lines = append(lines, stage.NewSubTx{Amount: st.Amount})
		}
		if len(lines) > 0 && sumLines(lines) != t.Amount {
			return fmt.Sprintf("push blocked: %s left in a split",
				money.Format(money.Milli(t.Amount-sumLines(lines))))
		}
	}
	return ""
}
