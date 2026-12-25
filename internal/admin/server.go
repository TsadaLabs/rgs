// Package admin serves the sandbox support console on its own listener.
package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/TsadaLabs/rgs/examples"
	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/jackc/pgx/v5"
)

type Server struct {
	HostedOwner bool
	Engine      rounds.Engine
	Compare     journal.Comparator
	sessions    tickets
}

func (s *Server) audit(r *http.Request, u identity, action, target, reason string) bool {
	_, err := s.Engine.DB.Exec(r.Context(), "INSERT INTO audit(actor,operator,action,target,reason) VALUES($1,$2,$3,$4,$5)", u.Actor, u.Operator, action, target, reason)
	return err == nil
}

func (s *Server) Sandbox(static http.Handler) (http.Handler, func()) {
	s.sessions.data = map[string]entry{}
	mux := http.NewServeMux()
	stop := func() {}
	if !s.HostedOwner {
		stop = s.sandboxOIDC(mux)
	}
	mux.HandleFunc("POST /api/session", s.workspace)
	mux.HandleFunc("POST /api/preview", s.workspace)
	mux.HandleFunc("GET /api/dashboard", s.dashboard)
	mux.Handle("/", static)
	mux.HandleFunc("GET /api/me", s.api)
	mux.HandleFunc("GET /api/panel/prism.zip", func(w http.ResponseWriter, r *http.Request) {
		if s.HostedOwner {
			http.NotFound(w, r)
			return
		}
		session, ok := s.sessions.get(key(r, "console"), false)
		if !ok || session.user.Role != "owner" {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=prism.zip")
		if err := examples.Prism(w); err != nil {
			panic(http.ErrAbortHandler)
		}
	})
	mux.HandleFunc("GET /api/panel/cover/{digest}", s.cover)
	mux.HandleFunc("GET /api/panel", s.panel)
	mux.HandleFunc("GET /api/panel/preview/{digest}", s.preview)
	mux.HandleFunc("POST /api/panel/actions/{action}", s.panel)
	mux.HandleFunc("POST /api/logout", s.api)
	for _, path := range []string{"GET /api/{op}/queue", "GET /api/{op}/round/{id}", "GET /api/{op}/replay/{id}", "GET /api/{op}/export", "POST /api/{op}/compare", "POST /api/{op}/round/{id}/{decision}"} {
		mux.HandleFunc(path, s.api)
	}
	connect := "'self'"
	if !s.HostedOwner {
		connect += " http://127.0.0.1:18089"
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src "+connect+"; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if r.Host != host || r.Method == "POST" && r.Header.Get("Origin") != origin {
			w.WriteHeader(403)
			return
		}
		limit := int64(4096)
		if r.URL.Path == "/api/panel/actions/upload" {
			limit = platform.MaxBody
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data;") {
				limit = platform.MaxArchive + (2 << 20)
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
		mux.ServeHTTP(w, r)
	}), stop
}
func (s *Server) api(w http.ResponseWriter, r *http.Request) {
	session, ok := s.sessions.get(key(r, "console"), r.URL.Path == "/api/logout")
	if !ok {
		w.WriteHeader(401)
		return
	}
	u := session.user
	if r.URL.Path == "/api/me" {
		write(w, u)
		return
	}
	if r.URL.Path == "/api/logout" {
		cookie(w, "console", "", -1)
		s.audit(r, u, "logout", "", "signed out")
		w.WriteHeader(204)
		return
	}
	op, id := r.PathValue("op"), r.PathValue("id")
	ctx := r.Context()
	action := strings.Split(r.Pattern, "/")[3]
	if r.Method == "POST" && action == "round" {
		action = "decision"
	}
	mutating := r.Method == "POST" || action == "export"
	if len(id) > 256 {
		w.WriteHeader(400)
		return
	}
	owner := u.Role == "owner"
	if (!owner && ((u.Role != "support" && u.Role != "finance") || op != u.Operator)) ||
		mutating && ((!owner && u.Role != "finance") || s.Compare.Operator != op) {
		s.audit(r, u, action, id, "access denied")
		w.WriteHeader(403)
		return
	}
	if !s.audit(r, u, action, id, "requested") {
		w.WriteHeader(503)
		return
	}
	db := s.Engine.DB
	number, _ := strconv.ParseInt(id, 10, 64)
	var out any
	var err error
	switch action {
	case "queue", "round":
		var raw json.RawMessage
		if action == "queue" {
			err = db.QueryRow(ctx, queue, op, owner).Scan(&raw)
		} else {
			err = db.QueryRow(ctx, card, op, id, number).Scan(&raw)
		}
		out = raw
	case "replay":
		out, err = s.Engine.SupportReplay(ctx, op, number)
	case "export":
		out, err = journal.Export(ctx, db, op, r.URL.Query())
	case "compare":
		a, e1 := time.Parse(time.RFC3339, r.URL.Query().Get("from"))
		b, e2 := time.Parse(time.RFC3339, r.URL.Query().Get("to"))
		if e1 != nil || e2 != nil {
			w.WriteHeader(400)
			return
		}
		err = s.Compare.Compare(ctx, u.Actor, a, b)
	case "decision":
		var in struct{ Reason string }
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			w.WriteHeader(400)
			return
		}
		engine := s.Engine
		if r.PathValue("decision") == "restore" {
			var content []byte
			var digest string
			lookup := db.QueryRow(ctx, `SELECT p.digest,p.content FROM rounds r JOIN game_sessions g ON r.session_ref=g.ref
 JOIN packages p ON p.digest=g.digest AND p.game=g.game WHERE r.operator=$1 AND r.id=$2 AND r.status='HELD' AND p.status='approved'`, op, number).Scan(&digest, &content)
			if lookup == nil {
				var pkg platform.Package
				if platform.Digest(content) != digest || json.Unmarshal(content, &pkg) != nil {
					w.WriteHeader(409)
					return
				}
				engine.Release, err = pkg.Load(content)
				if err != nil {
					w.WriteHeader(409)
					return
				}
			} else if !errors.Is(lookup, pgx.ErrNoRows) {
				w.WriteHeader(503)
				return
			}
		}
		err = engine.Decide(ctx, op, u.Actor, r.PathValue("decision"), in.Reason, number)
	default:
		w.WriteHeader(404)
		return
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		w.WriteHeader(404)
	case errors.Is(err, rounds.ErrDecision):
		w.WriteHeader(409)
	case errors.Is(err, journal.Invalid):
		w.WriteHeader(400)
	case err != nil:
		w.WriteHeader(503)
	case out == nil:
		w.WriteHeader(204)
	default:
		write(w, out)
	}
}

