package main

import (
	"bytes"
	"html/template"
	"net/http"
	"os"
	"regexp"

	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The hosted build serves a matching public source archive.
func sourceLink() string {
	version := os.Getenv("RGS_SOURCE_VERSION")
	if regexp.MustCompile("^[0-9a-f]{12}$").MatchString(version) {
		return `<a href="/source/tsada-rgs-` + version + `.tar.gz" download>Source code · ` + version + `</a>`
	}
	return `<a href="https://github.com/TsadaLabs/rgs">Source code</a>`
}

const publicGames = ` FROM assignments a JOIN operators o ON o.id=a.operator
 JOIN sandbox_wallets w ON w.operator=o.id
 LEFT JOIN packages p ON p.digest=a.digest AND p.game=a.game
 WHERE a.operator='local' AND a.enabled AND o.enabled AND w.ready=w.generation
 AND (a.game='demo-orchard' OR (p.status='approved' AND p.warm))`

func registerLobby(mux *http.ServeMux, db *pgxpool.Pool, cache *platform.Cache) {
	page := template.Must(template.ParseFS(orchard.Web(), "lobby.html"))
	type card struct {
		Game, Title, Category, Currency, Digest, RTP string
		Multiple                                     bool
		Covered                                      bool
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		rows, err := db.Query(r.Context(), `SELECT a.game,coalesce(nullif(p.title,''),a.game),coalesce(p.category,'Slots'),a.currency,a.digest,
    coalesce((round((p.report->'modes'->0->>'rtp')::numeric*100,2))::text,''),coalesce(jsonb_array_length(p.report->'modes')>1,false),coalesce(octet_length(p.cover)>0,false)`+publicGames+` ORDER BY a.game='demo-orchard' DESC,2,a.game`)
		if err != nil {
			w.WriteHeader(503)
			return
		}
		defer rows.Close()
		var games []card
		for rows.Next() {
			var g card
			if rows.Scan(&g.Game, &g.Title, &g.Category, &g.Currency, &g.Digest, &g.RTP, &g.Multiple, &g.Covered) != nil {
				w.WriteHeader(503)
				return
			}
			if g.Game == sessions.Game {
				g.Title = "Orchard"
				g.RTP = "95"
			} else if cache.Find(g.Digest) == nil {
				continue
			}
			games = append(games, g)
		}
		var body bytes.Buffer
		if rows.Err() != nil || page.Execute(&body, struct {
			Games  []card
			Source template.HTML
		}{games, template.HTML(sourceLink())}) != nil {
			w.WriteHeader(503)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(body.Bytes())
	})
	mux.HandleFunc("GET /covers/{digest}", func(w http.ResponseWriter, r *http.Request) {
		var cover []byte
		if db.QueryRow(r.Context(), "SELECT p.cover"+publicGames+" AND a.digest=$1", r.PathValue("digest")).Scan(&cover) != nil || len(cover) == 0 {
			w.WriteHeader(404)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", http.DetectContentType(cover))
		w.Write(cover)
	})
}
