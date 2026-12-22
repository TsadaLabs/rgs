//go:build integration && recovery

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/internal/journal"
)

func TestRecoveryDecisions(t *testing.T) {
	for _, scenario := range []string{"refund", "restore", "race"} {
		t.Run(scenario, func(t *testing.T) {
			h, e := recovery(t)
			ctx := t.Context()
			token := h.token(h.init(h.player()))
			h.check(h.auth(token), 100000000)
			h.fault.Store(4)
			if h.play(token, "held").code != 202 {
				t.Fatal("expected uncertain debit")
			}
			var id int64
			must(t, h.db.QueryRow(ctx, "SELECT id FROM rounds").Scan(&id))
			act := func(actor, action string) error {
				return e.Decide(ctx, "local", actor, action, "fixture integrity incident", id)
			}
			if act("alice", "request") == nil {
				t.Fatal("refund for timeout")
			}
			_, err := h.db.Exec(ctx, "UPDATE books SET payload='invalid'")
			must(t, err)
			e.Now = func() time.Time { return time.Now().Add(time.Minute) }
			h.fault.Store(0)
			_, err = e.Recover(ctx, "local")
			must(t, err)
			var status string
			must(t, h.db.QueryRow(ctx, "SELECT status FROM rounds").Scan(&status))
			if status != "HELD" || h.end(token, "early", id).code == 200 || h.play(token, "held").code != 202 {
				t.Fatal("hold", status)
			}
			if _, err = e.SupportReplay(ctx, "local", id); err == nil {
				t.Fatal("held replay")
			}
			must(t, act("alice", "request"))
			if act("alice", "approve") == nil {
				t.Fatal("self approval")
			}
			switch scenario {
			case "refund":
				must(t, act("bob", "approve"))
			case "restore":
				must(t, act("bob", "restore"))
			case "race":
				done := make(chan error, 2)
				go func() { done <- act("bob", "approve") }()
				go func() { done <- act("bob", "restore") }()
				a, b := <-done, <-done
				if (a == nil) == (b == nil) {
					t.Fatal("two or zero decisions", a, b)
				}
			}
			must(t, h.db.QueryRow(ctx, "SELECT status FROM rounds").Scan(&status))
			if status == "OPEN" {
				r := h.check(h.play(token, "held"), 95000000)
				if r.ID != id || act("bob", "approve") == nil || act("alice", "request") == nil {
					t.Fatal("refund after disclosure")
				}
				h.check(h.end(token, "end", id), 102500000)
				h.settled(e, id)
			} else {
				if status != "REFUND_PENDING" || h.end(token, "end", id).code == 200 {
					t.Fatal(status)
				}
				_, err = e.Recover(ctx, "local")
				must(t, err)
				must(t, h.db.QueryRow(ctx, "SELECT status FROM rounds").Scan(&status))
				if status != "REFUNDED" || h.play(token, "held").code != 409 {
					t.Fatal("refund", status)
				}
				h.check(h.auth(token), 100000000)
			}
			var count int
			must(t, h.db.QueryRow(ctx, "SELECT count(*) FROM audit WHERE action IN ('request','restore','approve') AND target=$1", strconv.FormatInt(id, 10)).Scan(&count))
			if count != 2 {
				t.Fatal("approval audit", count)
			}
			must(t, h.ledger.QueryRow(ctx, "SELECT count(*) FROM entries WHERE action IN ('refund','win')").Scan(&count))
			if count != 1 {
				t.Fatal("more than one settlement")
			}
		})
	}
}

