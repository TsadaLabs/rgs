//go:build integration

package operator

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/TsadaLabs/rgs/internal/signing"
)

const dsn = "postgres://simulator@db/wallet_test?sslmode=disable"

func profile(key []byte) signing.Profile {
	return signing.Profile{Tag: "sandbox.operator.wallet", Keys: map[string][]byte{"test": key}}
}

type endpoint struct {
	URL  string
	Cert []byte
}

// A separate process holds the HTTP server and DB pool. The parent can kill
// it after a lost response and reconnect to the same database with fresh state.
func TestReplica(t *testing.T) {
	if os.Getenv("RGS_TEST_REPLICA") != "yes" {
		t.Skip("child process only")
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(os.Stdin, key); err != nil {
		t.Fatal(err)
	}
	db, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	w, err := New(t.Context(), db, profile(key))
	if err != nil {
		t.Fatal(err)
	}
	switch os.Getenv("RGS_TEST_DROP") {
	case "before":
		w.beforeCommit = func() bool { return true }
	case "after":
		w.afterCommit = func() bool { return true }
	}
	srv := httptest.NewTLSServer(w)
	defer srv.Close()
	if err := json.NewEncoder(os.Stdout).Encode(endpoint{srv.URL, srv.Certificate().Raw}); err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, os.Stdin)
}

type client struct {
	http    *http.Client
	url     string
	profile signing.Profile
	stop    func()
}

func replica(t *testing.T, key []byte, fault string) *client {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestReplica$")
	cmd.Env = append(os.Environ(), "RGS_TEST_REPLICA=yes", "RGS_TEST_DROP="+fault)
	cmd.Stderr = os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop := sync.OnceFunc(func() { cmd.Process.Kill(); stdin.Close(); cmd.Wait() })
	t.Cleanup(stop)
	if _, err := stdin.Write(key); err != nil {
		t.Fatal(err)
	}
	var ep endpoint
	if err := json.NewDecoder(stdout).Decode(&ep); err != nil {
		t.Fatal("replica startup", err)
	}
	cert, err := x509.ParseCertificate(ep.Cert)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
	t.Cleanup(transport.CloseIdleConnections)
	return &client{&http.Client{Transport: transport, Timeout: 6 * time.Second}, ep.URL + "/v1/wallet", profile(key), stop}
}

