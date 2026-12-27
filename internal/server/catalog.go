package server

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"time"

	"github.com/TsadaLabs/rgs/internal/igsp"
	"github.com/jackc/pgx/v5"
)

type catalogQuery struct {
	resource string
	limit    int
	after    *time.Time
	cursor   string
}

func parseCatalogQuery(raw string) (catalogQuery, bool) {
	q := catalogQuery{limit: 50}
	params, err := url.ParseQuery(raw)
	if err != nil {
		return q, false
	}
	for name, values := range params {
		if len(values) != 1 || values[0] == "" {
			return q, false
		}
		switch name {
		case "limit":
			q.limit, err = strconv.Atoi(values[0])
			if err != nil || q.limit < 1 || q.limit > 200 {
				return q, false
			}
		case "cursor":
			q.cursor = values[0]
		case "updated_after":
			at, e := time.Parse(time.RFC3339Nano, values[0])
			if e != nil {
				return q, false
			}
			q.after = &at
		default:
			return q, false
		}
	}
	return q, true
}

// Serialize refreshes per operator. Changes committed during a read appear at
// the next refresh, strictly after the previous synchronization watermark.
func (s Server) refreshCatalog(ctx context.Context, tx pgx.Tx, op string, after *time.Time) ([]igsp.Game, time.Time, error) {
	var asOf time.Time
	var previous map[string]igsp.Game
	err := tx.QueryRow(ctx, `INSERT INTO catalog_heads(operator,as_of) VALUES($1,clock_timestamp())
 ON CONFLICT(operator) DO UPDATE SET as_of=greatest(clock_timestamp(),catalog_heads.as_of+interval '1 microsecond')
 RETURNING as_of,cards`, op).Scan(&asOf, &previous)
	if err != nil {
		return nil, asOf, err
	}
	asOf = asOf.UTC()
	active, err := s.games(ctx, tx, op)
	if err != nil {
		return nil, asOf, err
	}
	current := make(map[string]igsp.Game, len(active))
	for _, game := range active {
		old := previous[game.ID]
		game.UpdatedAt = old.UpdatedAt
		if !reflect.DeepEqual(game, old) {
			game.UpdatedAt = asOf
		}
		current[game.ID] = game
	}
	for id, old := range previous {
		if _, ok := current[id]; ok {
			continue
		}
		if old.Status != "inactive" {
			old.Status = "inactive"
			old.UpdatedAt = asOf
		}
		current[id] = old
	}
	if !reflect.DeepEqual(current, previous) {
		if _, err = tx.Exec(ctx, "UPDATE catalog_heads SET cards=$2 WHERE operator=$1", op, current); err != nil {
			return nil, asOf, err
		}
	}
	result := make([]igsp.Game, 0, len(current))
	for _, game := range current {
		if after == nil && game.Status == "active" || after != nil && game.UpdatedAt.After(*after) {
			result = append(result, game)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].UpdatedAt.Equal(result[j].UpdatedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].UpdatedAt.Before(result[j].UpdatedAt)
	})
	return result, asOf, nil
}

func (s Server) catalogPage(ctx context.Context, tx pgx.Tx, op string, q catalogQuery, legacy bool) (json.RawMessage, error) {
	if q.cursor != "" {
		var body json.RawMessage
		err := tx.QueryRow(ctx, `SELECT body FROM catalog_pages WHERE cursor_id=$1 AND operator=$2 AND page_size=$3
 AND updated_after IS NOT DISTINCT FROM $4::timestamptz AND resource=$5 AND expires>now()`, q.cursor, op, q.limit, q.after, q.resource).Scan(&body)
		return body, err
	}
	var items []any
	var asOf time.Time
	var err error
	if q.resource == "providers" {
		var studios []studio
		studios, asOf, err = s.refreshStudios(ctx, tx, op, q.after)
		for _, v := range studios {
			items = append(items, v)
		}
	} else {
		var games []igsp.Game
		games, asOf, err = s.refreshCatalog(ctx, tx, op, q.after)
		for _, v := range games {
			items = append(items, v)
		}
	}
	if items == nil {
		items = []any{}
	}
	if err != nil {
		return nil, err
	}
	if legacy {
		return json.Marshal(map[string]any{"items": items})
	}
	if _, err = tx.Exec(ctx, "DELETE FROM catalog_pages WHERE expires<=now()"); err != nil {
		return nil, err
	}
	// Build from the last page so each immutable page has its successor's ID.
	var next *string
	for start := max(len(items)-1, 0) / q.limit * q.limit; ; start -= q.limit {
		page := items[start:min(start+q.limit, len(items))]
		body, err := json.Marshal(map[string]any{"data": page, "cursor": map[string]any{"next": next},
			"meta": map[string]any{"as_of": asOf, "limit": q.limit, "returned": len(page), "has_more": next != nil}})
		if err != nil || start == 0 {
			return body, err
		}
		id := rand.Text()
		if _, err = tx.Exec(ctx, `INSERT INTO catalog_pages(cursor_id,operator,page_size,updated_after,body,resource)
 VALUES($1,$2,$3,$4,$5,$6)`, id, op, q.limit, q.after, body, q.resource); err != nil {
			return nil, err
		}
		next = &id
	}
}

