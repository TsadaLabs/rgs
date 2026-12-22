//go:build integration && linux

package load

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/internal/delivery"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/TsadaLabs/rgs/internal/server"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

// Only the private stdin pipe carries the per-run simulator signing material.
type bootstrap struct {
	Profile profile
	Wallets []delivery.Bootstrap
	Worker  bool
}
type address struct {
	URL         string
	Certificate []byte
}
type processStats struct {
	Resources resources
	Times     map[string][64 * 40]int64
	Timeouts  int
}
type child struct {
	url  string
	http *http.Client
	in   *json.Encoder
	out  *json.Decoder
	cmd  *exec.Cmd
}

func trusted(t *testing.T, der []byte) *http.Transport {
	cert, err := x509.ParseCertificate(der)
	check(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	return &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}, MaxIdleConnsPerHost: 256}
}

func launch(t *testing.T, b bootstrap) *child {
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestLoadChild$")
	cmd.Env = append(os.Environ(), "RGS_LOAD_CHILD=1")
	input, err := cmd.StdinPipe()
	check(t, err)
	output, err := cmd.StdoutPipe()
	check(t, err)
	check(t, cmd.Start())
	t.Cleanup(func() {
		input.Close()
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	})
	c := &child{cmd: cmd, in: json.NewEncoder(input), out: json.NewDecoder(output)}
	check(t, c.in.Encode(b))
	var a address
	check(t, c.out.Decode(&a))
	if !b.Worker {
		c.url = a.URL
		c.http = &http.Client{Transport: trusted(t, a.Certificate), Timeout: 6 * time.Second}
		t.Cleanup(c.http.CloseIdleConnections)
	}
	return c
}

func (c *child) start(t *testing.T) {
	check(t, c.in.Encode("start"))
	var ready bool
	check(t, c.out.Decode(&ready))
	if !ready {
		t.Fatal("child did not start")
	}
}
func (c *child) stop(t *testing.T, m *meter) resources {
	check(t, c.in.Encode("stop"))
	var stats processStats
	check(t, c.out.Decode(&stats))
	check(t, c.cmd.Wait())
	m.mu.Lock()
	defer m.mu.Unlock()
	m.counts["walletTimeouts"] += stats.Timeouts
	for k, bins := range stats.Times {
		if m.times[k] == nil {
			m.times[k] = new(histogram)
		}
		for i, n := range bins {
			m.times[k].bins[i] += n
			m.times[k].n += n
		}
	}
	return stats.Resources
}

// API processes have independent GC, database pools, caches and limits. One
// recovery process serves all tenants and retains its own connection budget.
func TestLoadChild(t *testing.T) {
	if os.Getenv("RGS_LOAD_CHILD") != "1" {
		t.SkipNow()
	}
	in, out := json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)
	var b bootstrap
	check(t, in.Decode(&b))
	p := b.Profile
	ops := map[string]server.Operator{}
	m := newMeter()
	for _, w := range b.Wallets {
		c, err := wallet.New(w.URL, timed{trusted(t, w.Certificate), m}, w.Key, w.Profile)
		check(t, err)
		ops[w.Operator] = server.Operator{Wallet: c}
	}
	var addr address
	var stop func()
	if b.Worker {
		db := pool(t, "public", 6)
		ctx, cancel := context.WithCancel(t.Context())
		var group sync.WaitGroup
		for name, op := range ops {
			group.Go(func() { delivery.Run(ctx, name, rounds.Engine{DB: db, Wallet: op.Wallet}) })
		}
		stop = func() { cancel(); group.Wait() }
	} else {
		db := pool(t, "public", 40/p.Replicas)
		cache := releases{}
		core := server.Server{Store: sessions.Store{DB: db}, Cache: cache, Operators: ops}
		for i := range p.Games {
			rel := table(t, gameName(i), p)
			cache[rel.Digest] = rel
			if i == 0 {
				core.Release = rel
			}
		}
		if p.Name == "slow" {
			core.Limits = server.Limits{New: 64, PerOperator: 2, Settlement: 32, SettlementPerOperator: 4}
		}
		handler := core.Handler()
		app := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			var external time.Duration
			start := time.Now()
			handler.ServeHTTP(w, req.WithContext(context.WithValue(req.Context(), clockKey{}, &external)))
			m.record("internal"+req.URL.Path, time.Since(start)-external)
			if external > 0 {
				m.record("wallet"+req.URL.Path, external)
			}
		}))
		addr = address{app.URL, app.Certificate().Raw}
		stop = app.Close
	}
	check(t, out.Encode(addr))
	var command string
	check(t, in.Decode(&command))
	if command != "start" {
		t.Fatal("start message")
	}
	m.mu.Lock()
	m.times = map[string]*histogram{}
	m.counts = map[string]int{}
	m.mu.Unlock()
	before := usage(t)
	check(t, out.Encode(true))
	check(t, in.Decode(&command))
	if command != "stop" {
		t.Fatal("stop message")
	}
	stop()
	stats := processStats{Resources: delta(usage(t), before), Times: map[string][64 * 40]int64{}}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, h := range m.times {
		stats.Times[k] = h.bins
	}
	stats.Timeouts = m.counts["walletTimeouts"]
	check(t, out.Encode(stats))
}
