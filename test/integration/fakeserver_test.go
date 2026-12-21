//go:build integration

package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jamessimas/ynab-cli/internal/ynab"
)

const fakeToken = "test-token-not-real"

// request is one request the fake server received.
type request struct {
	Method, Path string // Path includes the query
	Body         string
}

// versioned is an entity and the server knowledge at its last change.
type versioned[T any] struct {
	v T
	k int64
}

// fakeServer is a stateful YNAB API for one plan: GET /plans, full and
// delta GET /plans/{id}, and POST, PATCH and DELETE of transactions. Every
// write bumps the server knowledge; deltas return entities changed since
// last_knowledge_of_server, deletions included.
type fakeServer struct {
	*httptest.Server
	t *testing.T

	mu        sync.Mutex
	planID    string
	knowledge int64
	nextID    int
	requests  []request
	failPatch bool // PATCH answers 400

	accounts   map[string]versioned[ynab.Account]
	payees     map[string]versioned[ynab.Payee]
	groups     map[string]versioned[ynab.CategoryGroup]
	categories map[string]versioned[ynab.Category]
	txs        map[string]versioned[ynab.Transaction]
	subs       map[string]versioned[ynab.SubTransaction]
}

// newFakeServer serves p at server knowledge k.
func newFakeServer(t *testing.T, p ynab.PlanDetail, k int64) *fakeServer {
	f := &fakeServer{t: t, planID: p.ID, knowledge: k}
	f.accounts = seed(p.Accounts, k, func(a ynab.Account) string { return a.ID })
	f.payees = seed(p.Payees, k, func(x ynab.Payee) string { return x.ID })
	f.groups = seed(p.CategoryGroups, k, func(g ynab.CategoryGroup) string { return g.ID })
	f.categories = seed(p.Categories, k, func(c ynab.Category) string { return c.ID })
	f.txs = seed(p.Transactions, k, func(x ynab.Transaction) string { return x.ID })
	f.subs = seed(p.SubTransactions, k, func(s ynab.SubTransaction) string { return s.ID })
	f.Server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.Close)
	return f
}

func seed[T any](list []T, k int64, id func(T) string) map[string]versioned[T] {
	out := make(map[string]versioned[T], len(list))
	for _, v := range list {
		out[id(v)] = versioned[T]{v, k}
	}
	return out
}

// since returns the entities changed after k, sorted by id; a full load
// (k < 0) leaves deleted ones out.
func since[T any](m map[string]versioned[T], k int64, deleted func(T) bool) []T {
	out := []T{}
	for _, id := range slices.Sorted(maps.Keys(m)) {
		e := m[id]
		if (k < 0 && !deleted(e.v)) || (k >= 0 && e.k > k) {
			out = append(out, e.v)
		}
	}
	return out
}

// Requests returns the requests received so far.
func (f *fakeServer) Requests() []request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.requests)
}

// setFailPatch makes PATCH answer 400, or not.
func (f *fakeServer) setFailPatch(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failPatch = v
}

// tx returns the server's copy of transaction id.
func (f *fakeServer) tx(id string) (ynab.Transaction, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.txs[id]
	return e.v, ok
}

// remote applies a change made elsewhere (another device) to the plan.
func (f *fakeServer) remote(change func(f *fakeServer)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.knowledge++
	change(f)
}

// putTx stores t as changed now. The caller holds mu.
func (f *fakeServer) putTx(t ynab.Transaction) {
	t.SubTransactions = nil
	f.txs[t.ID] = versioned[ynab.Transaction]{t, f.knowledge}
}

func (f *fakeServer) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests = append(f.requests, request{r.Method, r.URL.RequestURI(), string(body)})
	w.Header().Set("X-Rate-Limit", fmt.Sprintf("%d/200", len(f.requests)))
	if r.Header.Get("Authorization") != "Bearer "+fakeToken {
		writeError(w, http.StatusUnauthorized, "401", "unauthorized", "Unauthorized")
		return
	}
	plan := "/plans/" + f.planID
	txPath := plan + "/transactions"
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/plans":
		writeData(w, map[string]any{"plans": []ynab.PlanSummary{{ID: f.planID, Name: "Test plan"}}})
	case r.Method == http.MethodGet && r.URL.Path == plan:
		f.getPlan(w, r)
	case r.Method == http.MethodPost && r.URL.Path == txPath:
		f.create(w, body)
	case r.Method == http.MethodPatch && r.URL.Path == txPath:
		f.update(w, body)
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, txPath+"/"):
		f.delete(w, strings.TrimPrefix(r.URL.Path, txPath+"/"))
	default:
		writeError(w, http.StatusNotFound, "404.1", "not_found", "no route "+r.Method+" "+r.URL.Path)
	}
}

func (f *fakeServer) getPlan(w http.ResponseWriter, r *http.Request) {
	k := int64(-1)
	if v := r.URL.Query().Get("last_knowledge_of_server"); v != "" {
		k, _ = strconv.ParseInt(v, 10, 64)
	}
	p := ynab.PlanDetail{
		ID:              f.planID,
		Name:            "Test plan",
		Accounts:        since(f.accounts, k, func(a ynab.Account) bool { return a.Deleted }),
		Payees:          since(f.payees, k, func(x ynab.Payee) bool { return x.Deleted }),
		CategoryGroups:  since(f.groups, k, func(g ynab.CategoryGroup) bool { return g.Deleted }),
		Categories:      since(f.categories, k, func(c ynab.Category) bool { return c.Deleted }),
		Months:          []ynab.Month{},
		Transactions:    since(f.txs, k, func(x ynab.Transaction) bool { return x.Deleted }),
		SubTransactions: since(f.subs, k, func(s ynab.SubTransaction) bool { return s.Deleted }),
	}
	writeData(w, map[string]any{"plan": p, "server_knowledge": f.knowledge})
}