func (s Server) catalog(w http.ResponseWriter, r *http.Request, op string) {
	legacy := r.URL.Path == "/v1/games"
	q, ok := parseCatalogQuery(r.URL.RawQuery)
	if legacy {
		q = catalogQuery{limit: 50}
	} else if !ok {
		igspError(w, 400)
		return
	}
	q.resource = "games"
	if r.URL.Path == "/igsp/v1/providers" {
		q.resource = "providers"
	}
	var body json.RawMessage
	err := pgx.BeginFunc(r.Context(), s.Store.DB, func(tx pgx.Tx) error {
		var err error
		body, err = s.catalogPage(r.Context(), tx, op, q, legacy)
		return err
	})
	if err != nil {
		if legacy {
			fail(w, 503)
		} else if errors.Is(err, pgx.ErrNoRows) {
			igspError(w, 410)
		} else {
			igspError(w, 503)
		}
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, 200, body)
}

type studio struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	Currencies []string  `json:"currencies"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Track studio changes independently, including the last game being withdrawn.
func (s Server) refreshStudios(ctx context.Context, tx pgx.Tx, op string, after *time.Time) ([]studio, time.Time, error) {
	var at time.Time
	var old map[string]studio
	err := tx.QueryRow(ctx, `INSERT INTO catalog_heads(operator,as_of) VALUES($1,clock_timestamp())
 ON CONFLICT(operator) DO UPDATE SET as_of=greatest(clock_timestamp(),catalog_heads.as_of+interval '1 microsecond')
 RETURNING as_of,studios`, op).Scan(&at, &old)
	if err != nil {
		return nil, at, err
	}
	at = at.UTC()
	games, err := s.games(ctx, tx, op)
	if err != nil {
		return nil, at, err
	}
	currencies := map[string]map[string]bool{}
	for _, g := range games {
		if currencies[g.ProviderID] == nil {
			currencies[g.ProviderID] = map[string]bool{}
		}
		for _, c := range g.Currencies {
			currencies[g.ProviderID][c] = true
		}
	}
	for id, prev := range old {
		if currencies[id] == nil && prev.Status != "inactive" {
			prev.Status = "inactive"
			prev.UpdatedAt = at
			old[id] = prev
		}
	}
	for id, set := range currencies {
		v := studio{ID: id, Status: "active", UpdatedAt: old[id].UpdatedAt}
		if err := tx.QueryRow(ctx, "SELECT title FROM studios WHERE id=$1", id).Scan(&v.Name); err != nil {
			return nil, at, err
		}
		for c := range set {
			v.Currencies = append(v.Currencies, c)
		}
		sort.Strings(v.Currencies)
		if !reflect.DeepEqual(old[id], v) {
			v.UpdatedAt = at
		}
		old[id] = v
	}
	if _, err := tx.Exec(ctx, "UPDATE catalog_heads SET studios=$2 WHERE operator=$1", op, old); err != nil {
		return nil, at, err
	}
	var out []studio
	for _, v := range old {
		if after == nil && v.Status == "active" || after != nil && v.UpdatedAt.After(*after) {
			out = append(out, v)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.Before(out[j].UpdatedAt) || out[i].UpdatedAt.Equal(out[j].UpdatedAt) && out[i].ID < out[j].ID
	})
	return out, at, nil
}
