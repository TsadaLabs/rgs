package main

import (
	"context"
	"crypto/rand"
	"errors"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/server"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/migrations"
)

const apiOrigin = "http://127.0.0.1:18089"
const gameOrigin = "http://127.0.0.1:18090"

func sandboxProfile(direction string) signing.Profile {
	k := make([]byte, 32)
	rand.Read(k)
	return signing.Profile{Tag: "sandbox.local." + direction, Keys: map[string][]byte{"local": k}}
}

// demo runs only in the isolated local Compose project. The signed server-to-
// server traffic stays on private TLS listeners inside the sandbox container.
func demo(ctx context.Context, pool *pgxpool.Pool) error {
	if err := migrations.Apply(ctx, pool); err != nil {
		return err
	}
	release, err := catalog.Load(orchard.Math(), []int64{1000000, 2000000, 5000000, 10000000})
	if err != nil {
		return err
	}
	store := sessions.Store{DB: pool}
	if err = store.Seed(ctx, "local", release.Digest); err != nil {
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
	core := server.Server{API: apiOrigin, Game: gameOrigin, Store: store, Release: release, Lookup: directory.lookup, Cache: cache}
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
	for _, asset := range []string{"style.css", "cherry.svg", "orchard.svg", "plum.svg"} {
		mux.Handle("GET /"+asset, http.FileServerFS(orchard.Web()))
	}
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, orchard.Web(), "lobby.html") })
	mux.HandleFunc("POST /sandbox/{kind}", directory.launch(private))

	game := http.FileServerFS(orchard.Web())
	static := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self' "+apiOrigin+"; worker-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != "127.0.0.1:18090" {
			cache.ServeHTTP(w, r)
			return
		}
		game.ServeHTTP(w, r)
	})
	services := []*http.Server{{Addr: ":8080", Handler: mux}, {Addr: ":8081", Handler: static}}
	done := make(chan error, len(services))
	for _, srv := range services {
		srv.ReadHeaderTimeout = 5 * time.Second
		srv.WriteTimeout = 10 * time.Second
		srv.IdleTimeout = 60 * time.Second
		go func() { done <- srv.ListenAndServe() }()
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
