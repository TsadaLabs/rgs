//go:build integration && linux

package load

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/examples/operator"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/delivery"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
	"github.com/TsadaLabs/rgs/migrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type player struct {
	token, origin, operator, digest string
	busy                            atomic.Bool
}
type rig struct {
	p                  profile
	db                 *pgxpool.Pool
	players            []player
	api                []*child
	worker             *child
	metrics            *meter
	mutations, dropped atomic.Int64
	lag                atomic.Bool
}
type releases map[string]*catalog.Release

func (rs releases) Find(d string) *catalog.Release { return rs[d] }
func (rs releases) Origin(origin string) bool {
	for d := range rs {
		if origin == "http://"+platform.Host(d) {
			return true
		}
	}
	return false
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func pool(t *testing.T, schema string, size int) *pgxpool.Pool {
	// Fixed internal hostname and database. No caller-provided connection strings.
	cfg, err := pgxpool.ParseConfig("postgres://simulator@db/rgs_test?sslmode=disable")
	check(t, err)
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	cfg.MaxConns = int32(size)
	db, err := pgxpool.NewWithConfig(t.Context(), cfg)
	check(t, err)
	t.Cleanup(db.Close)
	return db
}

func gameName(i int) string { return fmt.Sprintf("g%d", i) }
func gameDigest(game string, p profile) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s/%d/%d", game, p.Rows, p.LargeEvery))))
}
func table(t *testing.T, game string, p profile) *catalog.Release {
	m := &catalog.Mode{Definition: catalog.Definition{Name: "BASE", Cost: json.Number("1"), EndRound: "no_change"}}
	for i := range p.Rows {
		// 30% wins. Large outcomes are distributed across both wins and losses.
		var pay uint64
		if (i+i/100)%10 < 3 {
			pay = 300
		}
		if i < 2 {
			size := 4096
			if i == 0 || p.LargeEvery == 1 {
				size = 128 * 1024
			}
			raw := []byte(`[{"payload":"` + strings.Repeat("x", size-16) + `"}]`)
			check(t, m.Index.Add(1, pay, raw))
		} else {
			source := 1
			if i%p.LargeEvery == 0 {
				source = 0
			}
			check(t, m.Index.AddReference(1, pay, source))
		}
	}
	digest := gameDigest(game, p)
	return &catalog.Release{Digest: digest, Names: []string{"BASE"}, Modes: map[string]*catalog.Mode{"BASE": m}, Levels: []int64{1000000}}
}

// Attribute only the external HTTP interval, including the response body,
// to the request that initiated it. Concurrent requests do not share clocks.
type clockKey struct{}
type timedBody struct {
	io.ReadCloser
	finish func()
}

func (b timedBody) Close() error { err := b.ReadCloser.Close(); b.finish(); return err }

type timed struct {
	http.RoundTripper
	meter *meter
}

func (tr timed) RoundTrip(req *http.Request) (*http.Response, error) {
	d, _ := req.Context().Value(clockKey{}).(*time.Duration)
	if d == nil {
		return tr.RoundTripper.RoundTrip(req)
	}
	start := time.Now()
	finish := func() { *d += time.Since(start) }
	res, err := tr.RoundTripper.RoundTrip(req)
	if err != nil {
		if os.IsTimeout(err) {
			tr.meter.inc("walletTimeouts")
		}
		finish()
	} else {
		res.Body = timedBody{res.Body, finish}
	}
	return res, err
}

