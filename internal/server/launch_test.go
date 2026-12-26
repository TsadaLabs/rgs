//go:build integration

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TsadaLabs/rgs/internal/sessions"
)

func TestSessionNavigation(t *testing.T) {
	h := setup(t, "", 0)
	store := sessions.Store{DB: h.db}
	h.app = httptest.NewTLSServer(Server{Store: store, Release: h.release, API: "https://api.example.invalid", Game: gameOrigin, Operators: h.operators, Framed: true}.Handler())
	defer h.app.Close()
	h.app.Client().CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx := t.Context()
	exec := func(sql string, args ...any) { t.Helper(); _, err := h.db.Exec(ctx, sql, args...); must(t, err) }
	exec("INSERT INTO games VALUES('zz-player')")
	exec("INSERT INTO releases(game,digest) VALUES('zz-player',$1)", h.release.Digest)
	exec("INSERT INTO assignments(operator,game,digest,currency,countries) VALUES('local','zz-player',$1,'USD',ARRAY['CA'])", h.release.Digest)
	defer exec("DELETE FROM assignments WHERE operator='local' AND game='zz-player'")
	const parent = "https://casino.example.invalid"
	const lobby = parent + "/games"
	exec("UPDATE operators SET lobby_urls=ARRAY[$1::text] WHERE id='local'", lobby)
	defer exec("UPDATE operators SET lobby_urls='{}',embed_origin='' WHERE id='local'")
	create := func(key, fields string, want int, presentation string) launch {
		t.Helper()
		req, err := http.NewRequest("POST", h.app.URL+"/igsp/v1/sessions", strings.NewReader(`{"game_id":"zz-player","currency":"USD","device":"mobile","language":"en",`+fields+`}`))
		must(t, err)
		req.Header.Set("X-Operator-ID", "local")
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		must(t, h.operators["local"].Signing.Sign(req, "key"))
		r := h.send(req)
		if r.code != want {
			t.Fatalf("launch %s status %d, want %d", key, r.code, want)
		}
		var out struct {
			launch
			Presentation string
		}
		if want == 201 {
			must(t, json.Unmarshal(r.body, &out))
			if out.Presentation != presentation || out.Ref == "" || out.URL == "" {
				t.Fatal("unexpected session response")
			}
		}
		return out.launch
	}
	const demo = `"is_demo":true`
	const withLobby = demo + `,"lobby_url":"` + lobby + `"`
	create("nav-invalid", demo+`,"lobby_url":"`+lobby+`?next=evil"`, 403, "")
	create("nav-null", demo+`,"lobby_url":null`, 400, "")
	create("nav-forged", demo+`,"embed_origin":"`+parent+`"`, 400, "")
	l := create("nav-top", withLobby, 201, "redirect")
	if l != create("nav-top", withLobby, 201, "redirect") {
		t.Fatal("launch replay changed")
	}
	create("nav-top", demo, 409, "")
	nav, err := store.PlayerNavigation(ctx, h.release.Digest, h.token(l), "")
	must(t, err)
	if nav.LobbyURL != lobby || nav.Parent != "" || nav.Ref != "" {
		t.Fatal("wrong lobby")
	}
	exec("UPDATE operators SET embed_origin=$1 WHERE id='local'", parent)
	l = create("nav-frame", `"is_demo":false,"player_id":"player","session_id":"session","country":"CA"`, 201, "iframe")
	token := h.token(l)
	nav, err = store.PlayerNavigation(ctx, h.release.Digest, token, "")
	must(t, err)
	if nav.Parent != parent || nav.Ref != l.Ref || nav.LobbyURL != "" {
		t.Fatal("wrong embed policy")
	}
	child, err := store.PlayerNavigation(ctx, h.release.Digest, "", l.Ref)
	must(t, err)
	if child != (sessions.Navigation{Parent: parent}) {
		t.Fatal("child got extra data")
	}
	nav, err = store.PlayerNavigation(ctx, "other", token, "")
	must(t, err)
	if nav != (sessions.Navigation{}) {
		t.Fatal("wrong release allowed")
	}
	exec("UPDATE operators SET embed_origin='' WHERE id='local'")
	nav, err = store.PlayerNavigation(ctx, h.release.Digest, token, "")
	must(t, err)
	if nav != (sessions.Navigation{}) {
		t.Fatal("revoked embed allowed")
	}
}
