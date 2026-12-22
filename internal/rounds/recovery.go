package rounds

import (
	"context"
	"crypto/rand"
	"errors"
	jitter "math/rand/v2"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/sessions"
)

func flag(ctx context.Context, tx pgx.Tx, w *work, reason string) error {
	_, err := tx.Exec(ctx, `INSERT INTO cases(operator,operation,reason) VALUES($1,$2,$3)
 ON CONFLICT(operator,operation) DO UPDATE SET resolved=false,reason=excluded.reason,checked_at=now()`, w.session.Operator, w.request.ID, reason)
	return err
}
func (e Engine) retry(ctx context.Context, w *work, blocked bool) {
	tx, err := e.DB.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(context.Background())
	delay := time.Second << min(8, w.version-1)
	due := e.now().Add(delay + jitter.N(delay))
	var escalated bool
	err = tx.QueryRow(ctx, `UPDATE wallet_operations SET due=CASE WHEN $3 THEN NULL ELSE $4::timestamptz END,
 escalated=($3 OR version>=8 OR created_at<=now()-interval '10 minutes')
 WHERE id=$1 AND version=$2 AND status='pending' RETURNING escalated`, w.request.ID, w.version, blocked, due).Scan(&escalated)
	if err != nil {
		return
	}
	reason := "unknown"
	if blocked {
		reason = "blocked"
	}
	if escalated && flag(ctx, tx, w, reason) != nil {
		return
	}
	if _, err = tx.Exec(ctx, `UPDATE delivery_attempts SET finished_at=clock_timestamp(),result=$3 WHERE operation=$1 AND attempt=$2`, w.request.ID, w.version, reason); err == nil {
		tx.Commit(ctx)
	}
}

// Reconstruct the exact operation, including the original wallet session.
// The unfinished command belongs to play for automatic credits and refunds.
func restore(ctx context.Context, tx pgx.Tx, id string) (work, error) {
	var w work
	s, r := &w.session, &w.round
	var action, bet string
	var disclosed bool
	err := tx.QueryRow(ctx, `SELECT s.ref,s.operator,s.demo,s.player,s.external_id,s.game,s.digest,s.currency,
 r.id,r.mode,r.amount,r.payout,o.action,o.units,coalesce(o.bet_id,''),o.version,c.key,
 EXISTS(SELECT FROM commands p WHERE p.round_id=r.id AND p.http_status=200)
 FROM wallet_operations o JOIN rounds r ON r.id=o.round_id JOIN game_sessions s ON s.ref=r.session_ref
 JOIN commands c ON c.round_id=r.id AND c.response IS NULL WHERE o.id=$1`, id).Scan(
		&s.Ref, &s.Operator, &s.Demo, &s.Player, &s.External, &s.Game, &s.Digest, &s.Currency, &r.ID, &r.Mode, &r.Amount, &r.Payout, &action, &w.units, &bet, &w.version, &w.cmd.Key, &disclosed)
	if err != nil {
		return w, err
	}
	w.cmd.Action = "play"
	if disclosed {
		w.cmd.Action = "end"
	}
	w.request = s.Request(action)
	w.request.ID, w.request.Round, w.request.Bet = id, strconv.FormatInt(r.ID, 10), bet
	w.request.Amount, err = money.Format(w.units, 2)
	return w, err
}

func (e Engine) Recover(ctx context.Context, operator string) (bool, error) {
	tx, err := e.DB.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var id string
	now := e.now()
	err = tx.QueryRow(ctx, `WITH candidate AS (
 SELECT o.id FROM wallet_operations o JOIN rounds r ON o.round_id=r.id WHERE r.operator=$1 AND o.status='pending' AND due<=$2
 ORDER BY due,o.id LIMIT 1 FOR UPDATE OF o SKIP LOCKED)
 UPDATE wallet_operations o SET version=version+1,due=$3 FROM candidate c WHERE o.id=c.id RETURNING o.id`, operator, now, now.Add(8*time.Second)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	w, err := restore(ctx, tx, id)
	if err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `WITH stale AS (UPDATE delivery_attempts SET result='expired',finished_at=clock_timestamp()
 WHERE operation=$1 AND finished_at IS NULL)
 INSERT INTO delivery_attempts(operation,attempt) VALUES($1,$2)`, id, w.version)
	if err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	e.deliver(ctx, &w)
	return true, nil
}

func (e Engine) Expire(ctx context.Context, operator string) (bool, error) {
	var s sessions.Session
	var id int64
	err := e.DB.QueryRow(ctx, `SELECT s.ref,s.operator,s.demo,s.player,s.external_id,s.game,s.digest,s.currency,r.id FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref
 WHERE r.operator=$1 AND r.status='OPEN' AND deadline<=$2 ORDER BY deadline LIMIT 1`, operator, e.now()).Scan(&s.Ref, &s.Operator, &s.Demo, &s.Player, &s.External, &s.Game, &s.Digest, &s.Currency, &id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	s.Authenticated = true
	res := e.Run(ctx, s, Command{Action: "end", Key: rand.Text(), BetID: id})
	return res.Code == 200 || res.Code == 202, nil
}
