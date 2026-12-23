package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/TsadaLabs/rgs/examples/operator"
	"github.com/TsadaLabs/rgs/internal/delivery"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/server"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const consoleOrigin = "http://127.0.0.1:18091"

type tenant struct {
	name       string
	generation int
	op         server.Operator
	ledger     *pgxpool.Pool
	endpoint   *httptest.Server
	cancel     context.CancelFunc
	done       chan struct{}
}

func (t *tenant) stop() {
	t.cancel()
	<-t.done
	t.endpoint.Close()
	t.ledger.Close()
}

type registry struct {
	db, sim *pgxpool.Pool
	active  sync.Map
}

func (d *registry) lookup(name string) (server.Operator, bool) {
	v, ok := d.active.Load(name)
	if !ok {
		return server.Operator{}, false
	}
	return v.(*tenant).op, true
}
func (d *registry) start(ctx context.Context, name string, generation int) (*tenant, error) {
	if !platform.ID.MatchString(name) {
		return nil, errors.New("invalid sandbox")
	}
	cfg := d.sim.Config()
	if name != "local" {
		schema := pgx.Identifier{"sandbox_" + name}.Sanitize()
		if _, err := d.sim.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+schema); err != nil {
			return nil, err
		}
		cfg.ConnConfig.RuntimeParams["search_path"] = schema
	}
	ledger, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	cfgKey := func(direction string) signing.Profile { return sandboxProfile(name + "." + direction) }
	inbound, outbound := cfgKey("launch"), cfgKey("wallet")
	simulator, err := operator.New(ctx, ledger, outbound)
	if err != nil {
		ledger.Close()
		return nil, err
	}
	tls := httptest.NewTLSServer(simulator)
	ready := false
	defer func() {
		if !ready {
			tls.Close()
			ledger.Close()
		}
	}()
	endpoint := tls.URL + "/v1/wallet"
	client, err := wallet.New(endpoint, tls.Client().Transport, "local", outbound)
	if err != nil {
		return nil, err
	}
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	bootstrap, err := json.Marshal(delivery.Bootstrap{Operator: name, URL: endpoint, Key: "local", Profile: outbound, Certificate: tls.Certificate().Raw})
	if err != nil {
		return nil, err
	}
	life, cancel := context.WithCancel(ctx)
	child := exec.CommandContext(life, path, "worker")
	child.Stdin = bytes.NewReader(bootstrap)
	child.Stderr = os.Stderr
	if err = child.Start(); err != nil {
		cancel()
		return nil, err
	}
	t := &tenant{name, generation, server.Operator{Signing: inbound, Wallet: client, Sandbox: true}, ledger, tls, cancel, make(chan struct{})}
	go func() { child.Wait(); close(t.done) }()
	ready = true
	return t, nil
}

func (d *registry) sync(ctx context.Context) error {
	rows, err := d.db.Query(ctx, "SELECT operator,generation,ready FROM sandbox_wallets WHERE environment='sandbox' AND endpoint='https://simulator.invalid/v1/wallet'")
	if err != nil {
		return err
	}
	type binding struct {
		Name              string
		Generation, Ready int
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[binding])
	if err != nil {
		return err
	}
	for _, b := range list {
		old, ok := d.active.Load(b.Name)
		if ok && old.(*tenant).generation == b.Generation && b.Ready == b.Generation {
			select {
			case <-old.(*tenant).done:
			default:
				continue
			}
		}
		t, err := d.start(ctx, b.Name, b.Generation)
		if err != nil {
			return err
		}
		d.active.Store(b.Name, t)
		if ok {
			go old.(*tenant).stop()
		}
		if _, err = d.db.Exec(ctx, "UPDATE sandbox_wallets SET ready=$2 WHERE operator=$1 AND generation=$2", b.Name, b.Generation); err != nil {
			return err
		}
	}
	return nil
}
func (d *registry) run(ctx context.Context) {
	defer d.active.Range(func(_, v any) bool { v.(*tenant).stop(); return true })
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
			d.sync(ctx)
		}
	}
}

