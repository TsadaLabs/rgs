package api_test

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/TsadaLabs/rgs/examples/orchard"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/igsp"
	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

func checkBody(t *testing.T, schema *openapi3.Schema, raw []byte, valid bool) {
	t.Helper()
	var data any
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if err := schema.VisitJSON(data); (err == nil) != valid {
		t.Fatalf("expected valid=%t for %s, error %v", valid, raw, err)
	}
}

func TestIGSPRoutes(t *testing.T) {
	doc := load(t, "igsp")
	want := map[string]string{
		"/igsp/v1/providers":         http.MethodGet,
		"/igsp/v1/games":             http.MethodGet,
		"/igsp/v1/sessions":          http.MethodPost,
		"/igsp/v1/rounds/{round_id}": http.MethodGet,
		"/igsp/v1/wallet":            http.MethodPost,
	}
	for path, item := range doc.Paths.Map() {
		ops := item.Operations()
		if len(ops) != 1 || ops[want[path]] == nil {
			t.Errorf("unexpected iGSP operation at %s", path)
		}
	}
}

func TestIGSPCommands(t *testing.T) {
	doc := load(t, "igsp")
	command := func(path string) *openapi3.Schema {
		return doc.Paths.Value(path).Post.RequestBody.Value.Content.Get("application/json").Schema.Value
	}
	session := command("/igsp/v1/sessions")
	demo := `{"is_demo":true,"game_id":"new-game","currency":"USD","language":"en","device":"desktop"}`
	checkBody(t, session, []byte(demo), true)
	checkBody(t, session, []byte(demo[:len(demo)-1]+`,"lobby_url":"https://casino.invalid/games"}`), true)
	checkBody(t, session, []byte(demo[:len(demo)-1]+`,"lobby_url":"http://casino.invalid/games"}`), false)
	for _, invalid := range []string{
		strings.Replace(demo, "true", "false", 1),
		strings.Replace(demo, `"is_demo":true,`, "", 1),
		demo[:len(demo)-1] + `,"balance":"100.00"}`,
		demo[:len(demo)-1] + `,"player_id":"p"}`,
		demo[:len(demo)-1] + `,"return_url":"https://other.invalid"}`,
	} {
		checkBody(t, session, []byte(invalid), false)
	}
	hook := command(wallet.IGSPHookPath)
	checkBody(t, hook, []byte(`{"action":"status","transaction_id":"b","player_id":"p","session_id":"s","game_id":"new-game","currency":"USD"}`), false)
	win := `{"action":"win","type":"win","game_id":"new-game","session_id":"s","player_id":"p","currency":"USD","amount":"1.25","transaction_id":"w","round_id":"1","bet_transaction_id":"b"}`
	checkBody(t, hook, []byte(win), true)
	for _, invalid := range []string{
		strings.Replace(win, `,"bet_transaction_id":"b"`, "", 1),
		strings.Replace(win, `"type":"win"`, `"type":"bet"`, 1),
		strings.Replace(win, `"1.25"`, "1.25", 1),
		strings.Replace(win, "1.25", "0.00", 1),
		strings.Replace(win, "1.25", "1.250", 1),
		win[:len(win)-1] + `,"finished":true}`,
	} {
		checkBody(t, hook, []byte(invalid), false)
	}
}

type hookTransport func(*http.Request) (*http.Response, error)

