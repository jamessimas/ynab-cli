package register

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ui/golden"
)

func b(keys ...string) key.Binding { return key.NewBinding(key.WithKeys(keys...)) }

var testKeys = Keys{
	Left: b("h"), Down: b("j"), Up: b("k"), Right: b("l"),
	Top: b("g"), Bottom: b("G"), HalfDown: b("ctrl+d"), HalfUp: b("ctrl+u"),
	Edit: b("i", "enter"), Add: b("a"), Cleared: b("c"), Flag: b("f"),
	Approve: b("A"), Delete: b("d"), Select: b("v"),
	Split: b("s"), Reconcile: b("E"),
	Filter: b("/"), Outstanding: b("o"),
	Save: b("enter"), Discard: b("esc"), Next: b("tab"),
	Yes: b("y"), No: b("n", "esc"),
}

var testNow = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

// Inner register sizes inside 120x30 and 80x24 terminals.
const (
	wideW, wideH     = 88, 27
	narrowW, narrowH = 58, 21
)

// tm is a register under test with its log and the messages its commands
// returned.
type tm struct {
	m       Model
	log     *stage.Log
	changed int
}

func newTM(t testing.TB, account string) *tm {
	t.Helper()
	s, err := store.Load("testdata", "plan-r")
	require.NoError(t, err)
	l := &stage.Log{}
	m := New(testKeys, "", func() time.Time { return testNow }).SetSize(wideW, wideH).SetData(s, l, account)
	return &tm{m: m, log: l}
}

func press(name string) tea.KeyPressMsg {
	switch name {
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "ctrl+d", "ctrl+u", "ctrl+n":
		return tea.KeyPressMsg{Code: rune(name[5]), Mod: tea.ModCtrl}
	}
	r := []rune(name)[0]
	return tea.KeyPressMsg{Code: r, Text: name}
}

// keys presses each named key, running returned commands.
func (x *tm) keys(names ...string) *tm {
	for _, n := range names {
		var cmd tea.Cmd
		x.m, cmd = x.m.Update(press(n))
		x.run(cmd)
	}
	return x
}

// typeText types each rune of s.
func (x *tm) typeText(s string) *tm {
	for _, r := range s {
		x.keys(string(r))
	}
	return x
}

// clear empties the open text input.
func (x *tm) clear() *tm {
	for range 40 {
		x.keys("backspace")
	}
	return x
}

func (x *tm) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case ChangedMsg:
		x.changed++
	case tea.BatchMsg:
		for _, c := range msg {
			x.run(c)
		}
	}
}

func (x *tm) msg() string { s, _ := x.m.Message(); return s }

func (x *tm) curID() string { return x.m.curID() }

// ids returns the ids of the visible rows.
func (x *tm) ids() []string {
	var out []string
	for _, i := range x.m.vis {
		out = append(out, x.m.rows[i].id)
	}
	return out
}

func TestGolden(t *testing.T) {
	tests := []struct {
		name string
		w, h int
		x    func(*tm) *tm
	}{
		{"120x30", wideW, wideH, func(x *tm) *tm { return x }},
		{"80x24", narrowW, narrowH, func(x *tm) *tm { return x }},
		{"cursor_moved", wideW, 8, func(x *tm) *tm { return x.keys("G", "l", "l") }},
		{"visual", wideW, 8, func(x *tm) *tm { return x.keys("j", "v", "j", "j") }},
		{"staged", wideW, 8, func(x *tm) *tm { return x.keys("c", "j", "f", "1") }},
		{"flag_menu", wideW, 14, func(x *tm) *tm { return x.keys("f") }},
		{"flag_menu_bottom", wideW, 18, func(x *tm) *tm { return x.keys("G", "f") }},
		{"editing", wideW, 8, func(x *tm) *tm { return x.keys("l", "l", "l", "i").typeText(" x") }},
		{"category_picker", wideW, 14, func(x *tm) *tm { return x.keys("j", "j", "j", "l", "l", "i").typeText("e") }},
		{"payee_picker", wideW, 14, func(x *tm) *tm { return x.keys("l", "i").typeText("tr") }},
		{"filter", wideW, 8, func(x *tm) *tm { return x.keys("/").typeText("grocer") }},
		{"empty", narrowW, 5, func(x *tm) *tm { return x.keys("/").typeText("nothing here") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk")
			x.m = x.m.SetSize(tt.w, tt.h)
			golden.Assert(t, tt.name, tt.x(x).m.View(tt.w, tt.h))
		})
	}
}

