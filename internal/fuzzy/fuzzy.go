// Package fuzzy ranks strings by how well a typed query matches them as a
// case-insensitive subsequence, for the payee and category pickers.
package fuzzy

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// Result is one matching item: its index in the input and its score.
// Higher scores are better matches.
type Result struct {
	Index int
	Score int
}

// Scoring weights. Matching at word starts and in runs beats scattered
// matches; gaps and a late first match cost a little.
const (
	matchPoints      = 1
	consecutiveBonus = 4
	wordStartBonus   = 6
	maxGapPenalty    = 3
	maxLeadPenalty   = 3
)

// Match returns the items that contain every rune of query in order,
// ignoring case, best first. Ties go to the shorter item, then to the
// earlier one. An empty query matches every item with score 0, in order.
func Match(query string, items []string) []Result {
	q := []rune(strings.ToLower(query))
	out := make([]Result, 0, len(items))
	for i, it := range items {
		if s, ok := score(q, []rune(strings.ToLower(it))); ok {
			out = append(out, Result{Index: i, Score: s})
		}
	}
	if len(q) == 0 {
		return out
	}
	slices.SortStableFunc(out, func(a, b Result) int {
		return cmp.Or(
			cmp.Compare(b.Score, a.Score),
			cmp.Compare(len(items[a.Index]), len(items[b.Index])),
		)
	})
	return out
}

// score returns the best score of q in s over every place the first rune
// matches, and false when q is not a subsequence of s.
func score(q, s []rune) (int, bool) {
	if len(q) == 0 {
		return 0, true
	}
	best, found := 0, false
	for start, r := range s {
		if r != q[0] {
			continue
		}
		if v, ok := scoreFrom(q, s, start); ok && (!found || v > best) {
			best, found = v, true
		}
	}
	return best, found
}

// scoreFrom matches q greedily in s starting at s[start].
func scoreFrom(q, s []rune, start int) (int, bool) {
	total, qi, prev := -min(start, maxLeadPenalty), 0, -1
	for i := start; i < len(s) && qi < len(q); i++ {
		if s[i] != q[qi] {
			continue
		}
		total += matchPoints
		if i == 0 || isBoundary(s[i-1]) {
			total += wordStartBonus
		}
		if prev >= 0 {
			if i == prev+1 {
				total += consecutiveBonus
			} else {
				total -= min(i-prev-1, maxGapPenalty)
			}
		}
		prev = i
		qi++
	}
	return total, qi == len(q)
}

// isBoundary reports whether a rune ends a word, so the next rune starts one.
func isBoundary(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}
