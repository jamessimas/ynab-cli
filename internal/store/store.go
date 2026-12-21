// Package store holds a plan's data in memory, with indexes by id, sorted
// queries and balances. It knows data only: no HTTP, no UI.
package store

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/jamessimas/ynab-cli/internal/money"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// Store is the in-memory plan. Entities are keyed by id; months are keyed by
// "yyyy-mm". Deleted entities are never kept. A transaction's
// subtransactions live in its SubTransactions field.
type Store struct {
	PlanID          string
	ServerKnowledge int64

	accounts     map[string]ynab.Account
	payees       map[string]ynab.Payee
	groups       map[string]ynab.CategoryGroup
	categories   map[string]ynab.Category
	months       map[string]ynab.Month
	transactions map[string]ynab.Transaction
}

// Group is a category group with its categories, sorted by name.
type Group struct {
	ynab.CategoryGroup
	Categories []ynab.Category
}

// FromPlan builds a store from a full plan export and the server knowledge
// it reflects.
func FromPlan(p ynab.PlanDetail, sk int64) *Store {
	s := &Store{
		PlanID:          p.ID,
		ServerKnowledge: sk,
		accounts:        make(map[string]ynab.Account, len(p.Accounts)),
		payees:          make(map[string]ynab.Payee, len(p.Payees)),
		groups:          make(map[string]ynab.CategoryGroup, len(p.CategoryGroups)),
		categories:      make(map[string]ynab.Category, len(p.Categories)),
		months:          make(map[string]ynab.Month, len(p.Months)),
		transactions:    make(map[string]ynab.Transaction, len(p.Transactions)),
	}
	for _, a := range p.Accounts {
		if !a.Deleted {
			s.accounts[a.ID] = a
		}
	}
	for _, py := range p.Payees {
		if !py.Deleted {
			s.payees[py.ID] = py
		}
	}
	for _, g := range p.CategoryGroups {
		if !g.Deleted {
			s.groups[g.ID] = g
		}
	}
	for _, c := range p.Categories {
		if !c.Deleted {
			s.categories[c.ID] = c
		}
	}
	for _, m := range p.Months {
		if !m.Deleted {
			m.Categories = liveCategories(m.Categories)
			s.months[monthKey(m.Month)] = m
		}
	}

	subs := make(map[string][]ynab.SubTransaction)
	for _, st := range p.SubTransactions {
		if !st.Deleted {
			subs[st.TransactionID] = append(subs[st.TransactionID], st)
		}
	}
	for _, t := range p.Transactions {
		if !t.Deleted {
			t.SubTransactions = subs[t.ID]
			s.transactions[t.ID] = t
		}
	}
	return s
}

// Accounts returns open accounts sorted by name. Closed accounts are
// excluded.
func (s *Store) Accounts() []ynab.Account {
	out := make([]ynab.Account, 0, len(s.accounts))
	for _, a := range s.accounts {
		if !a.Closed {
			out = append(out, a)
		}
	}
	slices.SortFunc(out, func(a, b ynab.Account) int {
		return byName(a.Name, b.Name, a.ID, b.ID)
	})
	return out
}

// Transactions returns the transactions of an account, or of all accounts
// when accountID is empty, sorted by date descending and then by id.
func (s *Store) Transactions(accountID string) []ynab.Transaction {
	var out []ynab.Transaction
	for _, t := range s.transactions {
		if accountID == "" || t.AccountID == accountID {
			t.SubTransactions = slices.Clone(t.SubTransactions)
			out = append(out, t)
		}
	}
	slices.SortFunc(out, func(a, b ynab.Transaction) int {
		return cmp.Or(strings.Compare(b.Date, a.Date), strings.Compare(a.ID, b.ID))
	})
	return out
}

// Payees returns all payees, transfer payees included, sorted by name.
func (s *Store) Payees() []ynab.Payee {
	out := make([]ynab.Payee, 0, len(s.payees))
	for _, p := range s.payees {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b ynab.Payee) int {
		return byName(a.Name, b.Name, a.ID, b.ID)
	})
	return out
}

// Categories returns category groups sorted by name, each with its
// categories sorted by name. Hidden and internal entries are included; the
// caller filters them.
func (s *Store) Categories() []Group {
	byGroup := make(map[string][]ynab.Category, len(s.groups))
	for _, c := range s.categories {
		byGroup[c.CategoryGroupID] = append(byGroup[c.CategoryGroupID], c)
	}
	out := make([]Group, 0, len(s.groups))
	for _, g := range s.groups {
		cats := byGroup[g.ID]
		slices.SortFunc(cats, func(a, b ynab.Category) int {
			return byName(a.Name, b.Name, a.ID, b.ID)
		})
		out = append(out, Group{CategoryGroup: g, Categories: cats})
	}
	slices.SortFunc(out, func(a, b Group) int {
		return byName(a.Name, b.Name, a.ID, b.ID)
	})
	return out
}

// Month returns the plan month for ym ("yyyy-mm") and whether it exists.
func (s *Store) Month(ym string) (ynab.Month, bool) {
	m, ok := s.months[ym]
	m.Categories = slices.Clone(m.Categories)
	return m, ok
}