func TestRows(t *testing.T) {
	x := newTM(t, "chk")
	assert.Equal(t, []string{"t1", "t2", "t3", "t4", "t5", "t6"}, x.ids(), "newest first")
	r := x.m.rowByKey("t3")
	assert.True(t, r.split)
	assert.Equal(t, "(split)", r.category)
	assert.Equal(t, "180.00", r.outflow)
	assert.Equal(t, "Inflow: Ready to Assign", x.m.rowByKey("t2").category)
	assert.Equal(t, "2,500.00", x.m.rowByKey("t2").inflow)
	assert.Equal(t, "Transfer : Savings", x.m.rowByKey("t5").payee)
	c, u := x.m.Balances()
	assert.Equal(t, int64(3_517_990), int64(c))
	assert.Equal(t, int64(-54_200), int64(u))

	all := newTM(t, "")
	assert.Len(t, all.ids(), 7)
}

// TestCursorRowStaysBold checks that a styled piece in the cursor row (a
// flag dot, the staged mark) does not end the row's bold.
func TestCursorRowStaysBold(t *testing.T) {
	tests := []struct {
		name string
		keys []string
	}{
		{name: "flagged", keys: []string{"l"}},
		{name: "staged", keys: []string{"j", "c", "l"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk").keys(tt.keys...)
			line := x.m.renderRow(x.m.cur, x.m.widths(wideW), wideW)
			assert.Empty(t, notBold(line), "in %q", line)
		})
	}
}

// notBold returns the visible, non-space text of s drawn without bold.
func notBold(s string) string {
	var out strings.Builder
	bold := false
	for len(s) > 0 {
		if strings.HasPrefix(s, "\x1b[") {
			end := strings.IndexByte(s, 'm')
			params := strings.Split(s[2:end], ";")
			for i := 0; i < len(params); i++ {
				switch params[i] {
				case "1":
					bold = true
				case "", "0", "22":
					bold = false
				case "38", "48", "58": // a color: skip its arguments
					if i+1 < len(params) && params[i+1] == "5" {
						i += 2
					} else {
						i += 4
					}
				}
			}
			s = s[end+1:]
			continue
		}
		r, n := utf8.DecodeRuneInString(s)
		if !bold && r != ' ' {
			out.WriteRune(r)
		}
		s = s[n:]
	}
	return out.String()
}

func TestDateFormat(t *testing.T) {
	s, err := store.Load("testdata", "plan-r")
	require.NoError(t, err)
	m := New(testKeys, "02/01/2006", nil).SetData(s, &stage.Log{}, "chk")
	assert.Equal(t, "11/12/2026", m.rows[0].date)
	assert.Equal(t, 10, m.widths(80)[colDate])
}

func TestMove(t *testing.T) {
	tests := []struct {
		name    string
		keys    []string
		wantRow int
		wantCol int
	}{
		{name: "starts on date of the top row", wantRow: 0, wantCol: colDate},
		{name: "j moves down", keys: []string{"j", "j"}, wantRow: 2, wantCol: colDate},
		{name: "k stops at top", keys: []string{"k"}, wantRow: 0, wantCol: colDate},
		{name: "G and g", keys: []string{"G"}, wantRow: 5, wantCol: colDate},
		{name: "g goes to top", keys: []string{"G", "g"}, wantRow: 0, wantCol: colDate},
		{name: "j stops at bottom", keys: []string{"G", "j"}, wantRow: 5, wantCol: colDate},
		{name: "l moves right", keys: []string{"l", "l"}, wantRow: 0, wantCol: colCategory},
		{name: "h stops at flag", keys: []string{"h", "h"}, wantRow: 0, wantCol: colFlag},
		{name: "l stops at cleared", keys: []string{"l", "l", "l", "l", "l", "l", "l"}, wantRow: 0, wantCol: colCleared},
		{name: "ctrl-d half page", keys: []string{"ctrl+d"}, wantRow: 2, wantCol: colDate},
		{name: "ctrl-u half page", keys: []string{"G", "ctrl+u"}, wantRow: 3, wantCol: colDate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk")
			x.m = x.m.SetSize(wideW, 6) // 5 rows: half page is 2
			x.keys(tt.keys...)
			assert.Equal(t, tt.wantRow, x.m.cur)
			assert.Equal(t, tt.wantCol, x.m.col)
		})
	}
}

func TestScrollKeepsCursorInView(t *testing.T) {
	x := newTM(t, "chk")
	x.m = x.m.SetSize(wideW, 4) // header and 3 lines
	x.keys("j", "j", "j")
	assert.Equal(t, 1, x.m.top)
	x.keys("j") // t4 ends December: the separator below it needs a line too
	assert.Equal(t, 3, x.m.top)
	x.keys("g")
	assert.Equal(t, 0, x.m.top)
}