func (c *client) request(q Request) (*http.Request, error) {
	b, err := json.Marshal(q)
	if err != nil {
		return nil, err
	}
	r, err := http.NewRequest("POST", c.url, bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	r.Header.Set("Content-Type", "application/json")
	return r, c.profile.Sign(r, "test")
}

func (c *client) call(q Request, want int) (Receipt, error) {
	var result Receipt
	r, err := c.request(q)
	if err != nil {
		return result, err
	}
	res, err := c.http.Do(r)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()
	if res.StatusCode != want {
		return result, fmt.Errorf("%s: got HTTP %d, want %d", q.Action, res.StatusCode, want)
	}
	if want == 200 {
		err = json.NewDecoder(res.Body).Decode(&result)
	}
	return result, err
}

func (c *client) must(t *testing.T, q Request, want int) Receipt {
	t.Helper()
	result, err := c.call(q, want)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestWalletRecovery(t *testing.T) {
	ctx := t.Context()
	key := make([]byte, 32)
	rand.Read(key)
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	before := replica(t, key, "before")
	_, err = db.Exec(ctx, `INSERT INTO accounts VALUES ('player-42','USD',100000000);
 INSERT INTO sessions VALUES ('operator-session-9','player-42','demo-orchard',true)`)
	if err != nil {
		t.Fatal(err)
	}
	balance := Request{Action: "balance", Player: "player-42", Session: "operator-session-9", Game: "demo-orchard", Currency: "USD"}
	bet := balance
	bet.Action = "bet"
	bet.Round = "round-27"
	bet.ID = "debit-81"
	bet.Amount = "5.00"
	status := balance
	status.Action = "status"
	status.ID = bet.ID
	lost := func(c *client) {
		t.Helper()
		r, err := c.request(bet)
		if err != nil {
			t.Fatal(err)
		}
		if res, err := c.http.Do(r); err == nil {
			res.Body.Close()
			t.Fatal("response not dropped", res.StatusCode)
		}
		c.stop()
	}
	if before.must(t, balance, 200).Balance != "100.00" {
		t.Fatal("initial balance")
	}
	lost(before)
	after := replica(t, key, "after")
	if after.must(t, status, 200).Status != "unknown" || after.must(t, balance, 200).Balance != "100.00" {
		t.Fatal("pre-commit change")
	}
	lost(after)
	a := replica(t, key, "")
	b := replica(t, key, "")
	expected := a.must(t, status, 200)
	if expected.Status != "applied" || expected.ID != bet.ID || expected.Reference == "" || expected.Balance != "95.00" {
		t.Fatal(expected)
	}
	start := make(chan struct{})
	var group sync.WaitGroup
	for i := range 10 {
		group.Go(func() {
			<-start
			result, err := []*client{a, b}[i%2].call(bet, 200)
			if err != nil || result != expected {
				t.Errorf("duplicate %d: %+v %v", i, result, err)
			}
		})
	}
	close(start)
	group.Wait()
	changed := bet
	changed.Amount = "6.00"
	a.must(t, changed, 409)
	var n int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM entries").Scan(&n); err != nil || n != 1 || b.must(t, balance, 200).Balance != "95.00" {
		t.Fatal(n, err)
	}
	t.Log("restart + ten retries across two replicas: one debit, USD 95.00")

	// Replay the exact signed message at the other replica. Both listeners
	// represent the same public authority behind a load balancer.
	r, err := a.request(balance)
	if err != nil {
		t.Fatal(err)
	}
	res, err := a.http.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal(res.StatusCode)
	}
	replay, err := b.request(balance)
	if err != nil {
		t.Fatal(err)
	}
	replay.Host = r.URL.Host
	replay.Header = r.Header.Clone()
	res, err = b.http.Do(replay)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 401 {
		t.Fatal("nonce replay", res.StatusCode)
	}

	rejected := bet
	rejected.ID = "too-much"
	rejected.Round = "over"
	rejected.Amount = "96.00"
	if a.must(t, rejected, 200).Reason != "INSUFFICIENT_FUNDS" {
		t.Fatal("overspend")
	}
	refund := bet
	refund.Action = "refund"
	refund.ID = "ref-1"
	refund.Bet = bet.ID
	wrong := refund
	wrong.Currency = "EUR"
	a.must(t, wrong, 409)
	wrong = refund
	wrong.Amount = "3.00"
	a.must(t, wrong, 409)
	if a.must(t, refund, 200).Balance != "100.00" || b.must(t, refund, 200).Balance != "100.00" {
		t.Fatal("refund")
	}
	refund.ID = "ref-2"
	a.must(t, refund, 409)
	if b.must(t, rejected, 200).Status != "rejected" {
		t.Fatal("rejected debit must stay rejected")
	}
	win := refund
	win.Action = "win"
	win.ID = "win-1"
	win.Amount = "7.50"
	a.must(t, win, 409)

	bet.ID = "debit-82"
	bet.Round = "round-28"
	// Concurrent first submissions must also produce a single receipt.
	for range 10 {
		group.Go(func() {
			receipt, err := a.call(bet, 200)
			if err != nil || receipt.Balance != "95.00" {
				t.Errorf("first submissions: %+v %v", receipt, err)
			}
		})
	}
	group.Wait()
	win.Bet = bet.ID
	win.Round = bet.Round
	if _, err := db.Exec(ctx, "UPDATE sessions SET active=false"); err != nil {
		t.Fatal(err)
	}
	if a.must(t, win, 200).Balance != "102.50" || b.must(t, win, 200).Balance != "102.50" {
		t.Fatal("late win")
	}
	if err := db.QueryRow(ctx, "SELECT balance FROM accounts WHERE player_id='player-42'").Scan(&n); err != nil || n != 102500000 {
		t.Fatal(n, err)
	}
	t.Log("refund conflicts, rejection replay and late win verified, USD 102.50")
}
