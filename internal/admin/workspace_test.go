package admin

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// These requests must be refused before touching a database. The sandbox
// identity picker is never a route to the protected hosted workspace.
func TestWorkspaceBoundaries(t *testing.T) {
	for _, hosted := range []bool{false, true} {
		s := Server{HostedOwner: hosted}
		handler, stop := s.Sandbox(http.NotFoundHandler())
		defer stop()
		request := func(method, path, requestOrigin, body, actor string, want int) {
			t.Helper()
			r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
			r.Header.Set("Origin", requestOrigin)
			if actor != "" {
				token := s.sessions.put(entry{user: users[actor]}, time.Minute)
				r.AddCookie(&http.Cookie{Name: "console", Value: token})
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != want {
				t.Errorf("hosted=%v %s %s as %s got %d, want %d", hosted, method, path, actor, w.Code, want)
			}
		}
		if hosted {
			request("GET", "/api/panel/prism.zip", origin, "", "owner", 404)
			request("POST", "/auth/login", origin, "user=owner", "", 404)
		} else {
			request("POST", "/api/session", origin, "", "", 401)
		}
		request("POST", "/api/session", "https://unrelated.invalid", "", "", 403)
		request("POST", "/api/preview", origin, `{"role":"owner"}`, "", 401)
		for _, actor := range []string{"support", "admin", "partner", "publisher", "finance", "maker"} {
			request("POST", "/api/preview", origin, `{"role":"owner"}`, actor, 403)
			request("GET", "/api/dashboard", origin, "", actor, 403)
		}
		request("POST", "/api/preview", origin, `{"role":"owner","actor":"support"}`, "owner", 400)
		request("POST", "/api/preview", origin, `{"role":"publisher","scope":"local"}`, "owner", 400)
		request("POST", "/api/preview", origin, `{"role":"reviewer"}`, "owner", 400)
		request("GET", "/api/dashboard?days=7&currency=USD&source=all", origin, "", "owner", 400)
	}
}
