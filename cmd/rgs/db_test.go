//go:build integration

package main

import (
	"net/http/httptest"
	"testing"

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
