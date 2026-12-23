package admin

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

// A preview keeps the original actor for audit, independent release approval
// and refund decisions. Only its effective permissions and scope change.
type workspace struct {
	identity
	Studio     string `json:"studio,omitempty"`
	CanPreview bool   `json:"canPreview"`
	Hosted     bool   `json:"hosted"`
	Version    string `json:"version,omitempty"`
	Source     string `json:"source,omitempty"`
}

func (s *Server) workspace(w http.ResponseWriter, r *http.Request) {
	token := key(r, "console")
	session, ok := s.sessions.get(token, false)
	if !ok {
		// HostedOwner is opt-in on the private, single-owner demo listener.
		// The trusted reverse proxy must authenticate every route before forwarding.
		if !s.HostedOwner || r.URL.Path != "/api/session" {
			w.WriteHeader(401)
			return
		}
		session = entry{user: users["owner"]}
		if !s.audit(r, session.user, "login", "", "sandbox owner") {
			w.WriteHeader(503)
			return
		}
		cookie(w, "console", s.sessions.put(session, 30*time.Minute), 1800)
	}
	if r.URL.Path == "/api/preview" {
		if session.user.Actor != "owner" {
			w.WriteHeader(403)
			return
		}
		var in struct{ Role, Scope string }
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if dec.Decode(&in) != nil || len(in.Scope) > 40 {
			w.WriteHeader(400)
			return
		}
		next := users["owner"]
		next.Role = in.Role
		var check string
		session.studio = ""
		switch in.Role {
		case "studio":
			check = "SELECT id FROM studios WHERE id=$1"
			session.studio = in.Scope
		case "operator", "support", "finance":
			check = "SELECT operator FROM sandbox_wallets WHERE operator=$1"
			next.Operator = in.Scope
		case "owner", "publisher", "admin":
			if in.Scope != "" {
				w.WriteHeader(400)
				return
			}
		default:
			w.WriteHeader(400)
			return
		}
		if check != "" {
			var id string
			if err := s.Engine.DB.QueryRow(r.Context(), check, in.Scope).Scan(&id); err != nil {
				if err == pgx.ErrNoRows {
					w.WriteHeader(400)
				} else {
					w.WriteHeader(503)
				}
				return
			}
		}
		reason := "from " + session.user.Role
		if in.Scope != "" {
			reason += " · " + in.Scope
		}
		if !s.audit(r, session.user, "switch role", in.Role, reason) {
			w.WriteHeader(503)
			return
		}
		// Consume the old session once, keeping the original expiration.
		if _, ok := s.sessions.get(token, true); !ok {
			w.WriteHeader(401)
			return
		}
		session.user = next
		ttl := time.Until(session.until)
		if ttl < time.Second {
			w.WriteHeader(401)
			return
		}
		cookie(w, "console", s.sessions.put(session, ttl), int(ttl.Seconds()))
	}
	ws := workspace{identity: session.user, Studio: session.studio, CanPreview: session.user.Actor == "owner", Hosted: s.HostedOwner}
	if s.HostedOwner {
		ws.Version = os.Getenv("RGS_CONSOLE_VERSION")
		ws.Source = os.Getenv("RGS_CONSOLE_SOURCE")
	}
	write(w, ws)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	session, ok := s.sessions.get(key(r, "console"), false)
	if !ok {
		w.WriteHeader(401)
		return
	}
	if session.user.Role != "owner" {
		w.WriteHeader(403)
		return
	}
	q := r.URL.Query()
	days := map[string]int{"7": 7, "14": 14, "30": 30}[q.Get("days")]
	currency, source := q.Get("currency"), q.Get("source")
	if days == 0 || (currency != "USD" && currency != "EUR") || (source != "wallet" && source != "demo") {
		w.WriteHeader(400)
		return
	}
	var raw json.RawMessage
	if s.Engine.DB.QueryRow(r.Context(), dashboardSQL, days, currency, source == "demo").Scan(&raw) != nil {
		w.WriteHeader(503)
		return
	}
	write(w, raw)
}

// Use one snapshot and one currency. Turnover and payouts use the same
// settlement time and CLOSED filter as the daily reconciliation view.
const dashboardSQL = `WITH period AS (
 SELECT (now() AT TIME ZONE 'UTC')::date AS today
), settled AS (
 SELECT r.operator,r.player,r.debit,r.payout,(coalesce(r.finished_at,r.created_at) AT TIME ZONE 'UTC')::date AS day
 FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref CROSS JOIN period w
 WHERE r.operator NOT LIKE '@preview:%' AND r.status='CLOSED' AND s.currency=$2 AND r.demo=$3
 AND coalesce(r.finished_at,r.created_at) >= ((w.today-($1::int-1))::timestamp AT TIME ZONE 'UTC')
), series AS (
 SELECT w.today-i AS day FROM period w CROSS JOIN generate_series(0,$1::int-1) i
)
SELECT jsonb_build_object(
 'players',(SELECT count(DISTINCT (operator,player)) FROM settled),
 'series',(SELECT jsonb_agg(x ORDER BY x.day) FROM (
 SELECT d.day::text AS day,count(s.debit) AS bets,coalesce(sum(s.debit),0) AS wagered,coalesce(sum(s.payout),0) AS paid
 FROM series d LEFT JOIN settled s USING(day) GROUP BY d.day)x),
 'activeGames',(SELECT count(DISTINCT game) FROM assignments JOIN sandbox_wallets USING(operator) WHERE enabled),
 'operators',(SELECT count(DISTINCT operator) FROM assignments JOIN sandbox_wallets USING(operator) WHERE enabled),
 'held',(SELECT count(*) FROM rounds WHERE status='HELD'),
 'discrepancies',(SELECT count(*) FROM cases WHERE NOT resolved),
 'wallets',coalesce((SELECT jsonb_agg(x) FROM (
 SELECT operator,ready=generation AS connected,
 (SELECT count(*) FROM wallet_operations o JOIN rounds r ON o.round_id=r.id WHERE r.operator=w.operator AND o.status='pending') AS pending
 FROM sandbox_wallets w ORDER BY operator)x),'[]'),
 'recent',coalesce((SELECT jsonb_agg(x) FROM (
 SELECT r.operator,r.id,r.status,r.created_at,s.game,r.debit,r.payout FROM rounds r JOIN game_sessions s ON s.ref=r.session_ref
 WHERE r.operator NOT LIKE '@preview:%' AND s.currency=$2 AND r.demo=$3 ORDER BY r.id DESC LIMIT 8)x),'[]')
)`
