package server

import (
	"encoding/json"
	"errors"
	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/jackc/pgx/v5"
	"net/http"
	"strconv"
)

func (s Server) history(w http.ResponseWriter, r *http.Request, op string, reject func(http.ResponseWriter, int)) {
	ctx := r.Context()
	if r.URL.Path == "/v1/transactions" {
		page, err := journal.Export(ctx, s.Store.DB, op, r.URL.Query())
		if errors.Is(err, journal.Invalid) {
			reject(w, 400)
		} else if err != nil {
			reject(w, 503)
		} else {
			respond(w, 200, page)
		}
		return
	}
	id, err := strconv.ParseInt(r.PathValue("round_id"), 10, 64)
	if err != nil || id < 1 {
		reject(w, 404)
		return
	}
	raw, err := journal.History(ctx, s.Store.DB, op, id)
	if errors.Is(err, pgx.ErrNoRows) {
		reject(w, 404)
		return
	}
	var out map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &out) != nil {
		reject(w, 503)
		return
	}
	link, err := (rounds.Engine{DB: s.Store.DB}).Link(ctx, op, id)
	if err != nil {
		reject(w, 503)
		return
	}
	if link != "" {
		out["replay_url"], _ = json.Marshal(s.API + link)
	}
	respond(w, 200, out)
}
func (s Server) replay(w http.ResponseWriter, r *http.Request) {
	if s.allowedOrigin(r.Header.Get("Origin")) {
		w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
	}
	idx, err := strconv.Atoi(r.PathValue("event"))
	if err != nil || idx < 0 {
		fail(w, 404)
		return
	}
	b, err := (rounds.Engine{DB: s.Store.DB}).Replay(r.Context(), r.PathValue("game"), r.PathValue("version"), r.PathValue("mode"), idx, r.URL.Query().Get("ticket"))
	if err != nil {
		fail(w, 404)
		return
	}
	respond(w, 200, b)
}