func TestRecoveryJournal(t *testing.T) {
	h, _ := recovery(t)
	ctx := t.Context()
	token := h.token(h.init(h.player()))
	h.check(h.auth(token), 100000000)
	r := h.check(h.play(token, "play"), 95000000)
	h.check(h.end(token, "end", r.ID), 102500000)
	check := func(sql string, args ...any) { _, err := h.ledger.Exec(ctx, sql, args...); must(t, err) }
	start := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
	end := start.Add(3 * time.Hour)
	check("UPDATE entries SET created_at=$1 WHERE action='win'", end)
	compare := func(ctx context.Context, want string) {
		must(t, h.compare().Compare(ctx, "finance", start, end))
		var actual string
		must(t, h.db.QueryRow(ctx, "SELECT coalesce(string_agg(reason,',' ORDER BY reason),'') FROM cases WHERE NOT resolved").Scan(&actual))
		if actual != want {
			t.Fatalf("expected %q got %q", want, actual)
		}
	}
	compare(ctx, "")
	for _, m := range []struct{ field, value, original string }{{"amount", "4.00", "5.00"}, {"currency", "EUR", "USD"}, {"status", "rejected", "applied"}} {
		column := "request"
		if m.field == "status" {
			column = "receipt"
		}
		sql := fmt.Sprintf("UPDATE entries SET %s=jsonb_set(%s,'{%s}',to_jsonb($1::text)) WHERE action='bet'", column, column, m.field)
		check(sql, m.value)
		compare(ctx, m.field)
		check(sql, m.original)
		compare(ctx, "")
	}
	// Hide one receipt on each side in turn and replay the missing record.
	check("CREATE TABLE saved_receipt AS SELECT * FROM entries WHERE action='win'")
	check("DELETE FROM entries WHERE action='win'")
	compare(ctx, "missing in wallet")
	check("INSERT INTO entries SELECT * FROM saved_receipt")
	check("DROP TABLE saved_receipt")
	compare(ctx, "")
	check("UPDATE entries SET created_at=$1 WHERE action='win'", start)
	_, err := h.db.Exec(ctx, `CREATE TABLE saved_operation AS SELECT * FROM wallet_operations WHERE action='win';
 CREATE TABLE saved_attempt AS SELECT * FROM delivery_attempts WHERE operation IN (SELECT id FROM saved_operation);
 DELETE FROM delivery_attempts WHERE operation IN (SELECT id FROM saved_operation);
 DELETE FROM wallet_operations WHERE action='win'`)
	must(t, err)
	compare(ctx, "missing in RGS")
	_, err = h.db.Exec(ctx, `INSERT INTO wallet_operations SELECT * FROM saved_operation;
 INSERT INTO delivery_attempts SELECT * FROM saved_attempt; DROP TABLE saved_attempt,saved_operation`)
	must(t, err)
	compare(ctx, "")
	// Ensure a later write cannot change either the second page or its membership.
	_, err = h.db.Exec(ctx, `WITH inserted AS (
 INSERT INTO rounds(operator,demo,player,session_ref,mode,amount,debit,payout,outcome,status)
 SELECT operator,demo,player,session_ref,mode,amount,debit,payout,outcome,status FROM rounds CROSS JOIN generate_series(1,100) RETURNING id)
 INSERT INTO wallet_operations(id,round_id,action,units) SELECT 'page-'||id,id,'bet',1000000 FROM inserted`)
	must(t, err)
	q := url.Values{"from": {start.Format(time.RFC3339)}, "to": {end.Format(time.RFC3339)}}
	path := func() string { return "/v1/transactions?" + q.Encode() }
	page := func(want int) string {
		resp := h.signed("local", path())
		if resp.code != 200 {
			t.Fatal("export", resp.code)
		}
		var p journal.Page
		must(t, json.Unmarshal(resp.body, &p))
		var items []struct{ Status string }
		must(t, json.Unmarshal(p.Items, &items))
		if len(items) != want || items[want-1].Status != "pending" {
			t.Fatal("snapshot", len(items))
		}
		return p.Next
	}
	cur := page(100)
	if cur == "" {
		t.Fatal("missing cursor")
	}
	q.Set("cursor", cur)
	_, err = h.db.Exec(ctx, "UPDATE wallet_operations SET status='applied'")
	must(t, err)
	if page(2) != "" || page(2) != "" || h.signed("other", path()).code != 400 {
		t.Fatal("snapshot scope")
	}
	q.Set("to", end.Add(time.Hour).Format(time.RFC3339))
	if h.signed("local", path()).code != 400 {
		t.Fatal("window mismatch")
	}
}