// payeeFor returns the id of the payee named name, creating it if needed.
func (f *fakeServer) payeeFor(name string) string {
	for id, p := range f.payees {
		if p.v.Name == name && !p.v.Deleted {
			return id
		}
	}
	id := f.newID("payee")
	f.payees[id] = versioned[ynab.Payee]{ynab.Payee{ID: id, Name: name}, f.knowledge}
	return id
}

func (f *fakeServer) newID(kind string) string {
	f.nextID++
	return fmt.Sprintf("%s-%d", kind, f.nextID)
}

func (f *fakeServer) create(w http.ResponseWriter, body []byte) {
	var req struct {
		Transactions []ynab.SaveTransaction `json:"transactions"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "400", "bad_request", err.Error())
		return
	}
	f.knowledge++
	var out []ynab.Transaction
	for _, s := range req.Transactions {
		t := ynab.Transaction{ID: f.newID("tx")}
		f.apply(&t, s, nil)
		for _, ss := range s.SubTransactions {
			sub := ynab.SubTransaction{ID: f.newID("sub"), TransactionID: t.ID, Amount: ss.Amount}
			setStr(&sub.CategoryID, ss.CategoryID)
			setStr(&sub.Memo, ss.Memo)
			setStr(&sub.PayeeID, ss.PayeeID)
			if ss.PayeeName != nil {
				sub.PayeeID = f.payeeFor(*ss.PayeeName)
			}
			f.subs[sub.ID] = versioned[ynab.SubTransaction]{sub, f.knowledge}
			t.SubTransactions = append(t.SubTransactions, sub)
		}
		out = append(out, t)
		f.putTx(t)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{"transactions": out, "server_knowledge": f.knowledge}})
}

func (f *fakeServer) update(w http.ResponseWriter, body []byte) {
	if f.failPatch {
		writeError(w, http.StatusBadRequest, "400", "bad_request", "patch refused by test")
		return
	}
	var req struct {
		Transactions []ynab.SaveTransactionWithID `json:"transactions"`
	}
	var raw struct {
		Transactions []map[string]json.RawMessage `json:"transactions"`
	}
	if json.Unmarshal(body, &req) != nil || json.Unmarshal(body, &raw) != nil {
		writeError(w, http.StatusBadRequest, "400", "bad_request", "bad body")
		return
	}
	f.knowledge++
	var out []ynab.Transaction
	for i, s := range req.Transactions {
		e, ok := f.txs[s.ID]
		if !ok || e.v.Deleted {
			writeError(w, http.StatusNotFound, "404.2", "resource_not_found", "no transaction "+s.ID)
			return
		}
		if f.isSplit(s.ID) && (s.SubTransactions != nil || s.Amount != nil || s.Date != nil || s.CategoryID != nil) {
			f.t.Errorf("PATCH changes the lines, amount, date or category of split %s", s.ID)
		}
		t := e.v
		f.apply(&t, s.SaveTransaction, raw.Transactions[i])
		f.putTx(t)
		out = append(out, t)
	}
	writeData(w, map[string]any{"transactions": out, "server_knowledge": f.knowledge})
}

// apply sets the fields present in s on t. raw holds the request's keys,
// to tell an explicit null flag from an absent one.
func (f *fakeServer) apply(t *ynab.Transaction, s ynab.SaveTransaction, raw map[string]json.RawMessage) {
	setStr(&t.AccountID, s.AccountID)
	setStr(&t.Date, s.Date)
	if s.Amount != nil {
		t.Amount = *s.Amount
	}
	setStr(&t.PayeeID, s.PayeeID)
	if s.PayeeName != nil {
		t.PayeeID = f.payeeFor(*s.PayeeName)
	}
	setStr(&t.CategoryID, s.CategoryID)
	setStr(&t.Memo, s.Memo)
	setStr(&t.Cleared, s.Cleared)
	if s.Approved != nil {
		t.Approved = *s.Approved
	}
	if s.FlagColor != nil {
		t.FlagColor = string(*s.FlagColor)
	} else if _, ok := raw["flag_color"]; ok {
		t.FlagColor = ""
	}
	if t.Cleared == "" {
		t.Cleared = ynab.ClearedUncleared
	}
}

func (f *fakeServer) delete(w http.ResponseWriter, id string) {
	e, ok := f.txs[id]
	if !ok || e.v.Deleted {
		writeError(w, http.StatusNotFound, "404.2", "resource_not_found", "no transaction "+id)
		return
	}
	f.knowledge++
	e.v.Deleted = true
	f.putTx(e.v)
	writeData(w, map[string]any{"transaction": e.v, "server_knowledge": f.knowledge})
}

// isSplit reports whether transaction id has lines. The caller holds mu.
func (f *fakeServer) isSplit(id string) bool {
	for _, s := range f.subs {
		if s.v.TransactionID == id && !s.v.Deleted {
			return true
		}
	}
	return false
}

func setStr(dst *string, v *string) {
	if v != nil {
		*dst = *v
	}
}

func writeData(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{"data": data})
}

func writeError(w http.ResponseWriter, status int, id, name, detail string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"id": id, "name": name, "detail": detail}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
