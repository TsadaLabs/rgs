package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	if run([]string{"--help"}) != nil || run([]string{"bad"}) == nil {
		t.Fatal("unexpected command result")
	}
	if run([]string{"archive", "2026-13"}) == nil || run([]string{"archive"}) == nil {
		t.Fatal("invalid archive command")
	}
	t.Setenv("RGS_DATABASE_URL", "postgres://%invalid")
	if err := run([]string{"serve"}); err == nil || strings.Contains(err.Error(), "%invalid") {
		t.Fatal("configuration error not sanitized")
	}
}

func TestHealth(t *testing.T) {
	var err error = errors.New("offline")
	handler := health(func(context.Context) error { return err })
	for _, want := range []int{503, 200} {
		for path, code := range map[string]int{"/livez": 200, "/readyz": want} {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if w.Code != code {
				t.Fatal(path, w.Code)
			}
		}
		err = nil
	}
}
