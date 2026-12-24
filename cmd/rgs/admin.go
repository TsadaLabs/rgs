package main

import (
	"context"
	"errors"
	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/admin"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"os"
	"time"
)

func console(ctx context.Context, pool *pgxpool.Pool) error {
	release, err := catalog.Load(orchard.Math(), []int64{1000000, 2000000, 5000000, 10000000})
	if err != nil {
		return err
	}
	db, err := pgxpool.New(ctx, "postgres://simulator@wallet-db/sandbox?sslmode=disable")
	if err != nil {
		return err
	}
	defer db.Close()
	go platform.Validate(ctx, pool)
	go platform.Aggregate(ctx, pool)
	api := admin.Server{HostedOwner: os.Getenv("RGS_SANDBOX_OWNER") == "1", Engine: rounds.Engine{DB: pool, Release: release}, Compare: journal.Comparator{Operator: "local", DB: pool, Ledger: db}}
	handler, stop := api.Sandbox(http.FileServer(http.Dir("/admin")))
	defer stop()
	srv := http.Server{Addr: ":18091", Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 5 * time.Minute, WriteTimeout: 6 * time.Minute, IdleTimeout: 30 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case <-done:
		return errors.New("admin listener failed")
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(timeout)
	}
}
