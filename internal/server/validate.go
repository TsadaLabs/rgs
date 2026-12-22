package server

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/wallet"
	"net/http"
)

type validation struct {
	Passed   bool     `json:"passed"`
	Failures []string `json:"failures"`
}
type caller interface {
	Call(context.Context, wallet.Request) (wallet.Receipt, int64, error)
}

// The launcher provisions a dedicated 100.00 fixture account. Probes are
// deterministic per fixture so a crash cannot duplicate a mutation.
func probe(ctx context.Context, s sessions.Session, c caller) validation {
	out := validation{Failures: []string{}}
	fail := func(name string) { out.Failures = append(out.Failures, name) }
	request := func(action, label, amount, bet string) wallet.Request {
		q := s.Request(action)
		if action != "balance" {
			q.ID = fmt.Sprintf("%x", sha256.Sum256([]byte(s.Ref+"/"+label+"/"+action)))
		}
		if amount != "" {
			q.Round = "check-" + s.Ref + "-" + label
			q.Amount = amount
			q.Bet = bet
		}
		return q
	}
	balance := func() {
		if _, v, err := c.Call(ctx, s.Request("balance")); err != nil || v != 100000000 {
			fail("balance: expected 100.00 on the isolated account")
		}
	}
	balance()
	refused := request("bet", "decline", "101.00", "")
	if r, _, err := c.Call(ctx, refused); err != nil || r.Status != "rejected" || r.Reason != "INSUFFICIENT_FUNDS" {
		fail("decline: expected insufficient funds")
	}
	for _, action := range []string{"win", "refund"} {
		bet := request("bet", action, "1.00", "")
		receipt, n, err := c.Call(ctx, bet)
		if err != nil || receipt.Status != "applied" || n != 99000000 {
			fail("bet: expected a debit of 1.00")
			continue
		}
		if r, _, err := c.Call(ctx, bet); err != nil || r != receipt {
			fail("duplicate: expected the original receipt")
		}
		status := s.Request("status")
		status.ID = bet.ID
		if r, _, err := c.Call(ctx, status); err != nil || r != receipt {
			fail("status: expected the original applied debit")
		}
		credit := request(action, action, "1.00", bet.ID)
		r, n, err := c.Call(ctx, credit)
		if err != nil || r.Status != "applied" || n != 100000000 {
			fail(action + ": expected one credit of 1.00")
		}
		if dup, _, err := c.Call(ctx, credit); err != nil || dup != r {
			fail(action + ": inconsistent duplicate")
		}
	}
	balance()
	out.Passed = len(out.Failures) == 0
	return out
}

func (s Server) validate(w http.ResponseWriter, r *http.Request, op string, operator Operator) {
	if !operator.Sandbox || operator.Wallet == nil {
		fail(w, 403)
		return
	}
	var input struct {
		Ref string `json:"session_ref"`
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" || len(key) > 256 || !decode(r, &input, "session_ref") {
		fail(w, 400)
		return
	}
	ctx := r.Context()
	var session sessions.Session
	var report json.RawMessage
	var prior string
	err := s.Store.DB.QueryRow(ctx, `UPDATE validation_sessions v SET command=coalesce(v.command,$3)
 FROM game_sessions s WHERE s.ref=v.ref AND s.operator=$1 AND s.ref=$2 AND NOT s.demo AND s.expires>now()
 RETURNING s.ref,s.player,s.external_id,s.game,s.currency,v.report,v.command`, op, input.Ref, key).Scan(&session.Ref, &session.Player, &session.External, &session.Game, &session.Currency, &report, &prior)
	if err != nil {
		fail(w, 403)
		return
	}
	if prior != key {
		fail(w, 409)
		return
	}
	if report == nil {
		result := probe(ctx, session, operator.Wallet)
		if s.Store.DB.QueryRow(ctx, "UPDATE validation_sessions SET report=coalesce(report,$2) WHERE ref=$1 RETURNING report", session.Ref, result).Scan(&report) != nil {
			fail(w, 503)
			return
		}
	}
	respond(w, 200, report)
}
