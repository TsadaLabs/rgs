package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/internal/config"
	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/migrations"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "help" {
		fmt.Println("Usage: rgs serve | migrate | demo | worker | admin | archive YYYY-MM")
		return nil
	}
	if len(args) == 1 && args[0] == "inspect" {
		return platform.Inspect()
	}
	var month time.Time
	if len(args) == 2 && args[0] == "archive" {
		var err error
		month, err = time.Parse("2006-01", args[1])
		if err != nil {
			return errors.New("archive expects YYYY-MM")
		}
	} else if len(args) != 1 || args[0] != "serve" && args[0] != "migrate" && args[0] != "demo" && args[0] != "worker" && args[0] != "admin" {
		return errors.New("unknown command, try rgs --help")
	}
	url, err := config.DatabaseURL()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer pool.Close()
	switch args[0] {
	case "archive":
		n, err := journal.ArchiveMonth(ctx, pool, month, 1000)
		if err != nil {
			return errors.New("cannot archive attempts, check month and database")
		}
		fmt.Printf("Archived %d attempts.\n", n)
		return nil
	case "migrate":
		if migrations.Apply(ctx, pool) != nil {
			return errors.New("database migration failed")
		}
		return nil
	case "admin":
		return console(ctx, pool)
	case "worker":
		return worker(ctx, pool)
	case "demo":
		if demo(ctx, pool) != nil {
			return errors.New("sandbox failed to start")
		}
		return nil
	}
	server := &http.Server{Addr: ":8080", Handler: health(pool.Ping), ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(timeout)
	}
}

func health(ping func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintln(w, "live") })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if ping(ctx) != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ready")
	})
	return mux
}
