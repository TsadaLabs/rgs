//go:build integration

package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/examples/operator"
	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/delivery"
	selection "github.com/TsadaLabs/rgs/internal/math"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
	"github.com/TsadaLabs/rgs/migrations"
)

const gameOrigin = "https://game.example.invalid"

type metrics struct {
	queries, calls, elapsed, handler atomic.Int64
}

func (m *metrics) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	m.queries.Add(1)
	return ctx
}

func (m *metrics) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

type timedTransport struct {
	base http.RoundTripper
	m    *metrics
}

func (tt timedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	start := time.Now()
	defer func() { tt.m.elapsed.Add(time.Since(start).Nanoseconds()) }()
	return tt.base.RoundTrip(r)
}

type harness struct {
	t               testing.TB
	db, ledger      *pgxpool.Pool
	app             *httptest.Server
	operators       map[string]Operator
	metrics         *metrics
	fault           atomic.Int32
	bootstrap       delivery.Bootstrap
	release         *catalog.Release
	arrived, resume chan struct{}
}

func profile(tag string) signing.Profile {
	k := make([]byte, 32)
	rand.Read(k)
	return signing.Profile{Tag: tag, Keys: map[string][]byte{"key": k}}
}

func must(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func setup(t testing.TB, policy string, mult uint64) *harness {
	t.Helper()
	ctx := t.Context()
	h := &harness{t: t, metrics: new(metrics), arrived: make(chan struct{}, 1), resume: make(chan struct{})}
	conf, err := pgxpool.ParseConfig("postgres://simulator@db/rgs_test?sslmode=disable")
	must(t, err)
	conf.ConnConfig.Tracer = h.metrics
	h.db, err = pgxpool.NewWithConfig(ctx, conf)
	must(t, err)
	t.Cleanup(h.db.Close)
	h.ledger, err = pgxpool.New(ctx, "postgres://simulator@db/wallet_test?sslmode=disable")
	must(t, err)
	t.Cleanup(h.ledger.Close)
	must(t, migrations.Apply(ctx, h.db))
	must(t, migrations.Apply(ctx, h.db))
	store := sessions.Store{DB: h.db}
	release, err := catalog.Load(orchard.Math(), []int64{1000000, 2000000, 5000000, 10000000})
	must(t, err)
	if policy != "" {
		// Test-only deterministic table, never selected by a public request.
		m := release.Modes["BONUS"]
		m.Index = selection.Index{}
		must(t, m.Index.Add(1, mult, []byte(`[{"test":true}]`)))
		m.EndRound = policy
		release.Digest = fmt.Sprintf("fixture-%s-%d", policy, mult)
	}
	outbound := profile("sandbox.local.wallet")
	op, err := operator.New(ctx, h.ledger, outbound)
	must(t, err)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.metrics.calls.Add(1)
		switch h.fault.Load() {
		case 1:
			http.Error(w, "unavailable", 503)
			return
		case 2:
			respond(w, 200, map[string]string{"currency": "EUR", "balance": "100.00"})
			return
		case 3:
			http.Redirect(w, r, "/other", 307)
			return
		case 5:
			rec := httptest.NewRecorder()
			op.ServeHTTP(rec, r)
			h.arrived <- struct{}{}
			select {
			case <-h.resume:
			case <-time.After(4 * time.Second):
			}
			w.WriteHeader(rec.Code)
			w.Write(rec.Body.Bytes())
			return
		case 4:
			op.ServeHTTP(httptest.NewRecorder(), r)
			panic(http.ErrAbortHandler)
		}
		op.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	h.release = release
	h.bootstrap = delivery.Bootstrap{Operator: "local", URL: srv.URL + "/v1/wallet", Key: "key", Profile: outbound, Certificate: srv.Certificate().Raw}
	client, err := wallet.New(srv.URL+"/v1/wallet", timedTransport{srv.Client().Transport, h.metrics}, "key", outbound)
	must(t, err)
	h.operators = map[string]Operator{}
	for _, name := range []string{"local", "other"} {
		must(t, store.Seed(ctx, name, release.Digest))
		h.operators[name] = Operator{Signing: profile("sandbox." + name + ".launch"), Wallet: client}
	}
	handler := Server{Store: store, Release: release, API: "https://api.example.invalid", Game: gameOrigin, Operators: h.operators}.Handler()
	h.app = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		handler.ServeHTTP(w, r)
		h.metrics.handler.Add(time.Since(start).Nanoseconds())
	}))
	h.app.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	t.Cleanup(h.app.Close)
	return h
}