func (f hookTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type nonces map[string]bool

func (n nonces) Claim(_ context.Context, _, _, nonce string, _ time.Time) error {
	if n[nonce] {
		return signing.ErrInvalid
	}
	n[nonce] = true
	return nil
}

func TestIGSPWallet(t *testing.T) {
	doc := load(t, "igsp")
	op := doc.Paths.Value(wallet.IGSPHookPath).Post
	request := op.RequestBody.Value.Content.Get("application/json").Schema.Value
	response := op.Responses.Status(200).Value.Content.Get("application/json").Schema.Value
	key := make([]byte, 32)
	rand.Read(key)
	profile := signing.Profile{Tag: "test-operator-out", Keys: map[string][]byte{"k": key}}
	seen := nonces{}
	const host = "https://casino.example.invalid"
	var reply string
	var lost bool
	var first string
	calls := 0
	transport := hookTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != host+"/igsp/v1/wallet" || r.Header.Get("X-Operator-ID") != "operator" ||
			!strings.Contains(r.Header.Get("Signature-Input"), `"x-operator-id"`) || profile.Verify(r, seen) != nil {
			t.Fatal("wrong signed destination or signature")
		}
		raw, err := io.ReadAll(r.Body)
		r.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		checkBody(t, request, raw, true)
		if lost {
			first = string(raw)
			return nil, io.ErrUnexpectedEOF
		}
		if first != "" && strings.Contains(string(raw), `"action":"bet"`) {
			if first != string(raw) {
				t.Fatal("changed bet on retry")
			}
			first = ""
		}
		checkBody(t, response, []byte(reply), true)
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(reply))}, nil
	})
	for _, path := range []string{
		"/v1/wallet", "/igsp/v1/platforms/game-provider/hooks",
		"/igsp/v1/%77allet", wallet.IGSPHookPath + "?redirect=x",
	} {
		if _, err := wallet.NewIGSP(host+path, "operator", transport, "k", profile); err == nil {
			t.Fatal(path)
		}
	}
	c, err := wallet.NewIGSP(host+wallet.IGSPHookPath, "operator", transport, "k", profile)
	if err != nil {
		t.Fatal(err)
	}
	base := wallet.Request{Player: "p", Session: "s", Game: "new-game", Currency: "USD"}
	call := func(q wallet.Request, answer string, wantErr error, wantBalance int64) {
		t.Helper()
		reply = answer
		_, units, err := c.Call(t.Context(), q)
		if !errors.Is(err, wantErr) || units != wantBalance {
			t.Fatalf("%s: %v, %d", q.Action, err, units)
		}
	}
	bet := base
	bet.Action, bet.ID, bet.Round, bet.Amount = "bet", "b", "42", "1.25"
	for _, amount := range []string{"0.00", "1", "1.250", "9007199254.75", "-1.00"} {
		bad := bet
		bad.Amount = amount
		call(bad, "", wallet.ErrBlocked, 0)
	}
	unsupported := base
	unsupported.Action, unsupported.ID = "status", "b"
	call(unsupported, "", wallet.ErrBlocked, 0)
	if calls != 0 {
		t.Fatal("invalid command left the client")
	}
	balance := base
	balance.Action = "balance"
	call(balance, `{"balance":"100.00","currency":"USD"}`, nil, 100000000)
	lost = true
	call(bet, "", wallet.ErrUnknown, 0)
	lost = false
	for _, invalid := range []string{"unknown", "pending"} {
		checkBody(t, response, []byte(`{"status":"`+invalid+`","transaction_id":"b"}`), false)
	}
	const applied = `{"status":"applied","transaction_id":"b","operator_transaction_id":"debit","balance":"98.75","currency":"USD"}`
	call(bet, strings.Replace(applied, `"b"`, `"other"`, 1), wallet.ErrUnknown, 0)
	call(bet, strings.Replace(applied, "USD", "EUR", 1), wallet.ErrUnknown, 0)
	call(bet, applied, nil, 98750000)
	if first != "" {
		t.Fatal("expected a retry of the original bet")
	}
	call(bet, applied, nil, 98750000)
	win := bet
	win.Action, win.ID, win.Bet = "win", "w", "b"
	call(win, `{"status":"applied","transaction_id":"w","operator_transaction_id":"credit","balance":"100.00","currency":"USD"}`, nil, 100000000)
	refund := bet
	refund.Action, refund.ID, refund.Bet, refund.Round = "refund", "r", "other-bet", "43"
	call(refund, `{"status":"applied","transaction_id":"r","operator_transaction_id":"reversal","balance":"101.25","currency":"USD"}`, nil, 101250000)
	bet.ID, bet.Round, bet.Amount = "denied", "44", "250.00"
	call(bet, `{"status":"rejected","transaction_id":"denied","reason":"INSUFFICIENT_FUNDS"}`, nil, 0)
}

func TestIGSPCatalog(t *testing.T) {
	doc := load(t, "igsp")
	page := doc.Paths.Value("/igsp/v1/games").Get.Responses.Status(200).Value.Content.Get("application/json")
	total := 0
	check := func(id string, root fs.FS) {
		t.Helper()
		r, err := catalog.Load(root, []int64{1000000, 2000000, 5000000, 10000000})
		if err != nil {
			t.Fatal(id, err)
		}
		terms, err := igsp.Terms(r, 1, money.MaxUnits, "https://cdn.example.invalid/")
		if err != nil || terms == nil {
			t.Fatal(id, "missing game terms", err)
		}
		// Project the real release into a synthetic operator assignment.
		game := igsp.Game{
			GameTerms: *terms, ID: id, ProviderID: "studio-a", Name: id, Thumbnail: "https://cdn.example.invalid/cover.jpg",
			Categories: []string{"slots"}, Currencies: []string{"USD", "EUR"}, Devices: []string{"mobile"},
			RestrictedCountries: igsp.RestrictedCountries([]string{"CA"}), HasDemo: true, Status: "active", UpdatedAt: time.Now().UTC(),
		}
		page.Example.(map[string]any)["data"] = []igsp.Game{game}
		for _, m := range r.Modes {
			for _, level := range r.Levels {
				debit, _, err := money.Calculate(level, m.Cost.String(), m.Maximum, 2)
				if err != nil || debit <= 0 {
					t.Fatal(id, m.Name, debit, terms, err)
				}
			}
		}
		raw, err := json.Marshal(page.Example)
		if err != nil {
			t.Fatal(err)
		}
		checkBody(t, page.Schema.Value, raw, true)
		var projected struct{ Data []map[string]any }
		if err := json.Unmarshal(raw, &projected); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"modes", "min_bet", "max_bet", "min_debit", "max_debit", "version", "wallet", "demo", "countries"} {
			card := projected.Data[0]
			card[k] = "private"
			if doc.Components.Schemas["Game"].Value.VisitJSON(card) == nil {
				t.Fatal("unexpected catalog field", k)
			}
			delete(card, k)
		}
		total += len(r.Modes)
	}
	files := filepath.SplitList(os.Getenv("IGSP_PACKAGES"))
	if len(files) == 0 {
		check("new-game", orchard.Math())
		return
	}
	for _, path := range files {
		z, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		check(strings.TrimSuffix(filepath.Base(path), ".zip"), &z.Reader)
		z.Close()
	}
	t.Logf("%d packages, %d modes, %d stake calculations", len(files), total, total*4)
}
