package operator

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/TsadaLabs/rgs/internal/signing"
)

// Decode a flat JSON object, rejecting duplicate, case-aliased and unexpected fields.
func decode(body io.Reader) (Request, error) {
	var q Request
	dec := json.NewDecoder(body)
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return q, errInvalid
	}
	fields := map[string]*string{
		"action": &q.Action, "player_id": &q.Player, "session_id": &q.Session,
		"game_id": &q.Game, "currency": &q.Currency, "transaction_id": &q.ID,
		"round_id": &q.Round, "bet_transaction_id": &q.Bet, "amount": &q.Amount,
	}
	for dec.More() {
		tok, err := dec.Token()
		name, ok := tok.(string)
		dst := fields[name]
		if err != nil || !ok || dst == nil || dec.Decode(dst) != nil || *dst == "" || utf8.RuneCountInString(*dst) > 256 {
			return q, errInvalid
		}
		delete(fields, name)
	}
	if end, err := dec.Token(); err != nil || end != json.Delim('}') {
		return q, errInvalid
	}
	if _, err := dec.Token(); err != io.EOF {
		return q, errInvalid
	}
	if q.Player == "" || q.Session == "" || q.Game == "" || q.Currency == "" {
		return q, errInvalid
	}
	switch q.Action {
	case "balance", "status":
		if (q.Action == "status") != (q.ID != "") || q.Round != "" || q.Amount != "" || q.Bet != "" {
			return q, errInvalid
		}
	case "bet", "win", "refund":
		if q.ID == "" || q.Round == "" || q.Amount == "" || (q.Action == "bet") != (q.Bet == "") {
			return q, errInvalid
		}
	default:
		return q, errInvalid
	}
	return q, nil
}

func (w *Wallet) ServeHTTP(out http.ResponseWriter, r *http.Request) {
	out.Header().Set("Cache-Control", "no-store")
	if r.Method != "POST" || r.URL.Path != "/v1/wallet" {
		http.NotFound(out, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	r = r.WithContext(ctx)
	if r.TLS == nil {
		out.WriteHeader(401)
		return
	}
	if err := w.profile.Verify(r, w); err != nil {
		if !errors.Is(err, signing.ErrInvalid) {
			out.WriteHeader(503)
			return
		}

		out.WriteHeader(401)
		return
	}
	q, err := decode(r.Body)
	if err != nil {
		out.WriteHeader(400)
		return
	}
	data, err := w.execute(ctx, q)
	switch {
	case errors.Is(err, errDrop):
		panic(http.ErrAbortHandler)
	case errors.Is(err, errInvalid):
		out.WriteHeader(400)
	case errors.Is(err, errConflict):
		out.WriteHeader(409)
	case err != nil:
		out.WriteHeader(503)
	default:
		out.Header().Set("Content-Type", "application/json")
		json.NewEncoder(out).Encode(data)
	}
}