type launch struct {
	URL string
	Ref string `json:"session_ref"`
}

func (h *harness) player() map[string]string {
	p, id := rand.Text(), rand.Text()
	_, err := h.ledger.Exec(h.t.Context(), `WITH p AS (INSERT INTO accounts VALUES($1,'USD',100000000) RETURNING player_id)
 INSERT INTO sessions SELECT $2,player_id,'demo-orchard',true FROM p`, p, id)
	must(h.t, err)
	return map[string]string{"player_id": p, "session_id": id, "country": "CA", "currency": "USD", "game_id": sessions.Game, "device": "desktop", "language": "en"}
}

type result struct {
	code     int
	body     []byte
	location string
}

func (h *harness) send(req *http.Request) result {
	resp, err := h.app.Client().Do(req)
	if err != nil {
		return result{code: -1}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result{code: -2}
	}
	return result{resp.StatusCode, body, resp.Header.Get("Location")}
}

func (h *harness) operator(name, key string, in map[string]string) result {
	path := "/v1/games/init"
	method := "POST"
	if in == nil {
		path = "/v1/games"
		method = "GET"
	} else if in["player_id"] == "" {
		path += "-demo"
	}
	b, _ := json.Marshal(in)
	if in == nil {
		b = nil
	}
	req, err := http.NewRequest(method, h.app.URL+path, bytes.NewReader(b))
	must(h.t, err)
	req.Header.Set("X-Operator-ID", name)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
	}
	must(h.t, h.operators[name].Signing.Sign(req, "key"))
	return h.send(req)
}

func (h *harness) init(in map[string]string) launch {
	h.t.Helper()
	r := h.operator("local", rand.Text(), in)
	if r.code != 200 {
		h.t.Fatalf("init: %d", r.code)
	}
	var l launch
	must(h.t, json.Unmarshal(r.body, &l))
	return l
}

func (h *harness) redeem(l launch) result {
	req, _ := http.NewRequest("GET", strings.Replace(l.URL, "https://api.example.invalid", h.app.URL, 1), nil)
	return h.send(req)
}

func (h *harness) token(l launch) string {
	r := h.redeem(l)
	if r.code != 303 {
		h.t.Fatal("redeem", r.code)
	}
	u, err := url.Parse(r.location)
	must(h.t, err)
	if u.Scheme+"://"+u.Host != gameOrigin || u.Query().Get("sessionID") == "" {
		h.t.Fatal("bad launch")
	}
	return u.Query().Get("sessionID")
}

func (h *harness) game(token, path, key string, bet int64, extra map[string]any) result {
	b := map[string]any{"sessionID": token}
	for k, v := range extra {
		b[k] = v
	}
	data, _ := json.Marshal(b)
	req, _ := http.NewRequest("POST", h.app.URL+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", gameOrigin)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if bet != 0 {
		req.Header.Set("X-Bet-ID", strconv.FormatInt(bet, 10))
	}
	return h.send(req)
}

func (h *harness) auth(token string) result { return h.game(token, "/wallet/authenticate", "", 0, nil) }

func (h *harness) play(token, key string) result {
	return h.game(token, "/wallet/play", key, 0, map[string]any{"amount": 1000000, "mode": "BONUS"})
}

func (h *harness) end(token, key string, id int64) result {
	return h.game(token, "/wallet/end-round", key, id, nil)
}

func (h *harness) check(r result, amount int64) rounds.Round {
	h.t.Helper()
	var reply struct {
		Balance rounds.Balance
		Round   rounds.Round
	}
	if r.code != 200 || json.Unmarshal(r.body, &reply) != nil || reply.Balance.Amount != amount || reply.Balance.Currency != "USD" {
		h.t.Fatalf("expected balance %d, got %d %s", amount, r.code, r.body)
	}
	return reply.Round
}

