// Package journal reads immutable pages and compares the two sandbox ledgers.
package journal

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var Invalid = errors.New("invalid window or cursor")

type Page struct {
	Items json.RawMessage `json:"items"`
	Next  string          `json:"next_cursor,omitempty"`
}

const source = `SELECT o.id transaction_id,r.id::text round_id,o.action,s.currency,
 (o.units::numeric/1000000)::numeric(20,2)::text amount,o.status,o.created_at,
 o.receipt->>'operator_transaction_id' operator_transaction_id
 FROM wallet_operations o JOIN rounds r ON o.round_id=r.id JOIN game_sessions s ON r.session_ref=s.ref
 WHERE NOT r.demo AND r.operator=$1 `

// Snapshot all fields in one statement. Subsequent reads never rejoin live rows.
func Export(ctx context.Context, db *pgxpool.Pool, op string, q url.Values) (Page, error) {
	var p Page
	a, ea := time.Parse(time.RFC3339Nano, q.Get("from"))
	b, eb := time.Parse(time.RFC3339Nano, q.Get("to"))
	_, za := a.Zone()
	_, zb := b.Zone()
	if ea != nil || eb != nil || za != 0 || zb != 0 || !a.Before(b) || b.Sub(a) > 31*24*time.Hour || len(q["from"]) != 1 || len(q["to"]) != 1 || len(q["cursor"]) > 1 {
		return p, Invalid
	}
	cur := q.Get("cursor")
	if cur == "" {
		_, err := db.Exec(ctx, "DELETE FROM exports WHERE expires<=now()")
		if err != nil {
			return p, err
		}
		err = db.QueryRow(ctx, `WITH journal AS (`+source+` AND o.created_at>=$2 AND o.created_at<$3),
 numbered AS (SELECT jsonb_strip_nulls(to_jsonb(j)) item,row_number() OVER(ORDER BY created_at,transaction_id) n FROM journal j),
 pages AS MATERIALIZED (SELECT gen_random_uuid()::text cid,(n-1)/100 page,jsonb_agg(item ORDER BY n) items FROM numbered GROUP BY 2),
 snapshot AS (INSERT INTO exports(cursor_id,operator,start_at,end_at,items,next_cursor)
 SELECT cid,$1,$2,$3,items,lead(cid,1,'') OVER(ORDER BY page) FROM pages RETURNING *)
 SELECT snapshot.items,next_cursor FROM snapshot JOIN pages ON cid=cursor_id WHERE page=0`, op, a, b).Scan(&p.Items, &p.Next)
		if errors.Is(err, pgx.ErrNoRows) {
			return Page{Items: json.RawMessage("[]")}, nil
		}
		return p, err
	}
	err := db.QueryRow(ctx, `SELECT items,next_cursor FROM exports WHERE cursor_id=$1 AND operator=$2 AND start_at=$3 AND end_at=$4 AND expires>now()`, cur, op, a, b).Scan(&p.Items, &p.Next)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, Invalid
	}
	return p, err
}

func History(ctx context.Context, db *pgxpool.Pool, op string, id int64) (json.RawMessage, error) {
	var raw json.RawMessage
	err := db.QueryRow(ctx, `WITH journal AS (`+source+` AND r.id=$2)
 SELECT jsonb_build_object('round_id',r.id::text,'status',r.status,'transactions',
 (SELECT coalesce(jsonb_agg(jsonb_strip_nulls(to_jsonb(j)) ORDER BY created_at,transaction_id),'[]') FROM journal j))
 FROM rounds r WHERE r.operator=$1 AND r.id=$2 AND NOT r.demo`, op, id).Scan(&raw)
	return raw, err
}