const queue = `SELECT jsonb_build_object(
 'rounds',coalesce((SELECT jsonb_agg(x) FROM (SELECT id,status,mode,created_at,demo FROM rounds WHERE operator=$1 ORDER BY (status='HELD') DESC,id DESC LIMIT 50)x),'[]'),
 'operations',coalesce((SELECT jsonb_agg(x) FROM (SELECT o.id,o.round_id,o.action,o.units,o.status,o.receipt->>'operator_transaction_id' AS reference,s.currency,o.created_at
 FROM wallet_operations o JOIN rounds r ON o.round_id=r.id JOIN game_sessions s ON s.ref=r.session_ref WHERE r.operator=$1 ORDER BY o.created_at DESC LIMIT 100)x),'[]'),
 'refunds',coalesce((SELECT jsonb_agg(x) FROM (SELECT id,status,mode,created_at,demo,refund_by FROM rounds WHERE operator=$1 AND status IN ('HELD','REFUND_PENDING','REFUNDED') ORDER BY (status='HELD') DESC,id DESC LIMIT 100)x),'[]'),
 'cases',coalesce((SELECT jsonb_agg(x) FROM (SELECT operation,reason,checked_at FROM cases WHERE operator=$1 AND NOT resolved ORDER BY checked_at DESC LIMIT 100)x),'[]'),
 'audit',coalesce((SELECT jsonb_agg(x) FROM (SELECT actor,operator,action,target,reason,at FROM audit WHERE ($2::boolean OR operator=$1) AND action!='queue' ORDER BY id DESC LIMIT 30)x),'[]'))`

const card = `SELECT jsonb_build_object('id',r.id,'status',r.status,'version',s.digest,'mode',r.mode,'currency',s.currency,
 'game',s.game,'demo',r.demo,'created_at',r.created_at,'refund_by',r.refund_by,'deadline',r.deadline,
 'attempts',coalesce((SELECT jsonb_agg(jsonb_build_object('id',o.id,'reference',o.receipt->>'operator_transaction_id',
 'action',o.action,'units',o.units,'status',o.status,'attempt',a.attempt,'at',a.started_at,'result',a.result,'escalated',o.escalated)
 ORDER BY a.started_at) FROM wallet_operations o JOIN attempt_history a ON a.operation=o.id WHERE o.round_id=r.id),'[]'))
 FROM rounds r JOIN game_sessions s ON r.session_ref=s.ref WHERE r.operator=$1 AND (r.id=$3 OR EXISTS (
 SELECT FROM wallet_operations o WHERE o.round_id=r.id AND (o.id=$2 OR o.receipt->>'operator_transaction_id'=$2)))
 ORDER BY (r.id=$3) DESC LIMIT 1`