// Months returns the keys ("yyyy-mm") of the plan months held, oldest
// first.
func (s *Store) Months() []string {
	return slices.Sorted(maps.Keys(s.months))
}

// Balances returns the cleared, uncleared and working balances of an
// account (all accounts when accountID is empty), computed from its
// transactions. Reconciled counts as cleared.
func (s *Store) Balances(accountID string) (cleared, uncleared, working money.Milli) {
	for _, t := range s.transactions {
		if accountID != "" && t.AccountID != accountID {
			continue
		}
		if t.Cleared == ynab.ClearedUncleared {
			uncleared += money.Milli(t.Amount)
		} else {
			cleared += money.Milli(t.Amount)
		}
	}
	return cleared, uncleared, cleared + uncleared
}

// monthKey turns an API month ("2026-12-01") into "2026-12".
func monthKey(month string) string {
	if len(month) >= 7 {
		return month[:7]
	}
	return month
}

func liveCategories(cs []ynab.Category) []ynab.Category {
	out := make([]ynab.Category, 0, len(cs))
	for _, c := range cs {
		if !c.Deleted {
			out = append(out, c)
		}
	}
	return out
}

// byName orders case-insensitively by name, then by name, then by id, so
// the order is stable.
func byName(aName, bName, aID, bID string) int {
	return cmp.Or(
		strings.Compare(strings.ToLower(aName), strings.ToLower(bName)),
		strings.Compare(aName, bName),
		strings.Compare(aID, bID),
	)
}

// Merge applies a delta plan export to the store and then sets
// ServerKnowledge to sk. Every entity is upserted by id; entities marked
// Deleted are removed. Subtransactions are merged by id into their parent's
// set, so a delta that changes one line of a split keeps the others, and a
// replaced split (old lines deleted, new lines created) ends with exactly the
// new lines. Subtransactions whose parent is not in the store are ignored.
// Applying the same delta twice gives the same store.
func (s *Store) Merge(p ynab.PlanDetail, sk int64) {
	upsert(s.accounts, p.Accounts, func(a ynab.Account) (string, bool) { return a.ID, a.Deleted })
	upsert(s.payees, p.Payees, func(py ynab.Payee) (string, bool) { return py.ID, py.Deleted })
	upsert(s.groups, p.CategoryGroups, func(g ynab.CategoryGroup) (string, bool) { return g.ID, g.Deleted })
	upsert(s.categories, p.Categories, func(c ynab.Category) (string, bool) { return c.ID, c.Deleted })

	for _, m := range p.Months {
		key := monthKey(m.Month)
		if m.Deleted {
			delete(s.months, key)
			continue
		}
		cats := slices.Clone(s.months[key].Categories)
		m.Categories = mergeByID(cats, m.Categories,
			func(c ynab.Category) (string, bool) { return c.ID, c.Deleted })
		s.months[key] = m
	}

	for _, t := range p.Transactions {
		if t.Deleted {
			delete(s.transactions, t.ID)
			continue
		}
		// The export carries subtransactions in a separate list; keep the
		// set already held and merge the delta's lines below.
		t.SubTransactions = slices.Clone(s.transactions[t.ID].SubTransactions)
		s.transactions[t.ID] = t
	}
	subs := make(map[string][]ynab.SubTransaction)
	for _, st := range p.SubTransactions {
		subs[st.TransactionID] = append(subs[st.TransactionID], st)
	}
	for id, delta := range subs {
		t, ok := s.transactions[id]
		if !ok {
			continue
		}
		t.SubTransactions = mergeByID(slices.Clone(t.SubTransactions), delta,
			func(st ynab.SubTransaction) (string, bool) { return st.ID, st.Deleted })
		s.transactions[id] = t
	}

	s.ServerKnowledge = sk
}

// upsert stores each live entity under its id and removes deleted ones.
func upsert[T any](m map[string]T, delta []T, key func(T) (id string, deleted bool)) {
	for _, v := range delta {
		id, deleted := key(v)
		if deleted {
			delete(m, id)
		} else {
			m[id] = v
		}
	}
}

// mergeByID applies delta to list by id: changed entries are replaced in
// place, new ones appended, deleted ones removed. The result is nil when
// empty, matching a transaction without subtransactions.
func mergeByID[T any](list, delta []T, key func(T) (id string, deleted bool)) []T {
	for _, v := range delta {
		id, deleted := key(v)
		i := slices.IndexFunc(list, func(e T) bool { e2, _ := key(e); return e2 == id })
		switch {
		case deleted && i >= 0:
			list = slices.Delete(list, i, i+1)
		case deleted:
		case i >= 0:
			list[i] = v
		default:
			list = append(list, v)
		}
	}
	if len(list) == 0 {
		return nil
	}
	return list
}

// Clone returns a copy of the store that can be merged into without
// changing s. Merge never mutates an entity's slices in place, so copying
// the maps is enough.
func (s *Store) Clone() *Store {
	return &Store{
		PlanID:          s.PlanID,
		ServerKnowledge: s.ServerKnowledge,
		accounts:        maps.Clone(s.accounts),
		payees:          maps.Clone(s.payees),
		groups:          maps.Clone(s.groups),
		categories:      maps.Clone(s.categories),
		months:          maps.Clone(s.months),
		transactions:    maps.Clone(s.transactions),
	}
}