func (r *rig) simulator(t *testing.T, tenant string, i int) delivery.Bootstrap {
	ctx := t.Context()
	_, err := r.db.Exec(ctx, "CREATE SCHEMA "+tenant)
	check(t, err)
	db := pool(t, tenant, 4)
	key := make([]byte, 32)
	rand.Read(key)
	profile := signing.Profile{Tag: "load." + tenant + ".wallet", Keys: map[string][]byte{"test": key}}
	sim, err := operator.New(ctx, db, profile)
	check(t, err)
	_, err = db.Exec(ctx, `WITH a AS (INSERT INTO accounts SELECT 'p'||n,'USD',1000000000000 FROM generate_series($1::int,$2::int,$3::int) n RETURNING player_id)
 INSERT INTO sessions SELECT player_id,player_id,'g'||((substr(player_id,2)::int/$3)%$4::int),true FROM a`, i, r.p.Players-1, r.p.Tenants, r.p.Games)
	check(t, err)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		delay := r.p.DelayMS
		if i == 0 && r.lag.Load() {
			delay = r.p.SlowMS
		}
		if r.p.LossEvery > 0 {
			data, err := io.ReadAll(req.Body)
			if err != nil {
				panic(http.ErrAbortHandler)
			}
			req.Body = io.NopCloser(bytes.NewReader(data))
			var q wallet.Request
			if json.Unmarshal(data, &q) != nil {
				panic(http.ErrAbortHandler)
			}
			out := httptest.NewRecorder()
			sim.ServeHTTP(out, req)
			var reply wallet.Receipt
			if (q.Action == "bet" || q.Action == "win") && out.Code == 200 && json.Unmarshal(out.Body.Bytes(), &reply) == nil && reply.Status == "applied" && r.mutations.Add(1)%int64(r.p.LossEvery) == 0 {
				r.dropped.Add(1)
				panic(http.ErrAbortHandler)
			}
			time.Sleep(time.Duration(delay) * time.Millisecond)
			w.WriteHeader(out.Code)
			w.Write(out.Body.Bytes())
			return
		}
		time.Sleep(time.Duration(delay) * time.Millisecond)
		sim.ServeHTTP(w, req)
	}))
	t.Cleanup(srv.Close)
	return delivery.Bootstrap{Operator: tenant, URL: srv.URL + "/v1/wallet", Key: "test", Profile: profile, Certificate: srv.Certificate().Raw}
}
func newRig(t *testing.T, p profile) *rig {
	ctx := t.Context()
	r := &rig{p: p, metrics: newMeter(), db: pool(t, "public", 6), players: make([]player, p.Players)}
	check(t, migrations.Apply(ctx, r.db))
	b := bootstrap{Profile: p}
	var ledgers []string
	for i := range p.Tenants {
		name := fmt.Sprintf("tenant%d", i)
		_, err := r.db.Exec(ctx, "INSERT INTO operators(id) VALUES($1)", name)
		check(t, err)
		c := r.simulator(t, name, i)
		b.Wallets = append(b.Wallets, c)
		ledgers = append(ledgers, "SELECT '"+name+"' AS tenant,* FROM "+name+".entries")
	}
	_, err := r.db.Exec(ctx, "CREATE VIEW load_entries AS "+strings.Join(ledgers, " UNION ALL "))
	check(t, err)
	for i := range p.Games {
		name := gameName(i)
		digest := gameDigest(name, p)
		_, err = r.db.Exec(ctx, `WITH g AS (INSERT INTO games VALUES($1) RETURNING id),
 v AS (INSERT INTO releases(game,digest) SELECT id,$2 FROM g RETURNING game,digest)
 INSERT INTO assignments(operator,game,digest,currency,countries)
 SELECT id,game,digest,'USD',ARRAY['CA'] FROM operators CROSS JOIN v`, name, digest)
		check(t, err)
		for j := i * p.Tenants; j < len(r.players); j += p.Games * p.Tenants {
			for k := j; k < min(j+p.Tenants, len(r.players)); k++ {
				a := &r.players[k]
				a.token = rand.Text()
				a.digest = digest
				a.origin = "http://" + platform.Host(digest)
				a.operator = fmt.Sprintf("tenant%d", k%p.Tenants)
			}
		}
	}
	// Pre-authenticated synthetic players keep login traffic out of the sample.
	batch := make([][]any, 0, p.Players)
	for i := range r.players {
		a := &r.players[i]
		hash := sha256.Sum256([]byte(a.token))
		id := fmt.Sprintf("p%d", i)
		game := fmt.Sprintf("g%d", i/p.Tenants%p.Games)
		digest := a.digest
		batch = append(batch, []any{id, a.operator, id, hash[:], id, hash[:], true, id, id, game, digest, "USD", "CA", "desktop", "en", false, time.Now().Add(26 * time.Hour)})
	}
	seed(t, r.db, batch)
	for range p.Replicas {
		r.api = append(r.api, launch(t, b))
	}
	b.Worker = true
	r.worker = launch(t, b)
	return r
}
func seed(t *testing.T, db *pgxpool.Pool, rows [][]any) {
	_, err := db.CopyFrom(t.Context(), pgx.Identifier{"game_sessions"}, strings.Fields("ref operator launch_key fingerprint code token_hash authenticated player external_id game digest currency country device language demo expires"), pgx.CopyFromRows(rows))
	check(t, err)
}
