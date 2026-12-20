// Package sync pushes staged edits to YNAB and then pulls deltas into the
// store.
package sync

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jamessimas/ynab-cli/internal/stage"
	"github.com/jamessimas/ynab-cli/internal/store"
	"github.com/jamessimas/ynab-cli/internal/ynab"
)

// Client is the part of *ynab.Client that sync uses.
type Client interface {
	GetPlan(ctx context.Context, planID string, since *int64) (ynab.PlanDetail, int64, error)
	CreateTransactions(ctx context.Context, planID string, txns []ynab.SaveTransaction) ([]ynab.Transaction, int64, error)
	UpdateTransactions(ctx context.Context, planID string, txns []ynab.SaveTransactionWithID) ([]ynab.Transaction, int64, error)
	DeleteTransaction(ctx context.Context, planID, id string) error
	RateLimit() (used, limit int)
}

var _ Client = (*ynab.Client)(nil)

// Result counts what a push or refresh did.
type Result struct {
	Created, Updated, Deleted int // transactions written
	Failed                    int // ops left staged with Err set
	RateUsed, RateLimit       int // last X-Rate-Limit seen; zero if none
}

// Push squashes the log and sends one POST of creates, one PATCH of updates
// and one DELETE per deleted transaction. Ops of successful requests, and
// ops that need no request, leave the log. Ops of failed requests stay with
// Err set to the request's error, and the returned error joins those errors.
// Once a request is rate limited, the rest are not sent and fail with the
// same error. The caller saves the log afterwards.
func Push(ctx context.Context, c Client, planID string, log *stage.Log) (Result, error) {
	b := stage.Squash(log)
	var res Result
	done := make(map[int]bool) // op index -> leaves the log
	failed := make(map[int]string)
	var errs []error
	var limited error

	// send runs one request unless rate limited, and records its outcome.
	send := func(ops []int, n int, call func() error) int {
		err := limited
		if err == nil {
			err = call()
		}
		if err == nil {
			for _, i := range ops {
				done[i] = true
			}
			return n
		}
		if limited == nil {
			errs = append(errs, err)
			if errors.Is(err, ynab.ErrRateLimited) {
				limited = err
			}
		}
		for _, i := range ops {
			failed[i] = err.Error()
		}
		return 0
	}

	for _, i := range b.Noops {
		done[i] = true
	}
	if len(b.Creates) > 0 {
		res.Created = send(slices.Concat(b.CreateOps...), len(b.Creates), func() error {
			_, _, err := c.CreateTransactions(ctx, planID, b.Creates)
			return wrap("create transactions", err)
		})
	}
	if len(b.Updates) > 0 {
		res.Updated = send(slices.Concat(b.UpdateOps...), len(b.Updates), func() error {
			_, _, err := c.UpdateTransactions(ctx, planID, b.Updates)
			return wrap("update transactions", err)
		})
	}
	for k, id := range b.Deletes {
		res.Deleted += send(b.DeleteOps[k], 1, func() error {
			return wrap("delete transaction", c.DeleteTransaction(ctx, planID, id))
		})
	}

	// Rebuild the log from the ops that stay, in their original order.
	// Clear keeps the local id counter, and Append keeps each op's id.
	ops := log.Ops()
	log.Clear()
	for i, op := range ops {
		if done[i] {
			continue
		}
		if msg, ok := failed[i]; ok {
			op.Err = msg
			res.Failed++
		}
		log.Append(op)
	}

	res.RateUsed, res.RateLimit = c.RateLimit()
	return res, errors.Join(errs...)
}

// Pull fetches changes since the store's server knowledge (a full load when
// it is zero), merges them into the store and saves the store to cacheDir.
func Pull(ctx context.Context, c Client, s *store.Store, cacheDir string) error {
	var since *int64
	if s.ServerKnowledge != 0 {
		since = &s.ServerKnowledge
	}
	p, sk, err := c.GetPlan(ctx, s.PlanID, since)
	if err != nil {
		return wrap("pull plan", err)
	}
	s.Merge(p, sk)
	return s.Save(cacheDir)
}

// Refresh pushes the log and then pulls deltas, so staged edits win over
// remote changes to the same transactions. A failed push does not stop the
// pull unless the push was rate limited. The result's rate-limit numbers
// are read after the pull.
func Refresh(ctx context.Context, c Client, log *stage.Log, s *store.Store, cacheDir string) (Result, error) {
	res, pushErr := Push(ctx, c, s.PlanID, log)
	if errors.Is(pushErr, ynab.ErrRateLimited) {
		return res, pushErr
	}
	pullErr := Pull(ctx, c, s, cacheDir)
	res.RateUsed, res.RateLimit = c.RateLimit()
	return res, errors.Join(pushErr, pullErr)
}

func wrap(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}
