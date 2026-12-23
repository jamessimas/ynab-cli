package register

import (
	"strings"
	"time"

	"charm.land/lipgloss/v2"
)

var (
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	cellCurStyle  = lipgloss.NewStyle().Reverse(true)
	rowCurStyle   = lipgloss.NewStyle().Bold(true)
	selectedStyle = lipgloss.NewStyle().Background(lipgloss.Color("237"))
	mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))

	stagedMark = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("*")
	flagColors = map[string]string{
		"red": "196", "orange": "208", "yellow": "226", "green": "34", "blue": "33", "purple": "129",
	}
	// flagDots holds a colored "●" per flag color, rendered once.
	flagDots = func() map[string]string {
		out := make(map[string]string, len(flagColors))
		for name, c := range flagColors {
			out[name] = lipgloss.NewStyle().Foreground(lipgloss.Color(c)).Render("●")
		}
		return out
	}()
	clearedMarks = map[string]string{cleared: "✓", uncleared: "·", reconciled: "R"}
)

// gutter is the staged marker and the split marker before the Flag column.
const gutter = 2

// childIndent starts the Payee and Category of a split's line.
const childIndent = "  "

// widths lays the columns out in width cells. Columns are separated by one
// space. Memo and Payee shrink first, together, then Category, in two
// rounds of minimums; past that all three shrink to nothing.
func (m Model) widths(width int) [numCols]int {
	var w [numCols]int
	w[colFlag], w[colCleared] = 1, 1
	w[colDate] = lipgloss.Width(m.dateSample())
	w[colOutflow], w[colInflow] = m.amountW, m.amountW
	fixed := gutter + numCols - 1
	for _, c := range []int{colFlag, colDate, colOutflow, colInflow, colCleared} {
		fixed += w[c]
	}
	w[colMemo], w[colPayee], w[colCategory] = 24, 24, 22
	avail := max(0, width-fixed)
	if total := w[colMemo] + w[colPayee] + w[colCategory]; avail >= total {
		w[colMemo] += avail - total
		return w
	}
	short := w[colMemo] + w[colPayee] + w[colCategory] - avail
	// shrink takes one cell at a time from the widest of cols above least.
	shrink := func(least int, cols ...int) {
		for short > 0 {
			best := -1
			for _, c := range cols {
				if w[c] > least && (best < 0 || w[c] > w[best]) {
					best = c
				}
			}
			if best < 0 {
				return
			}
			w[best]--
			short--
		}
	}
	shrink(12, colMemo, colPayee)
	shrink(12, colCategory)
	shrink(6, colMemo, colPayee)
	shrink(8, colCategory)
	shrink(0, colMemo, colPayee, colCategory)
	return w
}

// sampleDate has the widest day and month numbers, to size the Date column.
var sampleDate = time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

func (m Model) dateSample() string { return sampleDate.Format(m.dateFormat) }

// View renders the register into width x height cells: a header line, the
// visible rows, and the filter line while typing a filter. Only the rows in
// view are rendered.
func (m Model) View(width, height int) string {
	m.width, m.height = width, height
	m.scroll()
	w := m.widths(width)
	lines := make([]string, 0, height)
	hdr := make([]string, numCols)
	for c := range numCols {
		hdr[c] = cell(headers[c], w[c], c == colOutflow || c == colInflow)
	}
	lines = append(lines, headerStyle.Render(fit("", gutter)+strings.Join(hdr, " ")))
	if len(m.vis) == 0 {
		lines = append(lines, mutedStyle.Render(fit("  No transactions", width)))
	}
	for vi := m.top; vi < len(m.vis) && len(lines) < m.page()+1; vi++ {
		lines = append(lines, m.renderRow(vi, w, width))
		if m.sepBelow(vi) && len(lines) < m.page()+1 {
			lines = append(lines, m.monthSep(vi, width))
		}
	}
	if m.filtering {
		for len(lines) < height-1 {
			lines = append(lines, "")
		}
		if m.filterSel {
			v := m.filterIn.Value()
			if lipgloss.Width(v) > width-3 {
				v = fit(v, max(1, width-3))
			}
			lines = append(lines, m.filterIn.Prompt+cellCurStyle.Render(v))
		} else {
			m.filterIn.SetWidth(max(1, width-3))
			lines = append(lines, m.filterIn.View())
		}
	}
	out := lipgloss.NewStyle().Width(width).Height(height).MaxHeight(height).Render(strings.Join(lines, "\n"))
	if m.pick != nil {
		out = m.drawPicker(out, w, width, height)
	}
	if m.flagMenu {
		out = m.drawFlagMenu(out, w, width, height)
	}
	if m.rec != nil {
		box := m.rec.View(width)
		out = compose(out, box, max(0, (width-lipgloss.Width(box))/2), max(0, (height-lipgloss.Height(box))/2), width, height)
	}
	return out
}