func TestLaunch(t *testing.T) {
	h := setup(t, "", 0)
	list := h.operator("local", "", nil)
	var page struct{ Items []map[string]any }
	if list.code != 200 || json.Unmarshal(list.body, &page) != nil || len(page.Items) != 1 {
		t.Fatal("catalog")
	}
	game := page.Items[0]
	if _, exposed := game["modes"]; exposed || game["min_bet"] != nil || game["max_bet"] != nil || game["id"] != sessions.Game || game["has_demo"] != true || game["rtp"] != "0.95000000" {
		t.Fatal("unexpected operator game metadata", game)
	}
	p := h.player()
	key := rand.Text()
	a, b := h.operator("local", key, p), h.operator("local", key, p)
	if a.code != 200 || !bytes.Equal(a.body, b.body) {
		t.Fatal("init replay", a.code, b.code)
	}
	other := h.operator("other", key, p)
	if other.code != 200 || bytes.Equal(other.body, a.body) {
		t.Fatal("operator isolation")
	}
	p["language"] = "de"
	if h.operator("local", key, p).code != 409 {
		t.Fatal("conflict")
	}
	var l launch
	must(t, json.Unmarshal(a.body, &l))
	done := make(chan int, 2)
	for range 2 {
		go func() { done <- h.redeem(l).code }()
	}
	x, y := <-done, <-done
	if (x != 303 || y != 400) && (y != 303 || x != 400) {
		t.Fatal("redeem race", x, y)
	}
	l = h.init(p)
	_, err := h.db.Exec(t.Context(), "UPDATE game_sessions SET redeem_until=now() WHERE ref=$1", l.Ref)
	must(t, err)
	if h.redeem(l).code != 400 {
		t.Fatal("expired launch")
	}
	for k, v := range map[string]string{"country": "US", "currency": "EUR", "game_id": "unassigned"} {
		old := p[k]
		p[k] = v
		if h.operator("local", rand.Text(), p).code < 400 {
			t.Fatal(k)
		}
		p[k] = old
	}
	token := h.token(h.init(p))
	if h.play(token, rand.Text()).code != 400 {
		t.Fatal("play before auth")
	}
	h.check(h.auth(token), 100000000)
	if h.play(token, "").code != 400 {
		t.Fatal("no command key")
	}
	_, err = h.db.Exec(t.Context(), "UPDATE assignments SET enabled=false WHERE operator='local'")
	must(t, err)
	t.Cleanup(func() {
		_, err := h.db.Exec(context.Background(), "UPDATE assignments SET enabled=true WHERE operator='local'")
		must(t, err)
	})
	if h.play(token, rand.Text()).code != 400 {
		t.Fatal("disabled game")
	}
	if h.operator("local", rand.Text(), p).code != 403 {
		t.Fatal("disabled launch")
	}
	req, _ := http.NewRequest("POST", h.app.URL+"/wallet/balance", nil)
	req.Header.Set("Origin", "https://other.invalid")
	if h.send(req).code != 403 {
		t.Fatal("origin")
	}
}

func TestDemo(t *testing.T) {
	h := setup(t, "no_change", 750)
	token := h.token(h.init(map[string]string{"currency": "USD", "game_id": sessions.Game, "device": "desktop", "language": "en"}))
	h.check(h.auth(token), 100000000)
	r := h.check(h.play(token, ""), 95000000)
	if !r.Active {
		t.Fatal("closed")
	}
	h.check(h.end(token, "", 0), 102500000)
	if h.metrics.calls.Load() != 0 {
		t.Fatal("demo called operator")
	}
}

func TestModes(t *testing.T) {
	for _, policy := range []string{"no_change", "never", "always"} {
		for _, mult := range []uint64{0, 750} {
			t.Run(fmt.Sprintf("%s-%d", policy, mult), func(t *testing.T) {
				h := setup(t, policy, mult)
				player := h.player()
				token := h.token(h.init(player))
				h.check(h.auth(token), 100000000)
				play := h.play(token, "play")
				active := policy == "never" || policy == "no_change" && mult > 0
				amount := int64(95000000)
				final := amount + int64(mult)*10000
				if !active {
					amount = final
				}
				round := h.check(play, amount)
				if round.Active != active || round.ID == 0 || round.Payout != int64(mult)*10000 {
					t.Fatal(round)
				}
				if active {
					if h.end(token, "wrong", round.ID+1).code != 400 {
						t.Fatal("wrong bet")
					}
					if h.game(token, "/bet/event", "", round.ID, map[string]any{"event": "step2"}).code != 200 || h.check(h.auth(token), amount).Event != "step2" {
						t.Fatal("cursor")
					}
					end := h.end(token, "end", round.ID)
					h.check(end, final)
					if !bytes.Equal(h.end(token, "end", round.ID).body, end.body) {
						t.Fatal("end replay")
					}
				}
				if !bytes.Equal(h.play(token, "play").body, play.body) {
					t.Fatal("play replay")
				}
				if h.game(token, "/wallet/play", "play", 0, map[string]any{"amount": 2000000, "mode": "BONUS"}).code != 409 {
					t.Fatal("intent conflict")
				}
				h.check(h.game(token, "/wallet/balance", "", 0, nil), final)
				var bets, wins int
				must(t, h.ledger.QueryRow(t.Context(), "SELECT count(*) FILTER(WHERE action='bet'),count(*) FILTER(WHERE action='win') FROM entries WHERE player_id=$1", player["player_id"]).Scan(&bets, &wins))
				if bets != 1 || mult == 0 && wins != 0 || mult != 0 && wins != 1 {
					t.Fatal(bets, wins)
				}
				if active {
					next := h.play(token, "second")
					if next.code != 200 || h.end(token, "stale", round.ID).code != 400 {
						t.Fatal("stale end")
					}
				}
			})
		}
	}
}

