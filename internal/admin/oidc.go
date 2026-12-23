package admin

import (
	"context"
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
)

const host = "127.0.0.1:18091"
const origin = "http://" + host

type identity struct {
	Actor    string `json:"actor"`
	Role     string `json:"role"`
	Operator string `json:"operator"`
}

var users = map[string]identity{
	"owner":     {"owner", "owner", ""},
	"admin":     {"admin", "admin", ""},
	"publisher": {"publisher", "publisher", ""},
	"artist":    {"artist", "studio", ""},
	"maker":     {"maker", "studio", ""},
	"partner":   {"partner", "operator", "partner"},
	"support":   {"support", "support", "local"},
	"finance":   {"finance", "finance", "local"},
	"reviewer":  {"reviewer", "finance", "local"},
	"outside":   {"outside", "support", "other"},
	"single":    {"single", "support", "local"},
}

type entry struct {
	studio                 string
	user                   identity
	nonce, state, verifier string
	until                  time.Time
}
type tickets struct {
	sync.Mutex
	data map[string]entry
}

func (t *tickets) put(v entry, ttl time.Duration) string {
	t.Lock()
	defer t.Unlock()
	for key, e := range t.data {
		if time.Now().After(e.until) {
			delete(t.data, key)
		}
	}
	key := rand.Text()
	v.until = time.Now().Add(ttl)
	t.data[key] = v
	return key
}
func (t *tickets) get(key string, consume bool) (entry, bool) {
	t.Lock()
	defer t.Unlock()
	v, ok := t.data[key]
	if consume || time.Now().After(v.until) {
		delete(t.data, key)
	}
	return v, ok && time.Now().Before(v.until)
}
func cookie(w http.ResponseWriter, name, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: seconds})
}
func key(r *http.Request, name string) string {
	c, err := r.Cookie(name)
	if err != nil {
		return ""
	}
	return c.Value
}

// Local identity fixture only. Browser selects a synthetic subject. The code
// exchange uses a private TLS endpoint and a fresh signing key per process.
func (s *Server) sandboxOIDC(mux *http.ServeMux) func() {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		panic(err)
	}
	codes := tickets{data: map[string]entry{}}
	flows := tickets{data: map[string]entry{}}
	const issuer = origin + "/mock"
	const callback = origin + "/auth/callback"
	token := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flow, ok := codes.get(r.PostFormValue("code"), true)
		if !ok || flow.verifier != r.PostFormValue("code_verifier") || r.PostFormValue("redirect_uri") != callback || r.PostFormValue("client_id") != "console" {
			w.WriteHeader(400)
			return
		}
		amr := []string{"pwd", "mfa"}
		if flow.user.Actor == "single" {
			amr = amr[:1]
		}
		now := time.Now()
		claims := jwt.MapClaims{"sub": flow.user.Actor, "iss": issuer, "aud": "console", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(), "nonce": flow.nonce, "amr": amr}
		signed, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims).SignedString(priv)
		if err != nil {
			w.WriteHeader(500)
			return
		}
		write(w, map[string]string{"id_token": signed, "access_token": rand.Text(), "token_type": "Bearer"})
	}))
	config := oauth2.Config{ClientID: "console", RedirectURL: callback, Scopes: []string{"openid"}, Endpoint: oauth2.Endpoint{AuthURL: issuer + "/authorize", TokenURL: token.URL, AuthStyle: oauth2.AuthStyleInParams}}
	verifier := oidc.NewVerifier(issuer, &oidc.StaticKeySet{PublicKeys: []crypto.PublicKey{pub}}, &oidc.Config{ClientID: "console", SupportedSigningAlgs: []string{"EdDSA"}})
	mux.HandleFunc("POST /auth/login", func(w http.ResponseWriter, r *http.Request) {
		u, ok := users[r.PostFormValue("user")]
		if !ok {
			w.WriteHeader(403)
			return
		}
		flow := entry{user: u, state: rand.Text(), nonce: rand.Text(), verifier: oauth2.GenerateVerifier()}
		cookie(w, "flow", flows.put(flow, time.Minute), 60)
		http.Redirect(w, r, config.AuthCodeURL(flow.state, oidc.Nonce(flow.nonce), oauth2.S256ChallengeOption(flow.verifier)), 303)
	})
	mux.HandleFunc("GET /mock/authorize", func(w http.ResponseWriter, r *http.Request) {
		f, ok := flows.get(key(r, "flow"), false)
		q := r.URL.Query()
		if !ok || q.Get("client_id") != "console" || q.Get("redirect_uri") != callback || q.Get("nonce") != f.nonce || q.Get("state") != f.state || q.Get("code_challenge") != oauth2.S256ChallengeFromVerifier(f.verifier) {
			w.WriteHeader(403)
			return
		}
		http.Redirect(w, r, callback+"?code="+codes.put(f, time.Minute)+"&state="+f.state, 303)
	})
	mux.HandleFunc("GET /auth/callback", func(w http.ResponseWriter, r *http.Request) {
		f, ok := flows.get(key(r, "flow"), true)
		cookie(w, "flow", "", -1)
		if !ok || f.state != r.URL.Query().Get("state") {
			w.WriteHeader(403)
			return
		}
		ctx := context.WithValue(r.Context(), oauth2.HTTPClient, token.Client())
		access, err := config.Exchange(ctx, r.URL.Query().Get("code"), oauth2.VerifierOption(f.verifier))
		if err != nil {
			w.WriteHeader(403)
			return
		}
		raw, _ := access.Extra("id_token").(string)
		id, err := verifier.Verify(ctx, raw)
		var c struct {
			AMR []string `json:"amr"`
		}
		if err != nil || id.Nonce != f.nonce || id.Subject != f.user.Actor || id.Claims(&c) != nil || !slices.Contains(c.AMR, "mfa") {
			s.audit(r, f.user, "login", "", "MFA denied")
			w.WriteHeader(403)
			return
		}
		if !s.audit(r, f.user, "login", "", "MFA verified") {
			w.WriteHeader(503)
			return
		}
		cookie(w, "console", s.sessions.put(entry{user: f.user}, 30*time.Minute), 1800)
		http.Redirect(w, r, "/", 303)
	})
	return token.Close
}
func write(w http.ResponseWriter, obj any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(obj)
}
