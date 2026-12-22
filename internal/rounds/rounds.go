// Package rounds owns the reservation and settlement transactions.
// An outbound HTTP request never runs while either transaction is open.
package rounds

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

type Engine struct {
	DB      *pgxpool.Pool
	Now     func() time.Time
	Release *catalog.Release
	Wallet  *wallet.Client
}

type Command struct {
	Action, Key, Mode string
	Amount, BetID     int64
}

type Result struct {
	Code int
	Body []byte
}

func reply(code int, obj any) Result {
	b, err := json.Marshal(obj)
	if err != nil {
		panic(err)
	}
	return Result{code, b}
}

func failure(code int, name string) Result {
	return reply(code, map[string]string{"code": name, "message": "Round request unavailable"})
}

var pending = reply(202, map[string]string{"code": "PENDING"})
var invalid = failure(400, "ERR_VAL")
var unavailable = failure(503, "UNAVAILABLE")

type Balance struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type Round struct {
	ID         int64           `json:"betID"`
	Amount     int64           `json:"amount"`
	Mode       string          `json:"mode"`
	Payout     int64           `json:"payout"`
	Active     bool            `json:"active"`
	State      json.RawMessage `json:"state"`
	Multiplier json.Number     `json:"payoutMultiplier"`
	Event      string          `json:"event,omitempty"`
}

type response struct {
	Balance Balance `json:"balance"`
	Round   *Round  `json:"round,omitempty"`
}

type work struct {
	cmd     Command
	session sessions.Session
	round   Round
	request wallet.Request
	units   int64
	version int
}

func (e Engine) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

const owner = `r.operator=$1 AND r.demo=$2 AND r.player=$3 AND s.game=$4 AND s.currency=$5 AND (NOT r.demo OR s.ref=$6)`

