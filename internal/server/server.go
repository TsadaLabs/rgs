// Package server binds the operator and browser transports to the RGS core.
package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

type Operator struct {
	Sandbox bool
	Signing signing.Profile
	Wallet  *wallet.Client
}

type ReleaseCache interface {
	Find(string) *catalog.Release
	Origin(string) bool
}

type Server struct {
	Limits              Limits
	regular, settlement *admission
	Store               sessions.Store
	Release             *catalog.Release
	Lookup              func(string) (Operator, bool)
	Cache               ReleaseCache
	Operators           map[string]Operator
	API, Game           string
	Framed              bool
}

func (s Server) Handler() http.Handler {
	l := s.Limits
	if l == (Limits{}) {
		l = DefaultLimits()
	}
	s.regular = newAdmission(l.New, l.PerOperator)
	s.settlement = newAdmission(l.Settlement, l.SettlementPerOperator)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/self-validate", s.operator)
	mux.HandleFunc("GET /v1/games", s.operator)
	mux.HandleFunc("GET /igsp/v1/games", s.operator)
	mux.HandleFunc("GET /igsp/v1/providers", s.operator)
	mux.HandleFunc("POST /igsp/v1/sessions", s.operator)
	mux.HandleFunc("GET /igsp/v1/rounds/{round_id}", s.operator)
	mux.HandleFunc("GET /v1/rounds/{round_id}", s.operator)
	mux.HandleFunc("GET /v1/transactions", s.operator)
	mux.HandleFunc("GET /bet/replay/{game}/{version}/{mode}/{event}", s.replay)
	mux.HandleFunc("POST /v1/games/init", s.operator)
	mux.HandleFunc("POST /v1/games/init-demo", s.operator)
	mux.HandleFunc("GET /launch/{code}", s.redeem)
	for _, path := range []string{"/wallet/authenticate", "/wallet/balance", "/wallet/play", "/wallet/end-round", "/bet/event"} {
		mux.HandleFunc("POST "+path, s.browser)
		mux.HandleFunc("OPTIONS "+path, s.browser)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		mux.ServeHTTP(w, r)
	})
}

func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func igspError(w http.ResponseWriter, code int) {
	name := map[int]string{400: "INVALID_REQUEST", 403: "FORBIDDEN", 409: "IDEMPOTENCY_CONFLICT", 401: "UNAUTHORIZED", 404: "NOT_FOUND", 410: "CURSOR_EXPIRED", 503: "UNAVAILABLE"}[code]
	respond(w, code, map[string]any{"error": name, "message": http.StatusText(code), "status": code})
}

func fail(w http.ResponseWriter, status int) {
	code := "ERR_VAL"
	switch status {
	case 409:
		code = "IDEMPOTENCY_CONFLICT"
	case 503:
		code = "UNAVAILABLE"
	}
	respond(w, status, map[string]string{"code": code, "message": "Request unavailable"})
}

// All accepted requests have a flat, case-sensitive object body.
func decode(r *http.Request, dst any, allowed ...string) bool {
	if r.Header.Get("Content-Type") != "application/json" {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, 8193))
	if err != nil || len(b) > 8192 {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return false
	}
	keys := map[string]bool{}
	for _, k := range allowed {
		keys[k] = true
	}
	for d.More() {
		tok, err := d.Token()
		k, ok := tok.(string)
		if err != nil || !ok || !keys[k] {
			return false
		}
		delete(keys, k)
		v, err := d.Token()
		if err != nil || v == nil {
			return false
		}
		if _, nested := v.(json.Delim); nested {
			return false
		}
	}
	return json.Unmarshal(b, dst) == nil
}

