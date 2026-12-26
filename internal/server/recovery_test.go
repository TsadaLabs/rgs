//go:build integration && recovery

package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/delivery"
	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
)

func recovery(t *testing.T) (*harness, rounds.Engine) {
	h := setup(t, "never", 750)
	// Only in the dedicated recovery project. No URLs inherited from the host.
	_, err := h.db.Exec(t.Context(), `TRUNCATE rounds,books,cases,audit,exports CASCADE; UPDATE assignments SET enabled=true`)
	must(t, err)
	_, err = h.ledger.Exec(t.Context(), "TRUNCATE entries")
	must(t, err)
	return h, rounds.Engine{DB: h.db, Release: h.release, Wallet: h.operators["local"].Wallet}
}
func (h *harness) signed(op, path string) result {
	req, err := http.NewRequest("GET", h.app.URL+path, nil)
	must(h.t, err)
	req.Header.Set("X-Operator-ID", op)
	must(h.t, h.operators[op].Signing.Sign(req, "key"))
	return h.send(req)
}
func (h *harness) compare() journal.Comparator {
	return journal.Comparator{DB: h.db, Ledger: h.ledger, Operator: "local"}
}
func (h *harness) settled(e rounds.Engine, id int64) {
	t, ctx := h.t, h.t.Context()
	must(t, h.compare().Compare(ctx, "finance", time.Now().Add(-time.Hour), time.Now().Add(time.Hour)))
	var count int
	must(t, h.ledger.QueryRow(ctx, `SELECT count(*) FROM entries WHERE round_id=$1 AND action IN ('win','bet') AND receipt->>'status'='applied'`, strconv.FormatInt(id, 10)).Scan(&count))
	if count != 2 {
		t.Fatal("ledger", count)
	}
	var ok bool
	must(t, h.db.QueryRow(ctx, `SELECT status='CLOSED' AND NOT EXISTS(SELECT FROM cases WHERE NOT resolved)
 AND NOT EXISTS(SELECT FROM wallet_operations WHERE status='pending')
 AND NOT EXISTS(SELECT FROM commands WHERE response IS NULL) FROM rounds WHERE id=$1`, id).Scan(&ok))
	if !ok {
		t.Fatal("outstanding work")
	}
	b, err := e.SupportReplay(ctx, "local", id)
	must(t, err)
	if string(b.State) != `[{"test":true}]` {
		t.Fatal("original event lost")
	}
}

func TestRecoveryResume(t *testing.T) {
	h, e := recovery(t)
	ctx := t.Context()
	p := h.player()
	first := h.token(h.init(p))
	h.check(h.auth(first), 100000000)
	r := h.check(h.play(first, "play"), 95000000)
	if h.game(first, "/bet/event", "", r.ID, map[string]any{"event": "step3"}).code != 200 {
		t.Fatal("event")
	}
	_, err := h.db.Exec(ctx, "UPDATE game_sessions SET expires=now() WHERE player=$1", p["player_id"])
	must(t, err)
	p["session_id"] = "next-" + p["session_id"]
	_, err = h.ledger.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,'demo-orchard',true)", p["session_id"], p["player_id"])
	must(t, err)
	latest, err := catalog.Load(orchard.Math(), h.release.Levels)
	must(t, err)
	*h.release = *latest
	store := sessions.Store{DB: h.db}
	must(t, store.Seed(ctx, "local", latest.Digest))
	second := h.token(h.init(p))
	current, err := store.Find(ctx, second)
	must(t, err)
	resume := h.check(h.auth(second), 95000000)
	if current.Digest == latest.Digest || resume.ID != r.ID || resume.Event != "step3" || !bytes.Equal(r.State, resume.State) {
		t.Fatal("lost pinned release")
	}
	h.check(h.end(second, "end", r.ID), 102500000)
	h.settled(e, r.ID)
	n := h.metrics.calls.Load()
	if h.signed("local", "/igsp/v1/transactions").code != http.StatusNotFound {
		t.Fatal("bulk export exposed through iGSP")
	}
	var history struct {
		URL          string `json:"replay_url"`
		Transactions []any
	}
	for _, prefix := range []string{"/v1", "/igsp/v1"} {
		path := fmt.Sprintf("%s/rounds/%d", prefix, r.ID)
		foreign := h.signed("other", path)
		if foreign.code != 404 || bytes.Contains(foreign.body, []byte("replay_url")) {
			t.Fatal("foreign history", prefix)
		}
		if prefix == "/igsp/v1" && !bytes.Contains(foreign.body, []byte(`"error":"NOT_FOUND"`)) {
			t.Fatal("expected iGSP error")
		}
		reply := h.signed("local", path)
		history.URL, history.Transactions = "", nil
		must(t, json.Unmarshal(reply.body, &history))
		if reply.code != 200 || len(history.Transactions) != 2 || history.URL == "" {
			t.Fatal("missing history", prefix, reply.code)
		}
	}
	link := strings.TrimPrefix(history.URL, "https://api.example.invalid")
	private, _, _ := strings.Cut(link, "?")
	get := func(path string) result { req, _ := http.NewRequest("GET", h.app.URL+path, nil); return h.send(req) }
	if get(private).code != 404 || get(link).code != 200 || get(private+"999").code != 404 {
		t.Fatal("private visibility")
	}
	_, err = h.db.Exec(ctx, "UPDATE releases SET public_replay=true WHERE digest=$1", current.Digest)
	must(t, err)
	defer h.db.Exec(ctx, "UPDATE releases SET public_replay=false WHERE digest=$1", current.Digest)
	public := get(private)
	var payload map[string]any
	must(t, json.Unmarshal(public.body, &payload))
	if public.code != 200 || len(payload) != 3 || payload["costMultiplier"] != float64(5) || payload["payoutMultiplier"] != 7.5 || payload["state"] == nil || bytes.Contains(public.body, []byte(p["player_id"])) || n != h.metrics.calls.Load() {
		t.Fatal("unsafe public replay")
	}
}

