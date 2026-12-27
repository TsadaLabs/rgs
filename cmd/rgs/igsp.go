package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/TsadaLabs/rgs/internal/delivery"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/rounds"
	"github.com/TsadaLabs/rgs/internal/server"
	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

// One private test operator per sandbox. Its keys, callback and TLS identity
// come from the deployment. Never derive them from a launch or admin request.
type igspConnection struct {
	Operator   string `json:"operator"`
	KeyID      string `json:"key_id"`
	LaunchKey  []byte `json:"launch_key"`
	WalletKey  []byte `json:"wallet_key"`
	WalletURL  string `json:"wallet_url"`
	Cert       string `json:"certificate"`
	PrivateKey string `json:"private_key"`
}

func privateIGSP(ctx context.Context, file string, core *server.Server) (*http.Server, error) {
	if file == "" {
		return nil, nil
	}
	invalid := errors.New("invalid sandbox iGSP connection")
	f, err := os.Open(file)
	if err != nil {
		return nil, invalid
	}
	defer f.Close()
	var cfg igspConnection
	dec := json.NewDecoder(f)
	dec.DisallowUnknownFields()
	if dec.Decode(&cfg) != nil || dec.Decode(new(any)) != io.EOF || !core.Framed || !platform.ID.MatchString(cfg.Operator) || cfg.Operator == "local" || len(cfg.LaunchKey) < 64 || len(cfg.WalletKey) < 64 || bytes.Equal(cfg.LaunchKey, cfg.WalletKey) || !platform.ID.MatchString(cfg.KeyID) {
		return nil, invalid
	}
	var allowed bool
	err = core.Store.DB.QueryRow(ctx, `SELECT NOT EXISTS(SELECT FROM sandbox_wallets WHERE operator=$1) FROM operators WHERE id=$1`, cfg.Operator).Scan(&allowed)
	if err != nil || !allowed {
		return nil, invalid
	}
	profile := func(direction string, key []byte) signing.Profile {
		return signing.Profile{Tag: "sandbox." + cfg.Operator + "." + direction, Keys: map[string][]byte{cfg.KeyID: key}}
	}
	client, err := wallet.NewIGSP(cfg.WalletURL, cfg.Operator, nil, cfg.KeyID, profile("wallet", cfg.WalletKey))
	if err != nil {
		return nil, invalid
	}
	pair, err := tls.LoadX509KeyPair(cfg.Cert, cfg.PrivateKey)
	if err != nil {
		return nil, invalid
	}
	op := server.Operator{Signing: profile("launch", cfg.LaunchKey), Wallet: client}
	lookup := core.Lookup
	core.Lookup = func(name string) (server.Operator, bool) {
		if name == cfg.Operator {
			return op, true
		}
		if lookup != nil {
			return lookup(name)
		}
		local, ok := core.Operators[name]
		return local, ok
	}
	// The external listener has its own admission limits and no simulator lookup.
	external := *core
	external.Lookup = nil
	external.Operators = map[string]server.Operator{cfg.Operator: op}
	h := igspOnly(cfg.Operator, external.Handler())
	go delivery.Run(ctx, cfg.Operator, rounds.Engine{DB: core.Store.DB, Wallet: client})
	return &http.Server{Addr: ":8082", Handler: h, ReadTimeout: 8 * time.Second, MaxHeaderBytes: 32768, TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{pair}}}, nil
}

func igspOnly(operator string, handler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.EscapedPath(), "/igsp/v1/") || r.URL.EscapedPath() != r.URL.Path || r.Header.Get("X-Operator-ID") != operator {
			http.NotFound(w, r)
			return
		}
		handler.ServeHTTP(w, r)
	})
}