func (s Server) operator(w http.ResponseWriter, r *http.Request) {
	reject := fail
	if strings.HasPrefix(r.URL.Path, "/igsp/v1/") {
		reject = igspError
	}
	operatorID := r.Header.Get("X-Operator-ID")
	var err error
	op, ok := s.lookup(operatorID)
	if len(r.Header.Values("X-Operator-ID")) != 1 || !ok || r.TLS == nil {
		reject(w, 401)
		return
	}
	if err = op.Signing.Verify(r, s.Store); err != nil {
		if errors.Is(err, signing.ErrInvalid) {
			reject(w, 401)
		} else {
			reject(w, 503)
		}
		return
	}
	if r.URL.Path == "/v1/self-validate" {
		s.validate(w, r, operatorID, op)
		return
	}
	if r.Method == "GET" {
		if r.URL.Path == "/v1/games" || r.URL.Path == "/igsp/v1/games" || r.URL.Path == "/igsp/v1/providers" {
			s.catalog(w, r, operatorID)
		} else {
			s.history(w, r, operatorID, reject)
		}
		return
	}
	key := r.Header.Get("Idempotency-Key")
	var in sessions.Launch
	demo, valid := decodeSession(r, &in)
	igsp := r.URL.Path == "/igsp/v1/sessions"
	if !valid || key == "" || len(key) > 256 || in.Language == "" || len(in.Language) > 16 || !platform.ID.MatchString(in.Game) ||
		(in.Device != "desktop" && in.Device != "mobile" && in.Device != "tablet") ||
		!demo && (in.Player == "" || len(in.Player) > 256 || in.External == "" || len(in.External) > 256 || len(in.Country) != 2) {
		reject(w, 400)
		return
	}
	if igsp {
		err = s.Store.SetNavigation(r.Context(), operatorID, s.Framed && in.Game != sessions.Game, &in)
		if err != nil {
			if errors.Is(err, sessions.ErrNavigation) || errors.Is(err, pgx.ErrNoRows) {
				reject(w, 403)
			} else {
				reject(w, 503)
			}
			return
		}
	}
	digest := s.Release.Digest
	if s.Cache != nil {
		if s.Store.DB.QueryRow(r.Context(), "SELECT digest FROM assignments WHERE operator=$1 AND game=$2", operatorID, in.Game).Scan(&digest) != nil || s.version(digest) == nil {
			reject(w, 403)
			return
		}
	}
	ref, code, err := s.Store.Init(r.Context(), operatorID, digest, key, demo, in)
	switch {
	case errors.Is(err, sessions.ErrConflict):
		reject(w, 409)
	case errors.Is(err, pgx.ErrNoRows):
		reject(w, 403)
	case err != nil:
		reject(w, 503)
	default:
		out := map[string]any{"session_ref": ref, "url": s.API + "/launch/" + code, "expires_in": 60}
		if igsp {
			out["presentation"] = "redirect"
			if in.EmbedOrigin != "" {
				out["presentation"] = "iframe"
			}
			respond(w, http.StatusCreated, out)
			return
		}
		respond(w, 200, out)
	}
}

func (s Server) redeem(w http.ResponseWriter, r *http.Request) {
	digest := s.Release.Digest
	if s.Cache != nil {
		var pinned string
		if s.Store.DB.QueryRow(r.Context(), `SELECT a.digest,s.digest FROM game_sessions s JOIN assignments a USING(operator,game) WHERE code=$1`, r.PathValue("code")).Scan(&digest, &pinned) != nil || s.version(pinned) == nil {
			fail(w, 400)
			return
		}
	}
	in, demo, token, err := s.Store.Redeem(r.Context(), r.PathValue("code"), digest)
	if err != nil {
		fail(w, 400)
		return
	}
	host, _ := url.Parse(s.API)
	q := url.Values{"sessionID": {token}, "rgs_url": {host.Host}, "lang": {in.Language}, "currency": {in.Currency}, "device": {in.Device}, "demo": {strconv.FormatBool(demo)}, "social": {"false"}}
	target := s.origin(in.Game, in.Digest)
	if s.Framed && in.Game != sessions.Game {
		target += "/r/" + in.Digest
	}
	w.Header().Set("Location", target+"/?"+q.Encode())
	w.WriteHeader(http.StatusSeeOther)
}

type input struct {
	Token    string `json:"sessionID"`
	Language string `json:"language"`
	Amount   int64  `json:"amount"`
	Mode     string `json:"mode"`
	Event    string `json:"event"`
}