func (t *tenant) post(ctx context.Context, api *httptest.Server, path string, in map[string]string, out any) error {
	data, _ := json.Marshal(in)
	req, err := http.NewRequestWithContext(ctx, "POST", api.URL+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Operator-ID", t.name)
	req.Header.Set("Idempotency-Key", rand.Text())
	if err = t.op.Signing.Sign(req, "local"); err != nil {
		return err
	}
	res, err := api.Client().Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return errors.New("operator request rejected")
	}
	return json.NewDecoder(res.Body).Decode(out)
}

// The console grants a single launch. Only the private server signs operator requests.
func (d *registry) launch(api *httptest.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != strings.TrimPrefix(strings.TrimPrefix(apiOrigin, "http://"), "https://") {
			w.WriteHeader(403)
			return
		}
		ctx := r.Context()
		name, game, player, kind := "local", "demo-orchard", rand.Text(), r.PathValue("kind")
		managed := kind == "ticket"
		if managed {
			if r.Header.Get("Origin") != consoleOrigin {
				w.WriteHeader(403)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", consoleOrigin)
			r.Body = http.MaxBytesReader(w, r.Body, 1024)
			hash := sha256.Sum256([]byte(r.PostFormValue("ticket")))
			if d.db.QueryRow(ctx, `DELETE FROM invitations WHERE hash=$1 AND expires>now() RETURNING operator,game,player,kind`, hash[:]).Scan(&name, &game, &player, &kind) != nil {
				w.WriteHeader(403)
				return
			}
		} else if r.Header.Get("Origin") != apiOrigin || kind != "wallet" && kind != "demo" {
			w.WriteHeader(403)
			return
		}
		if !managed {
			r.Body = http.MaxBytesReader(w, r.Body, 1024)
			if selected := r.PostFormValue("game"); selected != "" {
				if !platform.ID.MatchString(selected) {
					w.WriteHeader(400)
					return
				}
				game = selected
			}
		}
		if managed && kind == "demo" && strings.HasPrefix(name, "@preview:") {
			digest := strings.TrimPrefix(name, "@preview:")
			_, code, err := (sessions.Store{DB: d.db}).Init(ctx, name, digest, rand.Text(), true, sessions.Launch{Game: game, Currency: "USD", Device: "desktop", Language: "en"})
			if err != nil {
				w.WriteHeader(409)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"url": apiOrigin + "/launch/" + code})
			return
		}
		v, ok := d.active.Load(name)
		if !ok {
			w.WriteHeader(503)
			return
		}
		t := v.(*tenant)
		var currency, country string
		if d.db.QueryRow(ctx, `SELECT currency,countries[1] FROM assignments WHERE operator=$1 AND game=$2 AND enabled`, name, game).Scan(&currency, &country) != nil {
			w.WriteHeader(403)
			return
		}
		in := map[string]string{"currency": currency, "game_id": game, "device": "desktop", "language": "en"}
		path := "/v1/games/init"
		if kind == "demo" {
			path += "-demo"
		} else {
			if kind == "validate" {
				player = "check-" + rand.Text()
			} else if managed {
				player = "test-" + currency + "-" + player
			}
			id := rand.Text()
			_, err := t.ledger.Exec(ctx, `WITH account AS (INSERT INTO accounts VALUES($1,$4,100000000) ON CONFLICT(player_id) DO NOTHING)
 INSERT INTO sessions VALUES($2,$1,$3,true)`, player, id, game, currency)
			if err != nil {
				w.WriteHeader(503)
				return
			}
			in["player_id"], in["session_id"], in["country"] = player, id, country
		}
		var reply struct {
			URL string
			Ref string `json:"session_ref"`
		}
		if t.post(ctx, api, path, in, &reply) != nil || reply.URL == "" {
			w.WriteHeader(502)
			return
		}
		if !managed {
			w.Header().Set("Location", reply.URL)
			w.WriteHeader(303)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if kind != "validate" {
			json.NewEncoder(w).Encode(map[string]string{"url": reply.URL})
			return
		}
		_, err := d.db.Exec(ctx, `WITH disabled AS (UPDATE game_sessions SET redeem_until=now() WHERE ref=$1 RETURNING ref)
 INSERT INTO validation_sessions(ref) SELECT ref FROM disabled`, reply.Ref)
		var report json.RawMessage
		if err != nil || t.post(ctx, api, "/v1/self-validate", map[string]string{"session_ref": reply.Ref}, &report) != nil {
			w.WriteHeader(502)
			return
		}
		w.Write(report)
	}
}
