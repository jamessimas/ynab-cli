package fuzzy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var payees = []string{
	"Grocer",
	"Big Grocery Outlet",
	"Employer",
	"Transfer : Savings",
	"Transfer : Checking",
	"Gas & Go",
	"Target",
}

var categories = []string{
	"Bills: Electric",
	"Everyday: Groceries",
	"Everyday: Gas",
	"Inflow: Ready to Assign",
	"Savings: Emergency fund",
}

func labels(items []string, rs []Result) []string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = items[r.Index]
	}
	return out
}

func TestMatchOrder(t *testing.T) {
	tests := []struct {
		name  string
		items []string
		query string
		want  []string
	}{
		{"empty query keeps order", payees[:3], "", payees[:3]},
		{"prefix beats inner word, short beats long", payees, "gro", []string{"Grocer", "Big Grocery Outlet"}},
		{"case is ignored", payees, "GROCER", []string{"Grocer", "Big Grocery Outlet"}},
		{"word starts win", payees, "ts", []string{"Transfer : Savings", "Transfer : Checking"}},
		{"word start beats run", payees, "go", []string{"Gas & Go", "Grocer", "Big Grocery Outlet"}},
		{"transfer by account", payees, "tr ch", []string{"Transfer : Checking"}},
		{"subsequence across words", categories, "egro", []string{"Everyday: Groceries"}},
		{"group then category", categories, "ev gas", []string{"Everyday: Gas"}},
		{"word start beats scattered", categories, "rta", []string{"Inflow: Ready to Assign"}},
		{"word starts, then shorter", categories, "eg", []string{"Everyday: Gas", "Everyday: Groceries", "Savings: Emergency fund", "Inflow: Ready to Assign"}},
		{"no match", payees, "xyz", []string{}},
		{"runes out of order", payees, "regorc", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, labels(tt.items, Match(tt.query, tt.items)))
		})
	}
}

func TestMatchScores(t *testing.T) {
	rs := Match("gr", []string{"Grocer", "Big Grocery", "Ogre"})
	assert.Len(t, rs, 3)
	assert.Equal(t, 0, rs[0].Index)
	assert.Greater(t, rs[0].Score, rs[2].Score, "word start beats inner match")
	assert.Equal(t, []Result{{Index: 0}, {Index: 1}}, Match("", []string{"a", "b"}))
}
