package signing

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/yaronf/httpsign"
)

type memory map[string]bool

func (m memory) Claim(_ context.Context, tag, k, n string, _ time.Time) error {
	key := tag + "/" + k + "/" + n
	if m[key] {
		return ErrInvalid
	}
	m[key] = true
	return nil
}

func key() []byte { b := make([]byte, 32); rand.Read(b); return b }

func signed(t *testing.T, p Profile, id string) *http.Request {
	t.Helper()
	r, _ := http.NewRequest("POST", "https://wallet.example.invalid/v1/wallet?page=1", strings.NewReader(`{"action":"balance"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", "command-1")
	if err := p.Sign(r, id); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestProfile(t *testing.T) {
	p := Profile{"sandbox.operator.wallet", map[string][]byte{"old": key(), "new": key()}}
	nonces := memory{}
	r := signed(t, p, "old")
	if err := p.Verify(r, nonces); err != nil {
		t.Fatal(err)
	}
	if p.Verify(r, nonces) == nil {
		t.Fatal("nonce replay")
	}
	for _, change := range []func(*http.Request){
		func(r *http.Request) { r.Body = io.NopCloser(strings.NewReader("{}")) },
		func(r *http.Request) { r.URL.RawQuery = "page=2" },
		func(r *http.Request) { r.URL.Path = "/other" },
		func(r *http.Request) { r.Host = "another.example.invalid"; r.URL.Host = r.Host },
		func(r *http.Request) { r.Header.Set("Idempotency-Key", "command-2") },
		func(r *http.Request) { r.Header.Del("Content-Digest") },
	} {
		req := signed(t, p, "new")
		change(req)
		if p.Verify(req, nonces) == nil {
			t.Fatal("modified request accepted")
		}
	}
	old := signed(t, p, "old")
	delete(p.Keys, "old")
	if p.Verify(old, nonces) == nil {
		t.Fatal("retired key")
	}
	fresh := signed(t, p, "new")
	if (Profile{"other.operator.wallet", p.Keys}).Verify(fresh, nonces) == nil {
		t.Fatal("wrong environment")
	}
	if p.Verify(fresh, nonces) != nil {
		t.Fatal("new key rejected")
	}
}

func TestCatalogVector(t *testing.T) {
	p := Profile{"sandbox.operator.catalog", map[string][]byte{"a": key()}}
	r, _ := http.NewRequest("GET", "https://rgs.example.invalid/v1/games?cursor=abc", nil)
	if err := p.Sign(r, "a"); err != nil {
		t.Fatal(err)
	}
	// Independently reconstruct the RFC 9421 base, using fresh timestamps and nonce.
	params := strings.TrimPrefix(r.Header.Get("Signature-Input"), "rgs=")
	base := `"@method": GET
"@authority": rgs.example.invalid
"@path": /v1/games
"@query": ?cursor=abc
"@signature-params": ` + params
	mac := hmac.New(sha256.New, p.Keys["a"])
	mac.Write([]byte(base))
	if r.Header.Get("Signature") != "rgs=:"+base64.StdEncoding.EncodeToString(mac.Sum(nil))+":" {
		t.Fatal("signature base mismatch")
	}
	if err := p.Verify(r, memory{}); err != nil {
		t.Fatal(err)
	}
	config := httpsign.NewSignConfig().SetKeyID("a").SetTag(p.Tag).SignCreated(true).SignAlg(true).SetNonce(rand.Text()).SetExpires(time.Now().Unix() - 10)
	signer, err := httpsign.NewHMACSHA256Signer(p.Keys["a"], config, fields(r))
	if err != nil {
		t.Fatal(err)
	}
	input, sig, err := httpsign.SignRequest("rgs", *signer, r)
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Signature-Input", input)
	r.Header.Set("Signature", sig)
	if p.Verify(r, memory{}) == nil {
		t.Fatal("expired signature")
	}
}
