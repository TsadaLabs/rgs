package sessions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

const Game = "demo-orchard"

var ErrConflict = errors.New("launch key reused")

type Store struct{ DB *pgxpool.Pool }

type Launch struct {
	LobbyURL    string `json:"lobby_url,omitempty"`
	EmbedOrigin string `json:"embed_origin,omitempty"`
	Game        string `json:"game_id"`
	Digest      string `json:"-"`
	Player      string `json:"player_id"`
	External    string `json:"session_id"`
	Currency    string `json:"currency"`
	Country     string `json:"country"`
	Language    string `json:"language"`
	Device      string `json:"device"`
}

type Session struct {
	Ref, Operator, Player, External, Game, Digest, Currency string
	Demo, Authenticated                                     bool
}

func (s Session) Request(action string) wallet.Request {
	return wallet.Request{Action: action, Player: s.Player, Session: s.External, Game: s.Game, Currency: s.Currency}
}

func (s Store) Claim(ctx context.Context, tag, kid, nonce string, expires time.Time) error {
	result, err := s.DB.Exec(ctx, "INSERT INTO operator_nonces VALUES ($1,$2,$3,$4) ON CONFLICT DO NOTHING", tag, kid, nonce, expires)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return signing.ErrInvalid
	}
	return nil
}

// Seed is only called by the local sandbox command and test fixtures.
func (s Store) Seed(ctx context.Context, op, digest string) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{"INSERT INTO operators VALUES($1,true) ON CONFLICT DO NOTHING", []any{op}},
		{"INSERT INTO games VALUES($1) ON CONFLICT DO NOTHING", []any{Game}},
		{"INSERT INTO releases VALUES($1,$2) ON CONFLICT DO NOTHING", []any{Game, digest}},
		{`INSERT INTO assignments(operator,game,digest,currency,countries) VALUES ($1,$2,$3,'USD',ARRAY['CA'])
 ON CONFLICT(operator,game) DO UPDATE SET digest=excluded.digest`, []any{op, Game, digest}},
	} {
		if _, err = tx.Exec(ctx, q.sql, q.args...); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s Store) Init(ctx context.Context, op, digest, key string, demo bool, in Launch) (ref, code string, err error) {
	raw, _ := json.Marshal(struct {
		Demo bool
		Launch
	}{demo, in})
	fingerprint := sha256.Sum256(raw)
	var matches bool
	var balance *int64
	if demo {
		in.Player = "demo-" + rand.Text()
		in.External = rand.Text()
		n := int64(100000000)
		balance = &n
	}
	err = s.DB.QueryRow(ctx, `INSERT INTO game_sessions(ref,operator,launch_key,fingerprint,code,player,external_id,game,digest,currency,country,device,language,demo,demo_balance,lobby_url,embed_origin)
 SELECT $1,$2,$3,$4,$5,$6,$7,$8,COALESCE((SELECT orig.digest FROM rounds r JOIN game_sessions orig ON r.session_ref=orig.ref
 WHERE r.operator=$2 AND NOT r.demo AND NOT $14 AND r.player=$6 AND orig.game=$8 AND orig.currency=$10 AND r.status IN ('OPEN','BET_PENDING','WIN_PENDING','HELD','REFUND_PENDING')),$9),$10,$11,$12,$13,$14,$15,$16,$17
 FROM assignments a JOIN operators o ON a.operator=o.id
 WHERE a.operator=$2 AND a.game=$8 AND a.digest=$9 AND a.currency=$10 AND o.enabled AND a.enabled
 AND ($11=ANY(a.countries) OR ($14 AND $11=''))
 ON CONFLICT(operator,launch_key) DO UPDATE SET launch_key=excluded.launch_key
 RETURNING ref,code,fingerprint= $4`, rand.Text(), op, key, fingerprint[:], rand.Text(), in.Player, in.External, in.Game, digest, in.Currency, in.Country, in.Device, in.Language, demo, balance, in.LobbyURL, in.EmbedOrigin).Scan(&ref, &code, &matches)
	if err == nil && !matches {
		return "", "", ErrConflict
	}
	return
}

func (s Store) Redeem(ctx context.Context, code, digest string) (Launch, bool, string, error) {
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	var l Launch
	var demo bool
	err := s.DB.QueryRow(ctx, `UPDATE game_sessions s SET token_hash=$1 FROM assignments a JOIN operators o ON o.id=a.operator
 WHERE code=$2 AND token_hash IS NULL AND redeem_until>now() AND a.digest=$3
 AND s.operator=a.operator AND s.game=a.game AND a.enabled AND o.enabled AND (s.digest=a.digest OR EXISTS (
 SELECT FROM rounds r JOIN game_sessions orig ON r.session_ref=orig.ref WHERE r.operator=s.operator AND r.player=s.player AND NOT r.demo AND NOT s.demo AND r.status IN ('OPEN','BET_PENDING','WIN_PENDING','HELD','REFUND_PENDING') AND orig.game=s.game AND orig.currency=s.currency AND orig.digest=s.digest))
 RETURNING s.device,s.language,s.currency,s.demo,s.digest,s.game`, hash[:], code, digest).Scan(&l.Device, &l.Language, &l.Currency, &demo, &l.Digest, &l.Game)
	return l, demo, token, err
}

func (s Store) Find(ctx context.Context, token string) (Session, error) {
	hash := sha256.Sum256([]byte(token))
	var v Session
	err := s.DB.QueryRow(ctx, `SELECT ref,operator,player,external_id,game,digest,currency,demo,authenticated
 FROM game_sessions WHERE token_hash=$1 AND expires>now()`, hash[:]).Scan(&v.Ref, &v.Operator, &v.Player, &v.External, &v.Game, &v.Digest, &v.Currency, &v.Demo, &v.Authenticated)
	return v, err
}

func (s Store) Balance(ctx context.Context, v Session, c *wallet.Client) (int64, error) {
	if !v.Demo {
		if c == nil {
			return 0, wallet.ErrUnknown
		}
		_, n, err := c.Call(ctx, v.Request("balance"))
		return n, err
	}
	var n int64
	err := s.DB.QueryRow(ctx, "SELECT demo_balance FROM game_sessions WHERE ref=$1 AND demo", v.Ref).Scan(&n)
	return n, err
}

func (s Store) Available(ctx context.Context, op, digest string) (bool, error) {
	var available bool
	err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM assignments a JOIN operators o ON o.id=a.operator
 WHERE a.operator=$1 AND a.game=$2 AND a.digest=$3 AND a.enabled AND o.enabled)`, op, Game, digest).Scan(&available)
	return available, err
}

// Check permissions again while reserving a new bet. Disabling a game must not stop prior payouts.
func (v Session) Allowed(ctx context.Context, tx pgx.Tx, cost int64) error {
	var ok bool
	return tx.QueryRow(ctx, `SELECT true FROM game_sessions s JOIN assignments a ON s.operator=a.operator AND s.game=a.game
 JOIN operators o ON a.operator=o.id WHERE s.ref=$1 AND a.enabled AND o.enabled AND s.digest=a.digest AND s.currency=a.currency
 AND (s.country=ANY(a.countries) OR (s.demo AND s.country='')) AND s.expires>now() AND $2 BETWEEN a.min_units AND a.max_units FOR SHARE OF a,o`, v.Ref, cost).Scan(&ok)
}
