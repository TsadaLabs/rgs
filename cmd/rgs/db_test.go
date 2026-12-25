//go:build integration

package main

import (
	"net/http/httptest"
	"testing"

	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/migrations"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDatabase(t *testing.T) {
	db, err := pgxpool.New(t.Context(), "postgres://simulator@db/wallet_test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	w := httptest.NewRecorder()
	health(db.Ping).ServeHTTP(w, httptest.NewRequest("GET", "/readyz", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	// A second test run must start with an empty database.
	if _, err := db.Exec(t.Context(), "CREATE TABLE isolation_marker(id int)"); err != nil {
		t.Fatal(err)
	}
}

func TestHostedCatalogStartup(t *testing.T) {
	ctx := t.Context()
	db, err := pgxpool.New(ctx, "postgres://simulator@db/wallet_test?sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := seedDemo(ctx, sessions.Store{DB: db}, true, "example"); err != nil {
			t.Fatal(err)
		}
	}
	var ready bool
	if err := db.QueryRow(ctx, "SELECT EXISTS (SELECT FROM operators WHERE id='local') AND NOT EXISTS (SELECT FROM games)").Scan(&ready); err != nil || !ready {
		t.Fatalf("expected operator without seeded games, got %v, err %v", ready, err)
	}
}
