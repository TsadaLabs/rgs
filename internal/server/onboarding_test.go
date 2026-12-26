//go:build integration && recovery

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

type broken struct {
	caller
	lastBet string
}

func (b *broken) Call(ctx context.Context, q wallet.Request) (wallet.Receipt, int64, error) {
	r, n, err := b.caller.Call(ctx, q)
	if q.Action == "bet" && r.Status == "applied" {
		if q.ID == b.lastBet {
			r.Reference = "changed-on-retry"
		}
		b.lastBet = q.ID
	}
	return r, n, err
}

func TestOnboardChecks(t *testing.T) {
	h, e := recovery(t)
	p := h.player()
	launch := h.init(p)
	verify := func(key string) result {
		raw, _ := json.Marshal(map[string]string{"session_ref": launch.Ref})
		req, _ := http.NewRequest("POST", h.app.URL+"/v1/self-validate", bytes.NewReader(raw))
		req.Header.Set("X-Operator-ID", "local")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		must(t, h.operators["local"].Signing.Sign(req, "key"))
		return h.send(req)
	}
	if verify("off").code != 403 {
		t.Fatal("outside sandbox")
	}
	op := h.operators["local"]
	op.Sandbox = true
	h.operators["local"] = op
	if verify("ordinary").code != 403 {
		t.Fatal("ordinary account")
	}
	ctx := t.Context()
	_, err := h.db.Exec(ctx, "INSERT INTO validation_sessions(ref) VALUES($1)", launch.Ref)
	must(t, err)
	result := verify("run")
	var report validation
	must(t, json.Unmarshal(result.body, &report))
	if !report.Passed || !bytes.Equal(verify("run").body, result.body) || verify("changed").code != 409 {
		t.Fatal("validation", result.code)
	}
	p = h.player()
	s := sessions.Session{Game: sessions.Game, Ref: h.init(p).Ref, External: p["session_id"], Player: p["player_id"], Currency: "USD"}
	bad := probe(ctx, s, &broken{caller: e.Wallet})
	if bad.Passed || len(bad.Failures) != 2 || !strings.HasPrefix(bad.Failures[0], "duplicate:") {
		t.Fatal("diagnosis")
	}
	data, _ := json.Marshal(bad)
	if bytes.Contains(data, []byte(s.Player)) || bytes.Contains(data, []byte(s.External)) {
		t.Fatal("sensitive diagnostic")
	}
}

func TestOnboardPolicyAndReporting(t *testing.T) {
	h, e := recovery(t)
	ctx := t.Context()
	first := h.token(h.init(h.player()))
	h.check(h.auth(first), 100000000)
	exec := func(sql string) { _, err := h.db.Exec(ctx, sql); must(t, err) }
	exec("UPDATE assignments SET max_units=4000000 WHERE operator='local'")
	if h.play(first, "blocked").code != 400 {
		t.Fatal("cost limit ignored")
	}
	exec("UPDATE assignments SET max_units=5000000 WHERE operator='local'")
	r := h.check(h.play(first, "initial"), 95000000)
	summary := func(turnover, paid, open, count int64) {
		exec("REFRESH MATERIALIZED VIEW CONCURRENTLY daily")
		var a, b, c, d int64
		must(t, h.db.QueryRow(ctx, "SELECT sum(turnover),sum(paid),sum(outstanding),sum(refunds) FROM daily WHERE operator='local'").Scan(&a, &b, &c, &d))
		if a != turnover || b != paid || c != open || d != count {
			t.Fatal("unexpected totals", a, b, c, d)
		}
	}
	summary(0, 0, 5000000, 0)
	h.fault.Store(4)
	if h.end(first, "end", r.ID).code != 202 {
		t.Fatal("pending win")
	}
	exec("UPDATE assignments SET enabled=false WHERE operator='local'")
	h.fault.Store(0)
	e.Now = func() time.Time { return time.Now().Add(time.Minute) }
	_, err := e.Recover(ctx, "local")
	must(t, err)
	h.check(h.end(first, "end", r.ID), 102500000)
	if h.play(first, "paused").code != 400 {
		t.Fatal("pause ignored")
	}
	summary(5000000, 7500000, 0, 0)
	exec("UPDATE assignments SET enabled=true WHERE operator='local'")
	second := h.token(h.init(h.player()))
	h.check(h.auth(second), 100000000)
	h.fault.Store(4)
	if h.play(second, "bad").code != 202 {
		t.Fatal("debit")
	}
	exec("UPDATE books SET payload='invalid'")
	h.fault.Store(0)
	_, err = e.Recover(ctx, "local")
	must(t, err)
	var held int64
	must(t, h.db.QueryRow(ctx, "SELECT id FROM rounds WHERE status='HELD'").Scan(&held))
	must(t, e.Decide(ctx, "local", "first", "request", "damaged", held))
	must(t, e.Decide(ctx, "local", "second", "approve", "checked", held))
	_, err = e.Recover(ctx, "local")
	must(t, err)
	summary(5000000, 7500000, 0, 1)
	var net int64
	must(t, h.ledger.QueryRow(ctx, "SELECT sum(before_units-after_units) FROM entries").Scan(&net))
	if net != 5000000-7500000 {
		t.Fatal("GGR mismatch")
	}
	exec("UPDATE assignments SET max_units=9007199254740991 WHERE operator='local'")
}