func TestRaceAndFaults(t *testing.T) {
	h := setup(t, "no_change", 750)
	p := h.player()
	a, b := h.token(h.init(p)), h.token(h.init(p))
	h.check(h.auth(a), 100000000)
	h.check(h.auth(b), 100000000)
	done := make(chan result, 2)
	go func() { done <- h.play(a, "one") }()
	go func() { done <- h.play(b, "two") }()
	x, y := <-done, <-done
	if (x.code != 200 || y.code != 400) && (y.code != 200 || x.code != 400) {
		t.Fatal(x.code, y.code)
	}
	for _, fault := range []int32{1, 2, 3} {
		h.fault.Store(fault)
		n := h.metrics.calls.Load()
		if h.auth(a).code != 503 || h.metrics.calls.Load() != n+1 {
			t.Fatal("invalid wallet response", fault)
		}
	}
	h.fault.Store(0)
	for _, phase := range []string{"bet", "win"} {
		token := h.token(h.init(h.player()))
		h.check(h.auth(token), 100000000)
		var id int64
		if phase == "win" {
			id = h.check(h.play(token, "p"), 95000000).ID
		}
		h.fault.Store(4)
		for range 2 {
			var r result
			if phase == "bet" {
				r = h.play(token, "p")
			} else {
				r = h.end(token, "w", id)
			}
			if r.code != 202 || bytes.Contains(r.body, []byte("payout")) {
				t.Fatal(phase, r.code)
			}
		}
		h.fault.Store(0)
		if h.play(token, "blocked").code != 400 {
			t.Fatal("released unresolved slot")
		}
	}
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	if h.game(token, "/wallet/play", "loss", 0, map[string]any{"mode": "BASE", "amount": 3000000}).code != 400 {
		t.Fatal("unlisted level")
	}
	if h.game(token, "/wallet/play", "invalid", 0, map[string]any{"mode": "BASE", "amount": 3}).code != 400 {
		t.Fatal("invalid level")
	}
}

func BenchmarkRound(b *testing.B) {
	h := setup(b, "no_change", 750)
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	h.metrics.queries.Store(0)
	h.metrics.elapsed.Store(0)
	h.metrics.handler.Store(0)
	b.ResetTimer()
	for i := range b.N {
		key := strconv.Itoa(i)
		play := h.play(token, "p"+key)
		var v struct{ Round rounds.Round }
		if play.code != 200 || json.Unmarshal(play.body, &v) != nil || h.end(token, "e"+key, v.Round.ID).code != 200 {
			b.Fatal("incomplete round")
		}
	}
	b.StopTimer()
	var size float64
	queries := h.metrics.queries.Load()
	must(b, h.db.QueryRow(b.Context(), "SELECT avg(pg_column_size(r)) FROM rounds r").Scan(&size))
	b.ReportMetric(size, "B/round-row")
	b.ReportMetric(float64(queries)/float64(b.N), "queries/round")
	b.ReportMetric(float64(h.metrics.elapsed.Load())/1e6/float64(b.N), "ms/wallet")
	b.ReportMetric(float64(h.metrics.handler.Load()-h.metrics.elapsed.Load())/1e6/float64(b.N), "ms/rgs")
}

func TestRejectedBet(t *testing.T) {
	h := setup(t, "no_change", 750)
	p := h.player()
	_, err := h.ledger.Exec(t.Context(), "UPDATE accounts SET balance=1000000 WHERE player_id=$1", p["player_id"])
	must(t, err)
	token := h.token(h.init(p))
	h.check(h.auth(token), 1000000)
	n := h.metrics.calls.Load()
	for range 2 {
		r := h.play(token, "rejected")
		if r.code != 400 || !bytes.Contains(r.body, []byte("ERR_IPB")) || bytes.Contains(r.body, []byte("state")) {
			t.Fatal("rejection")
		}
	}
	if h.metrics.calls.Load() != n+1 {
		t.Fatal("resent rejected bet")
	}
	_, err = h.ledger.Exec(t.Context(), "UPDATE accounts SET balance=100000000 WHERE player_id=$1", p["player_id"])
	must(t, err)
	h.check(h.play(token, "new"), 95000000)
}