// Open never exposes outcomes awaiting a debit or automatic credit.
func (e Engine) Open(ctx context.Context, s sessions.Session) (*Round, error) {
	var r Round
	var data, hash []byte
	err := e.DB.QueryRow(ctx, `SELECT r.id,amount,mode,payout,cursor_text,book_hash,payload FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref LEFT JOIN books ON hash=book_hash
 WHERE `+owner+` AND status='OPEN'`, s.Operator, s.Demo, s.Player, s.Game, s.Currency, s.Ref).Scan(&r.ID, &r.Amount, &r.Mode, &r.Payout, &r.Event, &hash, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r.Active = true
	b, err := readBook(hash, data)
	r.State, r.Multiplier = b.State, b.Multiplier
	return &r, err
}

func (e Engine) Event(ctx context.Context, s sessions.Session, target int64, event string) Result {
	if len(event) == 0 || len(event) > 32 || target == 0 && !s.Demo {
		return invalid
	}
	tag, err := e.DB.Exec(ctx, `UPDATE rounds r SET cursor_text=$7 FROM game_sessions s WHERE s.ref=r.session_ref AND `+owner+` AND r.status='OPEN' AND (r.id=$8 OR ($8=0 AND r.demo))`, s.Operator, s.Demo, s.Player, s.Game, s.Currency, s.Ref, event, target)
	if err != nil {
		return unavailable
	}
	if tag.RowsAffected() != 1 {
		return invalid
	}
	return reply(200, map[string]string{"event": event})
}

// claim returns a prior result before any mutable round or permission checks.
func (w *work) claim(ctx context.Context, tx pgx.Tx) (*Result, error) {
	s, c := w.session, w.cmd
	raw, _ := json.Marshal([]any{c.Action, s.Game, s.Currency, c.Mode, c.Amount, c.BetID})
	intent := sha256.Sum256(raw)
	tag, err := tx.Exec(ctx, `INSERT INTO commands(operator,demo,player,key,intent) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT DO NOTHING`, s.Operator, s.Demo, s.Player, c.Key, intent[:])
	if err != nil || tag.RowsAffected() == 1 {
		return nil, err
	}
	var cached Result
	var same bool
	err = tx.QueryRow(ctx, `SELECT intent=$5,coalesce(http_status,0),response FROM commands
 WHERE operator=$1 AND demo=$2 AND player=$3 AND key=$4`, s.Operator, s.Demo, s.Player, c.Key, intent[:]).Scan(&same, &cached.Code, &cached.Body)
	if err != nil {
		return nil, err
	}
	if !same {
		cached = failure(409, "IDEMPOTENCY_CONFLICT")
	} else if cached.Code == 0 {
		cached = pending
	}
	return &cached, nil
}

func (e Engine) reserve(ctx context.Context, tx pgx.Tx, w *work) error {
	s, c := w.session, w.cmd
	m := e.Release.Modes[c.Mode]
	if s.Digest != e.Release.Digest || m == nil || !slices.Contains(e.Release.Levels, c.Amount) {
		return pgx.ErrNoRows
	}
	cost, _, err := money.Calculate(c.Amount, m.Cost.String(), 0, 2)
	if err != nil {
		return err
	}
	if err := s.Allowed(ctx, tx, cost); err != nil {
		return err
	}
	index, err := m.Index.Draw()
	if err != nil {
		return err
	}
	mult, _, err := m.Index.At(index)
	if err != nil {
		return err
	}
	debit, payout, err := money.Calculate(c.Amount, m.Cost.String(), mult, 2)
	if err != nil {
		return err
	}
	w.round = Round{Amount: c.Amount, Mode: c.Mode, Payout: payout}
	hash, err := e.archive(ctx, tx, c.Mode, index)
	if err != nil {
		return err
	}
	err = tx.QueryRow(ctx, `INSERT INTO rounds(operator,demo,player,session_ref,mode,amount,debit,payout,outcome,status,book_hash)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'BET_PENDING',$10) RETURNING id`, s.Operator, s.Demo, s.Player, s.Ref, c.Mode, c.Amount, debit, payout, index, hash).Scan(&w.round.ID)
	if err != nil {
		return err
	}
	return w.operation(ctx, tx, "bet", "", debit)
}

func (w *work) operation(ctx context.Context, tx pgx.Tx, action, betID string, units int64) error {
	w.version = 1
	w.units = units
	q := w.session.Request(action)
	q.ID = rand.Text()
	q.Round = strconv.FormatInt(w.round.ID, 10)
	q.Bet = betID
	var err error
	q.Amount, err = money.Format(units, 2)
	if err != nil {
		return err
	}
	w.request = q
	_, err = tx.Exec(ctx, `WITH op AS (
 INSERT INTO wallet_operations(id,round_id,action,units,bet_id) VALUES($1,$2,$3,$4,NULLIF($5,'')) RETURNING id)
 INSERT INTO delivery_attempts(operation,attempt) SELECT id,1 FROM op`, q.ID, w.round.ID, action, units, betID)
	return err
}

func (w *work) end(ctx context.Context, tx pgx.Tx) error {
	var bet, confirmed string
	err := tx.QueryRow(ctx, `SELECT r.id,r.payout,o.id,o.receipt->>'balance',s.external_id,s.ref,s.digest FROM rounds r JOIN wallet_operations o ON o.round_id=r.id AND o.action='bet' JOIN game_sessions s ON s.ref=r.session_ref
 WHERE `+owner+` AND r.status='OPEN' AND (r.id=$7 OR ($7=0 AND r.demo)) FOR UPDATE OF r`, w.session.Operator, w.session.Demo, w.session.Player, w.session.Game, w.session.Currency, w.session.Ref, w.cmd.BetID).Scan(&w.round.ID, &w.round.Payout, &bet, &confirmed, &w.session.External, &w.session.Ref, &w.session.Digest)
	if err != nil {
		return err
	}
	if w.round.Payout == 0 {
		// Closing a loss returns the receipt balance. No second wallet operation.
		w.units, err = money.Parse(confirmed, 2)
		if err != nil {
			return err
		}
		w.request = w.session.Request("balance")
		return nil
	}
	if _, err = tx.Exec(ctx, "UPDATE rounds SET status='WIN_PENDING' WHERE id=$1", w.round.ID); err != nil {
		return err
	}
	return w.operation(ctx, tx, "win", bet, w.round.Payout)
}

func (e Engine) Run(ctx context.Context, s sessions.Session, c Command) Result {
	if !s.Authenticated || len(c.Key) > 256 || (!s.Demo && (c.Key == "" || c.Action == "end" && c.BetID == 0)) {
		return invalid
	}
	if c.Key == "" {
		c.Key = rand.Text()
	}
	w := work{session: s, cmd: c}
	tx, err := e.DB.Begin(ctx)
	if err != nil {
		return unavailable
	}
	defer tx.Rollback(context.Background())
	cached, err := w.claim(ctx, tx)
	if err != nil {
		return unavailable
	}
	if cached != nil {
		return *cached
	}
	switch c.Action {
	case "play":
		err = e.reserve(ctx, tx, &w)
	case "end":
		err = w.end(ctx, tx)
	default:
		return invalid
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.Is(err, pgx.ErrNoRows) || errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return invalid
		}
		return unavailable
	}
	if w.request.Action == "balance" {
		return w.complete(ctx, tx, "OPEN", "CLOSED", reply(200, response{Balance: Balance{w.units, s.Currency}}))
	}
	if _, err := tx.Exec(ctx, "UPDATE commands SET round_id=$5 WHERE operator=$1 AND demo=$2 AND player=$3 AND key=$4", s.Operator, s.Demo, s.Player, c.Key, w.round.ID); err != nil {
		return unavailable
	}
	if tx.Commit(ctx) != nil {
		// A transport failure at commit leaves the reservation uncertain.
		return pending
	}
	return e.deliver(ctx, &w)
}

func (w *work) transition(ctx context.Context, tx pgx.Tx, from, to string) error {
	tag, err := tx.Exec(ctx, `UPDATE rounds SET status=$1,finished_at=CASE WHEN $1 IN ('CLOSED','REJECTED','REFUNDED') THEN clock_timestamp() ELSE NULL END WHERE id=$2 AND status=$3`, to, w.round.ID, from)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("stale transition")
	}
	return nil
}

func (w *work) complete(ctx context.Context, tx pgx.Tx, from, to string, r Result) Result {
	s := w.session
	if w.transition(ctx, tx, from, to) != nil {
		return pending
	}
	tag, err := tx.Exec(ctx, `UPDATE commands SET round_id=$5,http_status=$6,response=$7
 WHERE operator=$1 AND demo=$2 AND player=$3 AND key=$4 AND response IS NULL`, s.Operator, s.Demo, s.Player, w.cmd.Key, w.round.ID, r.Code, r.Body)
	if err != nil || tag.RowsAffected() != 1 || tx.Commit(ctx) != nil {
		return pending
	}
	return r
}
