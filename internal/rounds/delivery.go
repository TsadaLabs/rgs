package rounds

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

// A retry must query the ledger before sending any mutation.
func (e Engine) deliver(ctx context.Context, w *work) Result {
	for {
		result, again := e.attempt(ctx, w)
		if !again {
			return result
		}
	}
}

func (e Engine) attempt(ctx context.Context, w *work) (Result, bool) {
	q, s := w.request, w.session
	var receipt wallet.Receipt
	var balance int64
	var err error
	if !s.Demo {
		if e.Wallet == nil {
			return pending, false
		}
		if w.version > 1 {
			check := s.Request("status")
			check.ID = q.ID
			receipt, balance, err = e.Wallet.Call(ctx, check)
		}
		if w.version == 1 || err == nil && receipt.Status == "unknown" {
			receipt, balance, err = e.Wallet.Call(ctx, q)
		}
		if err != nil {
			e.retry(ctx, w, errors.Is(err, wallet.ErrBlocked))
			return pending, false
		}
	}
	tx, err := e.DB.Begin(ctx)
	if err != nil {
		return pending, false
	}
	defer tx.Rollback(context.Background())
	if s.Demo {
		receipt, balance, err = w.demo(ctx, tx)
		if err != nil {
			return pending, false
		}
	}
	tag, err := tx.Exec(ctx, "UPDATE wallet_operations SET status=$2, receipt=$3,due=NULL,escalated=($2='rejected' AND action!='bet') WHERE id=$1 AND version=$4 AND status='pending'", q.ID, receipt.Status, receipt, w.version)
	if err != nil || tag.RowsAffected() != 1 {
		return pending, false
	}
	if _, err = tx.Exec(ctx, "UPDATE delivery_attempts SET finished_at=clock_timestamp(),result=$2 WHERE operation=$1 AND attempt=$3", q.ID, receipt.Status, w.version); err != nil {
		return pending, false
	}
	if receipt.Status == "rejected" {
		if q.Action != "bet" {
			if flag(ctx, tx, w, "credit rejected") != nil {
				return pending, false
			}
			// Credit rejection does not discharge the operator's obligation.
			tx.Commit(ctx)
			return pending, false
		}
		code := "ERR_VAL"
		if receipt.Reason == "INSUFFICIENT_FUNDS" {
			code = "ERR_IPB"
		}
		return w.complete(ctx, tx, "BET_PENDING", "REJECTED", failure(400, code)), false
	}
	if q.Action == "refund" {
		return w.complete(ctx, tx, "REFUND_PENDING", "REFUNDED", failure(409, "REFUNDED")), false
	}
	if q.Action == "bet" {
		return e.confirm(ctx, tx, w, balance, "BET_PENDING")
	}
	if w.cmd.Action == "play" {
		if _, err = w.load(ctx, tx); err != nil {
			return pending, false
		}
	}
	return finish(ctx, tx, w, balance, "WIN_PENDING", "CLOSED"), false
}

func (e Engine) confirm(ctx context.Context, tx pgx.Tx, w *work, balance int64, from string) (Result, bool) {
	policy, err := w.load(ctx, tx)
	if err != nil {
		if from == "BET_PENDING" && errors.Is(err, damaged) && w.transition(ctx, tx, from, "HELD") == nil {
			tx.Commit(ctx)
		}
		return pending, false
	}
	to := "CLOSED"
	switch {
	case policy == "always" && w.round.Payout > 0:
		if w.transition(ctx, tx, from, "WIN_PENDING") != nil || w.operation(ctx, tx, "win", w.request.ID, w.round.Payout) != nil || tx.Commit(ctx) != nil {
			return pending, false
		}
		return Result{}, true
	case policy == "never" || w.round.Payout > 0:
		to = "OPEN"
		var seconds int
		if tx.QueryRow(ctx, "SELECT settle_seconds FROM operators WHERE id=$1", w.session.Operator).Scan(&seconds) != nil {
			return pending, false
		}
		if _, err = tx.Exec(ctx, "UPDATE rounds SET deadline=$2 WHERE id=$1", w.round.ID, e.now().Add(time.Duration(seconds)*time.Second)); err != nil {
			return pending, false
		}
	}
	return finish(ctx, tx, w, balance, from, to), false
}

func finish(ctx context.Context, tx pgx.Tx, w *work, balance int64, from, to string) Result {
	res := response{Balance: Balance{balance, w.session.Currency}}
	if w.cmd.Action == "play" {
		w.round.Active = to == "OPEN"
		res.Round = &w.round
	}
	return w.complete(ctx, tx, from, to, reply(200, res))
}

func (w *work) demo(ctx context.Context, tx pgx.Tx) (wallet.Receipt, int64, error) {
	var n int64
	q := w.request
	err := tx.QueryRow(ctx, "SELECT demo_balance FROM game_sessions WHERE ref=$1 AND demo FOR UPDATE", w.session.Ref).Scan(&n)
	if err != nil {
		return wallet.Receipt{}, 0, err
	}
	if q.Action == "bet" {
		if n < w.units {
			return wallet.Receipt{ID: q.ID, Status: "rejected", Reason: "INSUFFICIENT_FUNDS"}, n, nil
		}
		n -= w.units
	} else {
		n += w.units
	}
	amount, err := money.Format(n, 2)
	if err != nil {
		return wallet.Receipt{}, 0, err
	}
	_, err = tx.Exec(ctx, "UPDATE game_sessions SET demo_balance=$1 WHERE ref=$2", n, w.session.Ref)
	return wallet.Receipt{ID: q.ID, Status: "applied", Reference: "demo-" + q.ID, Balance: amount, Currency: q.Currency}, n, err
}