// monthSep renders the dim line below the last row of a month, labelled
// with that month, such as "── December 2026 ───".
func (m Model) monthSep(vi, width int) string {
	month := m.rows[m.vis[vi]].month
	label := month
	if d, err := time.Parse("2006-01", month); err == nil {
		label = d.Format("January 2006")
	}
	s := strings.Repeat(" ", gutter) + "── " + label + " "
	if n := lipgloss.Width(s); n < width {
		s += strings.Repeat("─", width-n)
	}
	return mutedStyle.Render(fit(s, width))
}

// renderRow renders the row at vis index vi.
func (m Model) renderRow(vi int, w [numCols]int, width int) string {
	r := &m.rows[m.vis[vi]]
	texts := [numCols]string{
		colDate: r.date, colPayee: r.payee, colCategory: r.category, colMemo: r.memo,
		colOutflow: r.outflow, colInflow: r.inflow, colCleared: clearedMarks[r.cleared],
	}
	if r.child {
		// A split's line shows under its parent, indented, with only what
		// a line has.
		texts[colDate], texts[colCleared] = "", ""
		texts[colPayee], texts[colCategory] = childIndent+r.payee, childIndent+r.category
	}
	isCur := vi == m.cur
	selected := m.visual && vi >= min(m.anchor, m.cur) && vi <= max(m.anchor, m.cur)

	// The cursor row is bolded run by run, not as one line: a styled piece
	// (the staged mark, a flag dot) ends with a full reset, which would end
	// a bold wrapped around the whole line. Plain pieces are gathered into
	// one run; each styled piece is bolded on its own.
	bold := isCur && !selected
	var b, run strings.Builder
	flush := func() {
		if run.Len() > 0 {
			b.WriteString(rowCurStyle.Render(run.String()))
			run.Reset()
		}
	}
	put := func(s string) {
		switch {
		case !bold:
			b.WriteString(s)
		case !strings.Contains(s, "\x1b"):
			run.WriteString(s)
		default:
			flush()
			b.WriteString(rowCurStyle.Render(s))
		}
	}
	switch {
	case r.child:
		put(" ")
	case r.staged && !selected:
		put(stagedMark)
	case r.staged:
		put("*")
	default:
		put(" ")
	}
	switch {
	case r.split && m.expanded[r.id]:
		put("▾")
	case r.split:
		put("▸")
	default:
		put(" ")
	}
	for c := range numCols {
		if c > 0 {
			put(" ")
		}
		var s string
		switch {
		case isCur && c == m.col && m.edit != nil && m.edit.col == c:
			in := m.edit.input
			in.SetWidth(max(1, w[c]-1))
			s = in.View()
			s += strings.Repeat(" ", max(0, w[c]-lipgloss.Width(s)))
		case c == colFlag:
			s = " "
			if r.flag != "" {
				s = "●"
				if !selected && !(isCur && c == m.col) {
					s = flagDots[r.flag]
				}
			}
		default:
			s = cell(texts[c], w[c], c == colOutflow || c == colInflow)
		}
		if isCur && c == m.col && m.edit == nil {
			s = cellCurStyle.Render(s)
		}
		put(s)
	}
	flush()
	if selected {
		return selectedStyle.Width(width).Render(b.String())
	}
	return b.String()
}

// cellX returns the screen column where column c starts.
func cellX(w [numCols]int, c int) int {
	x := gutter
	for i := range c {
		x += w[i] + 1
	}
	return x
}

// drawPicker puts the picker popup under the cursor cell, or above it when
// there is no room below.
func (m Model) drawPicker(base string, w [numCols]int, width, height int) string {
	pw := min(width, max(36, w[m.pick.col]+2))
	box := m.pick.p.View(pw)
	x := min(cellX(w, m.pick.col), max(0, width-pw))
	y := m.curY() + 1 // below the cursor row
	if bh := m.pick.p.Height(); y+bh > height {
		y = max(0, y-bh-1)
	}
	return compose(base, box, x, y, width, height)
}

// compose draws box on top of base at x, y.
func compose(base, box string, x, y, width, height int) string {
	c := lipgloss.NewCanvas(width, height)
	c.Compose(lipgloss.NewCompositor(
		lipgloss.NewLayer(base),
		lipgloss.NewLayer(box).X(x).Y(y).Z(1),
	))
	return c.Render()
}

// cell fits s into w cells, right-aligned when right is set.
func cell(s string, w int, right bool) string {
	if right {
		if n := lipgloss.Width(s); n < w {
			return strings.Repeat(" ", w-n) + s
		}
	}
	return fit(s, w)
}

// fit pads or cuts s to exactly w cells, ending a cut string with "…".
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if n := lipgloss.Width(s); n <= w {
		return s + strings.Repeat(" ", w-n)
	}
	var b strings.Builder
	used := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if used+rw > w-1 {
			break
		}
		b.WriteRune(r)
		used += rw
	}
	return b.String() + "…" + strings.Repeat(" ", max(0, w-1-used))
}
