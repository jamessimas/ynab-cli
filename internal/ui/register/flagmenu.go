package register

import (
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jamessimas/ynab-cli/internal/stage"
)

// flagChoices are the flag menu's entries; the digit for each is its index.
// "" is no flag.
var flagChoices = []string{"", "red", "orange", "yellow", "green", "blue", "purple"}

var (
	menuBoxStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("63"))
	menuCurStyle = lipgloss.NewStyle().Bold(true)
)

// openFlagMenu opens the flag menu on the targets. A digit picks a flag.
func (m Model) openFlagMenu() (Model, tea.Cmd) {
	if len(m.targets()) == 0 || !m.canEdit() {
		return m, nil
	}
	m.flagMenu = true
	return m, nil
}

// flagMenuKey handles a key while the flag menu is open: 0 clears the flag,
// 1-6 set one, esc closes the menu. Other keys are ignored.
func (m Model) flagMenuKey(k tea.KeyPressMsg) (Model, tea.Cmd) {
	if key.Matches(k, m.keys.Discard) {
		m.flagMenu = false
		return m, nil
	}
	i, err := strconv.Atoi(k.String())
	if err != nil || i < 0 || i >= len(flagChoices) {
		return m, nil
	}
	m.flagMenu = false
	return m.setFlag(flagChoices[i])
}

// setFlag sets the targets' flag to color.
func (m Model) setFlag(color string) (Model, tea.Cmd) {
	var ops []stage.Op
	for _, r := range m.targets() {
		if r.flag != color {
			ops = append(ops, update(r.id, stage.Patch{FlagColor: &color}))
		}
	}
	return m, m.stage(ops...)
}

// flagMenuView renders the menu: Clear, a rule, then the colors, each with
// its digit. The first target's flag is checked.
func (m Model) flagMenuView() string {
	cur := ""
	if rows := m.targets(); len(rows) > 0 {
		cur = rows[0].flag
	}
	const inner = 12
	lines := make([]string, 0, len(flagChoices)+1)
	for i, f := range flagChoices {
		mark, label := "✕", "Clear"
		if f != "" {
			mark, label = flagDots[f], strings.ToUpper(f[:1])+f[1:]
		}
		if f == cur && f != "" {
			mark = "✓"
		}
		line := " " + mark + " " + fit(label, inner-6) + " " + strconv.Itoa(i) + " "
		if f == cur && f != "" {
			line = menuCurStyle.Render(line)
		}
		lines = append(lines, line)
		if i == 0 {
			lines = append(lines, mutedStyle.Render(strings.Repeat("─", inner)))
		}
	}
	return menuBoxStyle.Render(strings.Join(lines, "\n"))
}

// drawFlagMenu puts the flag menu under the cursor row's Flag cell, or above
// it when there is no room below.
func (m Model) drawFlagMenu(base string, w [numCols]int, width, height int) string {
	box := m.flagMenuView()
	y := m.cur - m.top + 2 // below the header and the cursor row
	if bh := lipgloss.Height(box); y+bh > height {
		y = max(0, y-bh-1)
	}
	return compose(base, box, cellX(w, colFlag), y, width, height)
}
