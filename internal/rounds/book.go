package rounds

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Replay struct {
	Cost       json.Number     `json:"costMultiplier"`
	Multiplier json.Number     `json:"payoutMultiplier"`
	State      json.RawMessage `json:"state"`
}

// One content-addressed copy per played simulation. Include the binding and
// policy in the hash so a later catalog cannot silently replace either.
type book struct {
	Version, Mode, Policy string
	Position              int
	Replay
}

var damaged = errors.New("pinned outcome unavailable")

func (e Engine) archive(ctx context.Context, tx pgx.Tx, mode string, index int) ([]byte, error) {
	m := e.Release.Modes[mode]
	if m == nil {
		return nil, damaged
	}
	mult, state, err := m.Index.At(index)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(book{e.Release.Digest, mode, m.EndRound, index, Replay{m.Cost, json.Number(fmt.Sprintf("%d.%02d", mult/100, mult%100)), state}})
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(data)
	_, err = tx.Exec(ctx, "INSERT INTO books VALUES($1,$2) ON CONFLICT DO NOTHING", hash[:], data)
	return hash[:], err
}
func readBook(hash, data []byte) (book, error) {
	var b book
	sum := sha256.Sum256(data)
	if !bytes.Equal(hash, sum[:]) || json.Unmarshal(data, &b) != nil {
		return b, damaged
	}
	return b, nil
}
func (w *work) load(ctx context.Context, tx pgx.Tx) (string, error) {
	var hash, data []byte
	var index int
	err := tx.QueryRow(ctx, `SELECT book_hash,payload,outcome FROM rounds LEFT JOIN books ON hash=book_hash WHERE id=$1`, w.round.ID).Scan(&hash, &data, &index)
	if err != nil {
		return "", err
	}
	b, err := readBook(hash, data)
	if err != nil || b.Version != w.session.Digest || b.Mode != w.round.Mode || b.Position != index {
		return "", damaged
	}
	w.round.State, w.round.Multiplier = b.State, b.Multiplier
	return b.Policy, nil
}

// Backfill upgrades M1 rounds only when the exact original release is loaded.
func (e Engine) Backfill(ctx context.Context) error {
	tx, err := e.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	rows, err := tx.Query(ctx, `SELECT DISTINCT mode,outcome FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref
 WHERE book_hash IS NULL AND s.digest=$1`, e.Release.Digest)
	if err != nil {
		return err
	}
	type item struct {
		Mode  string
		Index int
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[item])
	if err != nil {
		return err
	}
	for _, i := range items {
		hash, err := e.archive(ctx, tx, i.Mode, i.Index)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE rounds r SET book_hash=$1 FROM game_sessions s WHERE r.session_ref=s.ref AND s.digest=$2 AND mode=$3 AND outcome=$4 AND book_hash IS NULL`, hash, e.Release.Digest, i.Mode, i.Index)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
