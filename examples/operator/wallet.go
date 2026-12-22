// Package operator is a synthetic, single-operator USD wallet for integration tests.
package operator

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

//go:embed schema.sql
var schema string

type Wallet struct {
	db      *pgxpool.Pool
	profile signing.Profile
	// Test-only injection points. A caller cannot select a fault via HTTP.
	beforeCommit, afterCommit func() bool
}

func New(ctx context.Context, db *pgxpool.Pool, profile signing.Profile) (*Wallet, error) {
	if _, err := db.Exec(ctx, schema); err != nil {
		return nil, err
	}
	return &Wallet{db: db, profile: profile}, nil
}

func (w *Wallet) Claim(ctx context.Context, tag, key, nonce string, expires time.Time) error {
	res, err := w.db.Exec(ctx, "INSERT INTO nonces VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING", tag, key, nonce, expires)
	if err != nil {
		return err
	}
	if res.RowsAffected() != 1 {
		return signing.ErrInvalid
	}
	return nil
}

type Request = wallet.Request
type Receipt = wallet.Receipt

var (
	errConflict = errors.New("transaction conflict")
	errInvalid  = errors.New("invalid request")
	errDrop     = errors.New("test disconnect")
)

func lookup(ctx context.Context, tx pgx.Tx, id string) (Request, Receipt, error) {
	var q Request
	var r Receipt
	err := tx.QueryRow(ctx, "SELECT request,receipt FROM entries WHERE transaction_id=$1", id).Scan(&q, &r)
	return q, r, err
}

func sameOwner(q, other Request) bool {
	return q.Player == other.Player && q.Session == other.Session && q.Game == other.Game && q.Currency == other.Currency
}

func (w *Wallet) execute(ctx context.Context, q Request) (Receipt, error) {
	tx, err := w.db.Begin(ctx)
	if err != nil {
		return Receipt{}, err
	}
	defer tx.Rollback(context.Background())

	// All operations on an account observe prior committed receipts before
	// testing available funds. The lock also serializes competing settlements.
	var units int64
	var active bool
	var currency string
	err = tx.QueryRow(ctx, `SELECT balance,currency,active FROM accounts a
 JOIN sessions s USING(player_id) WHERE player_id=$1 AND session_id=$2 AND game_id=$3
 FOR UPDATE OF a,s`, q.Player, q.Session, q.Game).Scan(&units, &currency, &active)
	if errors.Is(err, pgx.ErrNoRows) {
		return Receipt{}, errInvalid
	}
	if err != nil {
		return Receipt{}, err
	}
	if currency != q.Currency {
		return Receipt{}, errConflict
	}
	if q.Action == "balance" {
		if !active {
			return Receipt{}, errInvalid
		}
		amount, err := money.Format(units, 2)
		return Receipt{Balance: amount, Currency: currency}, err
	}

	prev, receipt, err := lookup(ctx, tx, q.ID)
	if err == nil {
		if !sameOwner(q, prev) || (q.Action != "status" && q != prev) {
			return Receipt{}, errConflict
		}
		return receipt, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Receipt{}, err
	}
	if q.Action == "status" {
		return Receipt{Status: "unknown", ID: q.ID}, nil
	}

	amount, err := money.Parse(q.Amount, 2)
	if err != nil || amount <= 0 {
		return Receipt{}, errInvalid
	}
	result := Receipt{ID: q.ID, Status: "applied"}
	next := units
	if q.Action == "bet" {
		switch {
		case !active:
			result.Status = "rejected"
			result.Reason = "SESSION_CLOSED"
		case amount > units:
			result.Status = "rejected"
			result.Reason = "INSUFFICIENT_FUNDS"
		default:
			next -= amount
		}
	} else {
		bet, original, err := lookup(ctx, tx, q.Bet)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Receipt{}, err
		}
		if bet.Action != "bet" || original.Status != "applied" || !sameOwner(q, bet) || bet.Round != q.Round || q.Action == "refund" && q.Amount != bet.Amount {
			return Receipt{}, errConflict
		}
		next += amount
	}
	if result.Status == "applied" {
		result.Currency = currency
		result.Reference = fmt.Sprintf("entry-%s", q.ID)
		result.Balance, err = money.Format(next, 2)
		if err != nil {
			return Receipt{}, errInvalid
		}
		if _, err := tx.Exec(ctx, "UPDATE accounts SET balance=$1 WHERE player_id=$2", next, q.Player); err != nil {
			return Receipt{}, err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO entries
 (transaction_id,player_id,action,round_id,bet_transaction_id,request,receipt,before_units,after_units)
 VALUES ($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8,$9)`, q.ID, q.Player, q.Action, q.Round, q.Bet, q, result, units, next)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return Receipt{}, errConflict
	}
	if err != nil {
		return Receipt{}, err
	}
	if w.beforeCommit != nil && w.beforeCommit() {
		return Receipt{}, errDrop
	}
	if err := tx.Commit(ctx); err != nil {
		return Receipt{}, err
	}
	if w.afterCommit != nil && w.afterCommit() {
		return Receipt{}, errDrop
	}
	return result, nil
}
