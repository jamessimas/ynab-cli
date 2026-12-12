// Package money parses and formats YNAB milliunit amounts (1.00 = 1000).
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Milli is an amount in YNAB milliunits.
type Milli int64

// Format renders m with two decimals, thousands separators and a leading
// "-" for negatives, e.g. -1,234.50. Milliunits beyond cents are rounded
// half away from zero.
func Format(m Milli) string {
	// Work in uint64 so that negating the minimum int64 cannot overflow.
	u := uint64(m)
	if m < 0 {
		u = -u
	}
	cents := (u + 5) / 10

	whole := strconv.FormatUint(cents/100, 10)
	var b strings.Builder
	if m < 0 && cents != 0 {
		b.WriteByte('-')
	}
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	fmt.Fprintf(&b, ".%02d", cents%100)
	return b.String()
}

// Parse reads an amount such as 12, 12.3, 12.34, 1,234.56, -5 or +5.
// Up to three decimals are allowed. Thousands separators, if used, must
// group digits in threes. Surrounding spaces are ignored.
func Parse(s string) (Milli, error) {
	orig := s
	s = strings.TrimSpace(s)
	sign := ""
	if s != "" && (s[0] == '-' || s[0] == '+') {
		sign, s = s[:1], s[1:]
	}

	intPart, frac, hasDot := strings.Cut(s, ".")
	if hasDot && (frac == "" || len(frac) > 3 || !digits(frac)) {
		return 0, fmt.Errorf("invalid amount %q: decimals must be 1 to 3 digits", orig)
	}
	if intPart == "" && !hasDot {
		return 0, fmt.Errorf("invalid amount %q: no digits", orig)
	}
	intDigits, err := ungroup(intPart)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: %w", orig, err)
	}

	frac += strings.Repeat("0", 3-len(frac))
	n, err := strconv.ParseInt(sign+intDigits+frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: out of range", orig)
	}
	return Milli(n), nil
}

// ungroup validates an integer part, with or without thousands separators,
// and returns its digits.
func ungroup(s string) (string, error) {
	if !strings.Contains(s, ",") {
		if !digits(s) {
			return "", errors.New("not a number")
		}
		return s, nil
	}
	groups := strings.Split(s, ",")
	for i, g := range groups {
		if !digits(g) || g == "" || len(g) > 3 || (i > 0 && len(g) != 3) {
			return "", errors.New("misplaced thousands separator")
		}
	}
	return strings.Join(groups, ""), nil
}

// digits reports whether s contains only ASCII digits. The empty string
// counts as digits.
func digits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// SplitFlow splits a signed amount into the register's Outflow and Inflow
// columns. Both results are zero or positive; at most one is non-zero.
func SplitFlow(m Milli) (outflow, inflow Milli) {
	if m < 0 {
		return -m, 0
	}
	return 0, m
}

// FromFlow combines the Outflow and Inflow columns into a signed amount;
// outflow is stored as negative.
func FromFlow(outflow, inflow Milli) Milli {
	return inflow - outflow
}