func TestOperatorAndSettlementConstraints(t *testing.T) {
	h := setup(t, "no_change", 750)
	ctx := t.Context()
	p := h.player()
	first := h.token(h.init(p))
	h.check(h.auth(first), 100000000)
	round := h.check(h.play(first, "shared"), 95000000)
	// The same external player ID and command key can belong to a second tenant.
	// Verify the DB invariant without coupling the tenants' synthetic ledgers.
	res := h.operator("other", rand.Text(), p)
	var l launch
	must(t, json.Unmarshal(res.body, &l))
	tx, err := h.db.Begin(ctx)
	must(t, err)
	defer tx.Rollback(context.Background())
	_, err = tx.Exec(ctx, `INSERT INTO rounds(operator,demo,player,session_ref,mode,amount,debit,payout,outcome,status)
 SELECT operator,demo,player,ref,'BASE',1000000,1000000,0,0,'BET_PENDING'
 FROM game_sessions WHERE ref=$1`, l.Ref)
	must(t, err)
	_, err = tx.Exec(ctx, `INSERT INTO commands(operator,demo,player,key,intent)
 SELECT operator,demo,player,'shared','test' FROM game_sessions WHERE ref=$1`, l.Ref)
	must(t, err)
	must(t, tx.Rollback(ctx))
	h.check(h.end(first, "end", round.ID), 102500000)
	_, err = h.db.Exec(ctx, `INSERT INTO wallet_operations(id,round_id,action,units,bet_id)
 SELECT 'forbidden-refund',round_id,'refund',units,id FROM wallet_operations WHERE round_id=$1 AND action='bet'`, round.ID)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.ConstraintName != "one_settlement" {
		t.Fatal("missing settlement constraint")
	}
}

func TestReleaseAndOperatorBinding(t *testing.T) {
	h := setup(t, "", 0)
	p := h.player()
	req, _ := http.NewRequest("GET", h.app.URL+"/v1/games", nil)
	req.Header.Set("X-Operator-ID", "local")
	must(t, h.operators["local"].Signing.Sign(req, "key"))
	req.Header.Set("X-Operator-ID", "other")
	if h.send(req).code != 401 {
		t.Fatal("misdirected signed request")
	}
	old := h.init(p)
	var digest string
	must(t, h.db.QueryRow(t.Context(), "SELECT digest FROM assignments WHERE operator='local'").Scan(&digest))
	s := sessions.Store{DB: h.db}
	must(t, s.Seed(t.Context(), "local", "not-loaded"))
	defer func() { must(t, s.Seed(t.Context(), "local", digest)) }()
	if h.redeem(old).code != 400 || h.operator("local", rand.Text(), p).code != 403 {
		t.Fatal("unloaded version")
	}
}

func TestOperatorAdmission(t *testing.T) {
	h := setup(t, "never", 750)
	app := httptest.NewTLSServer(Server{Store: sessions.Store{DB: h.db}, Release: h.release, API: "https://api.example.invalid", Game: gameOrigin, Operators: h.operators, Limits: Limits{2, 1, 2, 1}}.Handler())
	defer app.Close()
	app.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	h.app = app
	player := func(name string) string {
		var l launch
		must(t, json.Unmarshal(h.operator(name, rand.Text(), h.player()).body, &l))
		token := h.token(l)
		h.check(h.auth(token), 100000000)
		return token
	}
	one, two, other := player("local"), player("local"), player("other")
	r := h.check(h.play(one, "a"), 95000000)
	h.fault.Store(5)
	done := make(chan result, 1)
	go func() { done <- h.play(two, "slow") }()
	select {
	case <-h.arrived:
	case <-time.After(3 * time.Second):
		t.Fatal("wallet did not receive bet")
	}
	defer close(h.resume)
	h.fault.Store(0)
	if h.play(one, "blocked").code != 503 {
		t.Fatal("unexpected admission")
	}
	h.check(h.end(one, "end", r.ID), 102500000)
	h.check(h.play(other, "b"), 95000000)
	h.resume <- struct{}{}
	h.check(<-done, 95000000)
	h.check(h.play(one, "blocked"), 97500000)
}