func TestMonthSeparator(t *testing.T) {
	plain := func(s string) []string {
		return strings.Split(regexp.MustCompile("\x1b\\[[0-9;]*m").ReplaceAllString(s, ""), "\n")
	}
	tests := []struct {
		name string
		h    int
		keys []string
		want []string // each line after the header: its date or separator label
	}{
		{"between months", 8, nil, []string{
			"2026-12-11", "2026-12-10", "2026-12-09", "2026-12-05", "── December 2026", "2026-11-28", "2026-11-01",
		}},
		{"scrolled", 4, []string{"j", "j", "j", "j"}, []string{"2026-12-05", "── December 2026", "2026-11-28"}},
		{"last line", 6, nil, []string{"2026-12-11", "2026-12-10", "2026-12-09", "2026-12-05", "── December 2026"}},
		{"one-line page", 2, []string{"j", "j", "j", "j"}, []string{"2026-11-28"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := newTM(t, "chk")
			x.m = x.m.SetSize(wideW, tt.h)
			x.keys(tt.keys...)
			lines := plain(x.m.View(wideW, tt.h))
			var got []string
			for _, l := range lines[1:] {
				f := strings.Fields(l)
				switch {
				case len(f) == 0:
					got = append(got, "")
				case f[0] == "──":
					got = append(got, "── "+f[1]+" "+f[2])
				default:
					got = append(got, regexp.MustCompile(`\d{4}-\d\d-\d\d`).FindString(l))
				}
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestWidths(t *testing.T) {
	x := newTM(t, "chk")
	for _, width := range []int{20, 40, 58, 88, 140} {
		w := x.m.widths(width)
		total := gutter + numCols - 1
		for _, c := range w {
			assert.GreaterOrEqual(t, c, 0)
			total += c
		}
		if width >= 58 {
			assert.Equal(t, width, total, "columns fill width %d", width)
		}
	}
	wide := x.m.widths(140)
	assert.Equal(t, []int{24, 22}, []int{wide[colPayee], wide[colCategory]}, "extra width goes to memo")
	assert.Greater(t, wide[colMemo], 24)
	mid := x.m.widths(88)
	assert.InDelta(t, mid[colMemo], mid[colPayee], 1, "memo and payee shrink together")
	assert.Equal(t, 22, mid[colCategory], "category keeps its width")
	narrow := x.m.widths(58)
	assert.Equal(t, []int{6, 6, 9}, []int{narrow[colPayee], narrow[colMemo], narrow[colCategory]})
	between := x.m.widths(73)
	assert.Equal(t, []int{12, 12, 12}, []int{between[colPayee], between[colMemo], between[colCategory]},
		"category shrinks once memo and payee reach 12")
}

// writeBenchPlan writes a cache file with n transactions in one account.
func writeBenchPlan(t testing.TB, dir string, n int) {
	txs := make(map[string]any, n)
	for i := range n {
		id := fmt.Sprintf("t%05d", i)
		txs[id] = map[string]any{
			"id": id, "date": time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -i/10).Format(isoDate),
			"amount": -int64(i * 1010), "cleared": "cleared", "approved": true, "account_id": "chk",
			"payee_id": "grocer", "category_id": "groceries", "memo": "memo " + id,
		}
	}
	data, err := json.Marshal(map[string]any{
		"schema_version": 1, "plan_id": "bench", "server_knowledge": 1,
		"accounts":     map[string]any{"chk": map[string]any{"id": "chk", "name": "Checking", "on_budget": true}},
		"payees":       map[string]any{"grocer": map[string]any{"id": "grocer", "name": "Grocer"}},
		"transactions": txs,
	})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "bench.json"), data, 0o600))
}

func BenchmarkView10k(b *testing.B) {
	dir := b.TempDir()
	writeBenchPlan(b, dir, 10_000)
	s, err := store.Load(dir, "bench")
	require.NoError(b, err)
	m := New(testKeys, "", nil).SetSize(wideW, wideH).SetData(s, &stage.Log{}, "chk")
	require.Len(b, m.vis, 10_000)
	m.cur = 5_000
	b.ResetTimer()
	for range b.N {
		_ = m.View(wideW, wideH)
	}
}

func TestGoldenSplitsAndReconcile(t *testing.T) {
	tests := []struct {
		name string
		x    func(*tm) *tm
	}{
		{"split_expanded", func(x *tm) *tm { return x.at("t3", colDate).keys("enter", "j") }},
		{"split_new", func(x *tm) *tm { return withNew(t).keys("s") }},
		{"reconcile_prompt", func(x *tm) *tm { return x.keys("E").typeText("3500") }},
		{"reconcile_mismatch", func(x *tm) *tm { return x.keys("E").typeText("3500").keys("enter") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x := tt.x(newTM(t, "chk"))
			x.m = x.m.SetSize(wideW, 12)
			golden.Assert(t, tt.name, x.m.View(wideW, 12))
		})
	}
}
