//go:build integration && recovery

package server

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/examples/operator"
	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/wallet"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Three different processes, with the backup and WAL switch outside Go.
// Only the recovered cluster is used for RGS reads in the final phase.
func TestRestore(t *testing.T) {
	ctx := t.Context()
	switch os.Getenv("RESTORE_PHASE") {
	case "seed":
		h := setup(t, "never", 750)
		pkg := platform.Package{Game: "prism", Files: map[string][]byte{}}
		for _, name := range []string{"index.html", "prism.css", "game.js", "index.json", "pulse.csv", "pulse.jsonl"} {
			data, err := os.ReadFile("../../examples/prism/" + name)
			must(t, err)
			pkg.Files[name] = data
		}
		raw, err := json.Marshal(pkg)
		must(t, err)
		rel, err := pkg.Load(raw)
		must(t, err)
		_, err = h.db.Exec(ctx, `WITH g AS (INSERT INTO games VALUES('prism') RETURNING id),
 s AS (INSERT INTO studio_games SELECT id,'orchard' FROM g RETURNING game)
 INSERT INTO packages(game,digest,content,uploader,approver,status)
 SELECT game,$1,$2,'maker','publisher','approved' FROM s`, rel.Digest, raw)
		must(t, err)
		token := h.token(h.init(h.player()))
		h.check(h.auth(token), 100000000)
		round := h.check(h.play(token, "old"), 95000000)
		h.check(h.end(token, "close-old", round.ID), 102500000)
		// Only the disposable fixture has its diagnostic timestamps backdated.
		_, err = h.db.Exec(ctx, "UPDATE delivery_attempts SET started_at='2020-01-05 12:00Z',finished_at='2020-01-05 12:01Z'")
		must(t, err)
		month := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		for _, want := range []int64{1, 1, 0} {
			got, err := journal.ArchiveMonth(ctx, h.db, month, 1)
			must(t, err)
			if got != want {
				t.Fatalf("moved %d attempts, want %d", got, want)
			}
		}
		h.check(h.play(token, "old"), 95000000)
	case "fault":
		h := setup(t, "never", 750)
		token := h.token(h.init(h.player()))
		h.check(h.auth(token), 100000000)
		round := h.check(h.play(token, "new"), 95000000)
		h.fault.Store(4)
		if h.end(token, "close-new", round.ID).code != 202 {
			t.Fatal("expected lost credit response")
		}
		_, err := h.db.Exec(ctx, "UPDATE assignments SET enabled=false")
		must(t, err)
	case "verify":
		verifyRestored(t, ctx)
	default:
		t.Skip("use make test-restore")
	}
}

func verifyRestored(t *testing.T, ctx context.Context) {
	db, err := pgxpool.New(ctx, "postgres://simulator@db:5433/rgs_test?sslmode=disable")
	must(t, err)
	defer db.Close()
	ledger, err := pgxpool.New(ctx, "postgres://simulator@db:5432/wallet_test?sslmode=disable")
	must(t, err)
	defer ledger.Close()
	var ok bool
	must(t, db.QueryRow(ctx, `SELECT NOT pg_is_in_recovery()
 AND NOT EXISTS(SELECT FROM assignments WHERE enabled)
 AND (SELECT count(*) FROM rounds)=2 AND (SELECT count(*) FROM wallet_operations WHERE status='pending')=1
 AND (SELECT count(*) FROM archived_attempts)=2 AND (SELECT count(*) FROM attempt_history)=4`).Scan(&ok))
	if !ok {
		t.Fatal("missing WAL tail, archive or freeze")
	}
	var digest string
	var content []byte
	must(t, db.QueryRow(ctx, "SELECT digest,content FROM packages WHERE game='prism' AND status='approved'").Scan(&digest, &content))
	if platform.Digest(content) != digest {
		t.Fatal("package integrity")
	}
	var pkg platform.Package
	must(t, json.Unmarshal(content, &pkg))
	rel, err := pkg.Load(content)
	must(t, err)
	if rel.Modes["PULSE"] == nil {
		t.Fatal("restored math unavailable")
	}
	p := profile("sandbox.local.wallet")
	sim, err := operator.New(ctx, ledger, p)
	must(t, err)
	srv := httptest.NewTLSServer(sim)
	defer srv.Close()
	c, err := wallet.New(srv.URL+"/v1/wallet", srv.Client().Transport, "key", p)
	must(t, err)
	release, err := catalog.Load(orchard.Math(), []int64{1000000})
	must(t, err)
	release.Digest = "fixture-never-750"
	engine := rounds.Engine{DB: db, Release: release, Wallet: c, Now: func() time.Time { return time.Now().Add(time.Minute) }}
	h := &harness{db: db, ledger: ledger, t: t}
	compare := h.compare()
	must(t, compare.Compare(ctx, "finance", time.Now().Add(-time.Hour), time.Now().Add(time.Hour)))
	must(t, db.QueryRow(ctx, "SELECT count(*)=1 FROM cases WHERE NOT resolved").Scan(&ok))
	if !ok {
		t.Fatal("lost acknowledgement not detected")
	}
	sent, err := engine.Recover(ctx, "local")
	must(t, err)
	if !sent {
		t.Fatal("no recovery")
	}
	for _, key := range []string{"old", "new"} {
		var s sessions.Session
		var id int64
		must(t, db.QueryRow(ctx, `SELECT s.ref,s.operator,s.player,s.external_id,s.game,s.digest,s.currency,s.authenticated,r.id
 FROM commands c JOIN rounds r ON r.id=c.round_id JOIN game_sessions s ON s.ref=r.session_ref WHERE c.key=$1`, key).Scan(&s.Ref, &s.Operator, &s.Player, &s.External, &s.Game, &s.Digest, &s.Currency, &s.Authenticated, &id))
		old := rounds.Command{Action: "play", Key: key, Amount: 1000000, Mode: "BONUS"}
		result := engine.Run(ctx, s, old)
		var body struct{ Round rounds.Round }
		if result.Code != 200 || json.Unmarshal(result.Body, &body) != nil || body.Round.ID != id {
			t.Fatal("round changed on retry")
		}
		if engine.Run(ctx, s, rounds.Command{Action: "end", Key: "close-" + key, BetID: id}).Code != 200 {
			t.Fatal("credit replay")
		}
		old.Key = "frozen"
		if engine.Run(ctx, s, old).Code != 400 {
			t.Fatal("new wagers enabled during recovery")
		}
		if _, err := engine.SupportReplay(ctx, "local", id); err != nil {
			t.Fatal("pinned replay unavailable")
		}
	}
	must(t, compare.Compare(ctx, "finance", time.Now().Add(-time.Hour), time.Now().Add(time.Hour)))
	must(t, db.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM cases WHERE NOT resolved)
 AND (SELECT count(*) FROM rounds WHERE status='CLOSED')=2
 AND (SELECT count(*) FROM wallet_operations WHERE status='applied')=4
 AND (SELECT count(*) FROM commands WHERE http_status=200)=4
 AND (SELECT count(*) FROM attempt_history)=5`).Scan(&ok))
	if !ok {
		t.Fatal("recovery mismatch")
	}
	must(t, ledger.QueryRow(ctx, `SELECT count(*)=4 AND count(*) FILTER(WHERE action='win')=2 AND (SELECT sum(balance) FROM accounts)=205000000 FROM entries`).Scan(&ok))
	if !ok {
		t.Fatal("ledger divergence")
	}
	t.Log("restored Prism, archived attempts and WAL tail; 2 debits, 2 credits, 0 unresolved differences")
}
