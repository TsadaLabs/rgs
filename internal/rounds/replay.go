package rounds

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
)

func (e Engine) Link(ctx context.Context, op string, id int64) (string, error) {
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	var game, version, mode string
	var event int
	err := e.DB.QueryRow(ctx, `WITH expired AS (DELETE FROM replay_links WHERE expires<=now()),
 link AS (INSERT INTO replay_links(token_hash,round_id) SELECT $3,id FROM rounds
 WHERE operator=$1 AND id=$2 AND NOT demo AND status IN ('OPEN','CLOSED') RETURNING round_id)
 SELECT s.game,s.digest,r.mode,r.outcome FROM link JOIN rounds r ON r.id=round_id JOIN game_sessions s ON r.session_ref=s.ref`, op, id, hash[:]).Scan(&game, &version, &mode, &event)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/bet/replay/%s/%s/%s/%d?ticket=%s", game, version, mode, event, token), nil
}

func (e Engine) Replay(ctx context.Context, game, version, mode string, event int, ticket string) (Replay, error) {
	hash := sha256.Sum256([]byte(ticket))
	var key, data []byte
	err := e.DB.QueryRow(ctx, `SELECT book_hash,payload FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref JOIN releases v USING(game,digest)
 JOIN books b ON b.hash=book_hash WHERE s.game=$1 AND s.digest=$2 AND r.mode=$3 AND r.outcome=$4 AND r.status IN ('OPEN','CLOSED')
 AND (v.public_replay OR EXISTS(SELECT FROM replay_links l WHERE token_hash=$5 AND l.round_id=r.id AND expires>now())) LIMIT 1`, game, version, mode, event, hash[:]).Scan(&key, &data)
	if err != nil {
		return Replay{}, err
	}
	b, err := readBook(key, data)
	if err != nil || b.Mode != mode || b.Version != version || b.Position != event {
		return Replay{}, damaged
	}
	return b.Replay, nil
}

func (e Engine) SupportReplay(ctx context.Context, op string, id int64) (Replay, error) {
	var key, data []byte
	err := e.DB.QueryRow(ctx, `SELECT book_hash,payload FROM rounds JOIN books ON hash=book_hash WHERE operator=$1 AND id=$2 AND status IN ('OPEN','CLOSED')`, op, id).Scan(&key, &data)
	if err != nil {
		return Replay{}, err
	}
	b, err := readBook(key, data)
	return b.Replay, err
}