func (s Server) browser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Vary", "Origin")
	if !s.allowedOrigin(r.Header.Get("Origin")) {
		fail(w, 403)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", r.Header.Get("Origin"))
	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, X-Bet-ID")
		w.Header().Set("Access-Control-Allow-Methods", "POST")
		w.WriteHeader(204)
		return
	}
	var in input
	fields := []string{"sessionID"}
	switch r.URL.Path {
	case "/wallet/authenticate":
		fields = append(fields, "language")
	case "/wallet/play":
		fields = append(fields, "amount", "mode")
	case "/bet/event":
		fields = append(fields, "event")
	}
	if !decode(r, &in, fields...) || in.Token == "" || len(in.Language) > 16 || len(r.Header.Values("X-Bet-ID")) > 1 || len(r.Header.Values("Idempotency-Key")) > 1 {
		fail(w, 400)
		return
	}
	ctx := r.Context()
	v, err := s.Store.Find(ctx, in.Token)
	if errors.Is(err, pgx.ErrNoRows) {
		respond(w, 400, map[string]string{"code": "ERR_SESSION", "message": "Reauthenticate to resume"})
		return
	}
	if err != nil {
		fail(w, 503)
		return
	}
	if r.Header.Get("Origin") != s.origin(v.Game, v.Digest) {
		fail(w, 403)
		return
	}
	if s.Cache != nil {
		s.Release = s.version(v.Digest)
		if s.Release == nil {
			fail(w, 503)
			return
		}
	}
	op, ok := s.lookup(v.Operator)
	if v.Demo && v.Operator == "@preview:"+v.Digest {
		op, ok = Operator{Sandbox: true}, true
	}
	if !ok {
		fail(w, 403)
		return
	}
	gate := s.regular
	if r.URL.Path == "/wallet/end-round" {
		gate = s.settlement
	}
	if !gate.enter(v.Operator) {
		w.Header().Set("Retry-After", "1")
		fail(w, 503)
		return
	}
	defer gate.leave(v.Operator)
	e := rounds.Engine{DB: s.Store.DB, Release: s.Release, Wallet: op.Wallet}
	if r.URL.Path == "/wallet/authenticate" {
		s.authenticate(ctx, w, v, e)
		return
	}
	if !v.Authenticated {
		fail(w, 400)
		return
	}
	var target int64
	if h := r.Header.Get("X-Bet-ID"); h != "" {
		target, err = strconv.ParseInt(h, 10, 64)
		if err != nil || target <= 0 || r.URL.Path == "/wallet/play" {
			fail(w, 400)
			return
		}
	}
	var result rounds.Result
	switch r.URL.Path {
	case "/wallet/balance":
		n, err := s.Store.Balance(ctx, v, op.Wallet)
		if err != nil {
			fail(w, 503)
			return
		}
		respond(w, 200, map[string]any{"balance": rounds.Balance{Amount: n, Currency: v.Currency}})
		return
	case "/bet/event":
		result = e.Event(ctx, v, target, in.Event)
	default:
		action := "play"
		if r.URL.Path == "/wallet/end-round" {
			action = "end"
		}
		result = e.Run(ctx, v, rounds.Command{Action: action, Key: r.Header.Get("Idempotency-Key"), Mode: in.Mode, Amount: in.Amount, BetID: target})
	}
	if result.Code == 202 {
		w.Header().Set("Retry-After", "2")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(result.Code)
	w.Write(result.Body)
}

func (s Server) authenticate(ctx context.Context, w http.ResponseWriter, v sessions.Session, e rounds.Engine) {
	n, err := s.Store.Balance(ctx, v, e.Wallet)
	if err != nil {
		fail(w, 503)
		return
	}
	open, err := e.Open(ctx, v)
	if err != nil {
		fail(w, 503)
		return
	}
	if _, err = s.Store.DB.Exec(ctx, "UPDATE game_sessions SET authenticated=true WHERE ref=$1", v.Ref); err != nil {
		fail(w, 503)
		return
	}
	levels := s.Release.Levels
	maxBet := levels[len(levels)-1]
	modes := []any{}
	for _, name := range s.Release.Names {
		modes = append(modes, map[string]any{"mode": name, "costMultiplier": s.Release.Modes[name].Cost, "maxBet": maxBet})
	}
	config := map[string]any{"minBet": levels[0], "stepBet": levels[0], "defaultBetLevel": levels[0], "maxBet": maxBet, "betLevels": levels, "gameModes": modes, "jurisdiction": map[string]bool{"socialCasino": false}, "user": map[string]string{"id": fmt.Sprintf("%x", sha256.Sum256([]byte(v.Operator+"\x00"+v.Player)))}}
	res := map[string]any{"balance": rounds.Balance{Amount: n, Currency: v.Currency}, "config": config}
	if open != nil {
		res["round"] = open
	}
	respond(w, 200, res)
}
