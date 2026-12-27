package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrivateOperatorRoutes(t *testing.T) {
	if srv, err := privateIGSP(t.Context(), "", nil); err != nil || srv != nil {
		t.Fatal("iGSP must be opt-in")
	}
	h := igspOnly("test-casino", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, tc := range []struct {
		path, op string
		status   int
	}{
		{"/igsp/v1/games", "test-casino", 204},
		{"/igsp/v1/games", "local", 404},
		{"/igsp/v1/games", "", 404},
		{"/igsp/v1/%67ames", "test-casino", 404},
		{"/wallet/play", "test-casino", 404},
		{"/v1/transactions", "test-casino", 404},
		{"/sandbox/ticket", "test-casino", 404},
	} {
		req := httptest.NewRequest("GET", tc.path, nil)
		req.Header.Set("X-Operator-ID", tc.op)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("%s %s: %d", tc.path, tc.op, w.Code)
		}
	}
}
