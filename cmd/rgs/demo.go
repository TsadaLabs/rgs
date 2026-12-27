package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/server"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/migrations"
)

var apiOrigin = "http://127.0.0.1:18089"
var gameOrigin = "http://127.0.0.1:18090"

func sandboxProfile(direction string) signing.Profile {
	k := make([]byte, 32)
	rand.Read(k)
	return signing.Profile{Tag: "sandbox.local." + direction, Keys: map[string][]byte{"local": k}}
}

// Hosted catalogs are managed in the console. Only local demos seed an example game.
func seedDemo(ctx context.Context, store sessions.Store, hosted bool, digest string) error {
	if !hosted {
		return store.Seed(ctx, "local", digest)
	}
	_, err := store.DB.Exec(ctx, "INSERT INTO operators(id) VALUES ('local') ON CONFLICT DO NOTHING")
	return err
}

// demo runs in an isolated synthetic Compose project. The signed server-to-
// server traffic stays on private TLS listeners inside the sandbox container.
func demo(ctx context.Context, pool *pgxpool.Pool) error {
	hosted := os.Getenv("RGS_HOSTED_DEMO") == "1"
	if hosted {
		apiOrigin, gameOrigin = "https://tsadargs.com", "https://play.tsadargs.com"
	}
	framed := hosted || os.Getenv("RGS_FRAMED_DEMO") != "0"
	if err := migrations.Apply(ctx, pool); err != nil {
		return err
	}
	release, err := catalog.Load(orchard.Math(), []int64{1000000, 2000000, 5000000, 10000000})
	if err != nil {
		return err
	}
	store := sessions.Store{DB: pool}
	if err = seedDemo(ctx, store, hosted, release.Digest); err != nil {
		return err
	}
	db, err := pgxpool.New(ctx, "postgres://simulator@wallet-db/sandbox?sslmode=disable")
	if err != nil {
		return err
	}
	defer db.Close()
	engine := rounds.Engine{DB: pool, Release: release}
	if err = engine.Backfill(ctx); err != nil {
		return err
	}
	if _, err = pool.Exec(ctx, `INSERT INTO sandbox_wallets(operator,endpoint) VALUES('local','https://simulator.invalid/v1/wallet') ON CONFLICT DO NOTHING;
 UPDATE sandbox_wallets SET ready=0;UPDATE packages SET warm=false WHERE warm`); err != nil {
		return err
	}
	cache := new(platform.Cache)
	life, cancelRegistry := context.WithCancel(ctx)
	defer cancelRegistry()
	directory := registry{db: pool, sim: db}
	if err = directory.sync(life); err != nil {
		return err
	}
	stopped := make(chan struct{})
	go func() { directory.run(life); close(stopped) }()
	defer func() { cancelRegistry(); <-stopped }()
	go cache.Warm(life, pool)
	core := server.Server{API: apiOrigin, Game: gameOrigin, Store: store, Release: release, Lookup: directory.lookup, Cache: cache, Framed: framed}
	peer, err := privateIGSP(life, os.Getenv("RGS_IGSP_FILE"), &core)
	if err != nil {
		return err
	}
	routes := core.Handler()
	private := httptest.NewTLSServer(routes)
	defer private.Close()
	private.Client().Timeout = 4 * time.Second
	private.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	mux := http.NewServeMux()
	mux.Handle("/livez", health(pool.Ping))
	mux.Handle("/readyz", health(pool.Ping))
	for _, prefix := range []string{"/launch/", "/wallet/", "/bet/"} {
		mux.Handle(prefix, routes)
	}
	assets := []string{"lobby.css"}
	if !hosted {
		assets = append(assets, "style.css", "cherry.svg", "orchard.svg", "plum.svg")
	}
	for _, asset := range assets {
		mux.Handle("GET /"+asset, http.FileServerFS(orchard.Web()))
	}
	registerLobby(mux, pool, cache)
	mux.HandleFunc("POST /sandbox/{kind}", directory.launch(private))

	game := http.FileServerFS(orchard.Web())
	static := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' "+apiOrigin+"; worker-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != strings.TrimPrefix(strings.TrimPrefix(gameOrigin, "http://"), "https://") {
			if framed {
				w.WriteHeader(404)
				return
			}
			cache.ServeHTTP(w, r)
			return
		}
		if framed && strings.HasPrefix(r.URL.Path, "/r/") {
			if platform.FrameScript(w, r.URL.Path) {
				return
			}
			digest, name, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/r/"), "/")
			var nav sessions.Navigation
			if ok && cache.Find(digest) != nil && (name == "" || name == "index.html") {
				var token, ref string
				if name == "" {
					token = r.URL.Query().Get("sessionID")
				} else {
					ref = r.URL.Query().Get("embed")
				}
				n, err := store.PlayerNavigation(r.Context(), digest, token, ref)
				if err != nil {
					w.WriteHeader(http.StatusServiceUnavailable)
					return
				}
				nav = n
			}
			cache.Frame(w, r, apiOrigin, gameOrigin, nav)
			return
		}
		if hosted {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			page, _ := fs.ReadFile(orchard.Web(), "index.html")
			page = bytes.ReplaceAll(page, []byte("http://127.0.0.1:18089"), []byte(apiOrigin))
			page = bytes.ReplaceAll(page, []byte("<!--source-->"), []byte(" · "+strings.Replace(sourceLink(), `href="/source/`, `href="`+apiOrigin+`/source/`, 1)))
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		game.ServeHTTP(w, r)
	})
	services := []*http.Server{{Addr: ":8080", Handler: mux}, {Addr: ":8081", Handler: static}}
	if peer != nil {
		services = append(services, peer)
	}
	done := make(chan error, len(services))
	for _, srv := range services {
		srv.ReadHeaderTimeout = 5 * time.Second
		srv.WriteTimeout = 10 * time.Second
		srv.IdleTimeout = 60 * time.Second
		go func() {
			if srv.TLSConfig != nil {
				done <- srv.ListenAndServeTLS("", "")
				return
			}
			done <- srv.ListenAndServe()
		}()
	}
	select {
	case <-ctx.Done():
	case <-done:
		err = errors.New("sandbox listener failed")
	}
	stop, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	for _, srv := range services {
		srv.Shutdown(stop)
	}
	return err
}
