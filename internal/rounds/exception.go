package rounds

import (
	"bytes"
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/money"
)

var ErrDecision = errors.New("exception action not allowed")

// Decide serializes decisions on an undisclosed, confirmed debit. Credits
// scheduled here are delivered by the worker, never by the admin server.
func (e Engine) Decide(ctx context.Context, op, actor, action, reason string, id int64) error {
	if actor == "" || strings.TrimSpace(reason) == "" || len(reason) > 300 {
		return ErrDecision
	}
	tx, err := e.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	var bet, by, amount string
	var hash []byte
	var index int
	err = tx.QueryRow(ctx, `SELECT o.id,coalesce(refund_by,''),o.receipt->>'balance',book_hash,outcome
 FROM rounds r JOIN wallet_operations o ON o.round_id=r.id AND o.action='bet' AND o.status='applied'
 WHERE r.operator=$1 AND NOT r.demo AND r.id=$2 AND r.status='HELD'
 AND NOT EXISTS(SELECT FROM commands c WHERE c.round_id=r.id AND c.response IS NOT NULL)
 AND NOT EXISTS(SELECT FROM wallet_operations p WHERE p.round_id=r.id AND p.action!='bet')
 FOR UPDATE OF r`, op, id).Scan(&bet, &by, &amount, &hash, &index)
	if err != nil {
		return ErrDecision
	}
	w, err := restore(ctx, tx, bet)
	if err != nil {
		return err
	}
	if err = journal.Audit(ctx, tx, actor, op, action, strconv.FormatInt(id, 10), reason); err != nil {
		return err
	}
	switch action {
	case "request":
		if by != "" {
			return ErrDecision
		}
		_, err = tx.Exec(ctx, "UPDATE rounds SET refund_by=$2 WHERE id=$1", id, actor)
	case "approve":
		if by == "" || by == actor {
			return ErrDecision
		}
		if err = w.transition(ctx, tx, "HELD", "REFUND_PENDING"); err != nil {
			return err
		}
		if err = w.operation(ctx, tx, "refund", bet, w.units); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE wallet_operations SET due=now() WHERE id=$1", w.request.ID)
	case "restore":
		if _, err = w.load(ctx, tx); errors.Is(err, damaged) {
			if e.Release == nil || w.session.Digest != e.Release.Digest {
				return ErrDecision
			}
			// Replace only a damaged copy, using a fresh read of the exact bundled release.
			if _, err = tx.Exec(ctx, "DELETE FROM books WHERE hash=$1", hash); err != nil {
				return err
			}
			restored, err := e.archive(ctx, tx, w.round.Mode, index)
			if err != nil || !bytes.Equal(hash, restored) {
				return ErrDecision
			}
		} else if err != nil {
			return err
		}
		balance, err := money.Parse(amount, 2)
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, "UPDATE rounds SET refund_by=NULL WHERE id=$1", id); err != nil {
			return err
		}
		res, scheduled := e.confirm(ctx, tx, &w, balance, "HELD")
		if res.Code == 200 || scheduled {
			return nil
		}
		return ErrDecision
	default:
		return ErrDecision
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