func TestRecoveryLease(t *testing.T) {
	h, e := recovery(t)
	ctx := t.Context()
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	h.fault.Store(5)
	done := make(chan result, 1)
	go func() { done <- h.play(token, "play") }()
	select {
	case <-h.arrived:
	case <-time.After(2 * time.Second):
		t.Fatal("wallet never posted")
	}
	h.fault.Store(0)
	e.Now = func() time.Time { return time.Now().Add(time.Minute) }
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if _, err := e.Recover(ctx, "local"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	close(h.resume)
	if (<-done).code != 202 {
		t.Fatal("stale result won")
	}
	r := h.check(h.play(token, "play"), 95000000)
	_, err := h.db.Exec(ctx, "UPDATE assignments SET enabled=false WHERE operator='local'")
	must(t, err)
	if ran, err := e.Expire(ctx, "local"); ran || err != nil {
		t.Fatal("early expiry")
	}
	e.Now = func() time.Time { return time.Now().Add(time.Hour) }
	wg.Go(func() {
		_, err := e.Expire(ctx, "local")
		if err != nil {
			t.Error(err)
		}
	})
	wg.Go(func() { h.end(token, "race", r.ID) })
	wg.Wait()
	h.settled(e, r.ID)
	if h.play(token, "disabled").code == 200 {
		t.Fatal("disabled game")
	}
}

func TestRecoveryBeforeSend(t *testing.T) {
	h, e := recovery(t)
	ctx := t.Context()
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	s, err := (sessions.Store{DB: h.db}).Find(ctx, token)
	must(t, err)
	crash := e
	crash.Wallet = nil
	if crash.Run(ctx, s, rounds.Command{Action: "play", Key: "pre", Amount: 1000000, Mode: "BONUS"}).Code != 202 {
		t.Fatal("reservation")
	}
	if ran, _ := e.Recover(ctx, "local"); ran {
		t.Fatal("stole lease")
	}
	e.Now = func() time.Time { return time.Now().Add(time.Minute) }
	_, err = e.Recover(ctx, "local")
	must(t, err)
	r := h.check(h.play(token, "pre"), 95000000)
	e.Now = func() time.Time { return time.Now().Add(time.Hour) }
	if ran, err := e.Expire(ctx, "local"); !ran || err != nil {
		t.Fatal("tab closed", err)
	}
	h.settled(e, r.ID)
}

const testDB = "postgres://simulator@db/rgs_test?sslmode=disable"

// Use the actual browser handler in a killable child process. The signed
// wallet and both journals outlive API and worker restarts.
func TestBrowserChild(t *testing.T) {
	if os.Getenv("RGS_TEST_CHILD") != "yes" {
		t.SkipNow()
	}
	var config delivery.Bootstrap
	must(t, json.NewDecoder(os.Stdin).Decode(&config))
	db, err := pgxpool.New(context.Background(), testDB)
	must(t, err)
	client, err := config.Client()
	must(t, err)
	rel, err := catalog.Load(orchard.Math(), []int64{1000000})
	must(t, err)
	app := Server{Store: sessions.Store{DB: db}, Release: rel, Game: gameOrigin, Operators: map[string]Operator{"local": {Wallet: client}}}
	srv := httptest.NewServer(app.Handler())
	must(t, json.NewEncoder(os.Stdout).Encode(srv.URL))
	select {}
}
func (h *harness) process(worker bool) func() {
	t := h.t
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestBrowserChild$")
	if worker {
		cmd = exec.CommandContext(t.Context(), "/tmp/rgs", "worker")
	}
	cmd.Env = append(os.Environ(), "RGS_TEST_CHILD=yes", "RGS_DATABASE_URL="+testDB)
	raw, err := json.Marshal(h.bootstrap)
	must(t, err)
	cmd.Stdin = bytes.NewReader(raw)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	must(t, err)
	must(t, cmd.Start())
	stop := sync.OnceFunc(func() { cmd.Process.Kill(); cmd.Wait() })
	t.Cleanup(stop)
	if !worker {
		var endpoint string
		must(t, json.NewDecoder(out).Decode(&endpoint))
		h.app.URL = endpoint
	}
	return stop
}
func TestRecoveryRestart(t *testing.T) {
	h, e := recovery(t)
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	r := h.check(h.play(token, "play"), 95000000)
	stopWorker, stopAPI := h.process(true), h.process(false)
	h.fault.Store(4)
	if got := h.end(token, "end", r.ID); got.code != 202 {
		t.Fatal("lost response", got.code)
	}
	stopAPI()
	stopWorker()
	h.fault.Store(0)
	h.process(false)
	h.process(true)
	h.process(true)
	until := time.Now().Add(12 * time.Second)
	for {
		got := h.end(token, "end", r.ID)
		if got.code != 202 || time.Now().After(until) {
			h.check(got, 102500000)
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	h.settled(e, r.ID)
}

func TestRecoveryEscalation(t *testing.T) {
	h, e := recovery(t)
	ctx := t.Context()
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	h.fault.Store(1)
	if h.play(token, "timeout").code != 202 {
		t.Fatal("timeout")
	}
	var due time.Time
	var escalated bool
	now := time.Now()
	e.Now = func() time.Time { return now }
	for version := 1; version <= 8; version++ {
		must(t, h.db.QueryRow(ctx, "SELECT due,escalated FROM wallet_operations").Scan(&due, &escalated))
		if !due.After(now) || due.After(now.Add(time.Second<<version)) || escalated != (version >= 8) {
			t.Fatal("unexpected retry", version)
		}
		if ran, err := e.Recover(ctx, "local"); err != nil || ran {
			t.Fatal("early retry")
		}
		now = due
		if version == 8 {
			h.fault.Store(0)
		}
		if ran, err := e.Recover(ctx, "local"); err != nil || !ran {
			t.Fatal("missing retry", err)
		}
	}
	r := h.check(h.play(token, "timeout"), 95000000)
	h.check(h.end(token, "end", r.ID), 102500000)
	h.settled(e, r.ID)
}

func TestRecoveryUpgrade(t *testing.T) {
	h, e := recovery(t)
	ctx := t.Context()
	schema := "upgrade_" + strings.ToLower(rand.Text())
	_, err := h.db.Exec(ctx, "CREATE SCHEMA "+schema)
	must(t, err)
	defer h.db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
	cfg := h.db.Config()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	must(t, err)
	defer db.Close()
	core, err := os.ReadFile("../../migrations/001_core.sql")
	must(t, err)
	_, err = db.Exec(ctx, string(core)+";CREATE TABLE rgs_migrations(version int PRIMARY KEY);INSERT INTO rgs_migrations VALUES(1)")
	must(t, err)
	store := sessions.Store{DB: db}
	must(t, store.Seed(ctx, "local", e.Release.Digest))
	// Seed the v1 schema as it existed before the current session writer.
	ref := rand.Text()
	_, err = db.Exec(ctx, `INSERT INTO game_sessions(ref,operator,launch_key,fingerprint,code,player,external_id,game,digest,currency,country,device,language,demo,demo_balance)
 VALUES ($1,'local','old','old','code','demo-player','old',$2,$3,'USD','','desktop','en',true,100000000)`, ref, sessions.Game, e.Release.Digest)
	must(t, err)
	var id int64
	must(t, db.QueryRow(ctx, `INSERT INTO rounds(operator,demo,player,session_ref,mode,amount,debit,payout,outcome,status)
 SELECT operator,demo,player,ref,'BONUS',1000000,5000000,7500000,0,'OPEN' FROM game_sessions WHERE ref=$1 RETURNING id`, ref).Scan(&id))
	must(t, migrations.Apply(ctx, db))
	must(t, migrations.Apply(ctx, db))
	e.DB = db
	must(t, e.Backfill(ctx))
	event, err := e.SupportReplay(ctx, "local", id)
	must(t, err)
	if event.Multiplier.String() != "7.50" {
		t.Fatal("old event")
	}
}
