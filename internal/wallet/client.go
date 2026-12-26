package wallet

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/signing"
)

var ErrBlocked = errors.New("wallet intervention required")
var ErrUnknown = errors.New("wallet result unconfirmed")

type Client struct {
	endpoint     string
	http         *http.Client
	key          string
	profile      signing.Profile
	igspOperator string
}

// New pins the full registered URL. No part of it comes from an init request.
func New(endpoint string, transport http.RoundTripper, key string, p signing.Profile) (*Client, error) {
	return newClient(endpoint, transport, key, p, "")
}

func newClient(endpoint string, transport http.RoundTripper, key string, p signing.Profile, operator string) (*Client, error) {
	path := "/v1/wallet"
	if operator != "" {
		path = IGSPHookPath
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.EscapedPath() != path || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("invalid wallet endpoint")
	}
	return &Client{endpoint: endpoint, key: key, profile: p, igspOperator: operator,
		http: &http.Client{Timeout: 2 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) Call(ctx context.Context, q Request) (Receipt, int64, error) {
	var r Receipt
	switch q.Action {
	case "balance", "bet", "win", "refund":
	default:
		return r, 0, ErrBlocked
	}
	var body any = q
	if c.igspOperator != "" {
		hook, err := igspHook(q)
		if err != nil {
			return r, 0, err
		}
		body = hook
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return r, 0, ErrUnknown
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewReader(raw))
	if err != nil {
		return r, 0, ErrUnknown
	}
	req.Header.Set("Content-Type", "application/json")
	if c.igspOperator != "" {
		req.Header.Set("X-Operator-ID", c.igspOperator)
	}
	if c.profile.Sign(req, c.key) != nil {
		return r, 0, ErrUnknown
	}
	res, err := c.http.Do(req)
	if err != nil {
		return r, 0, ErrUnknown
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 400, 401, 403, 409, 422:
		return r, 0, ErrBlocked
	}
	if res.StatusCode != 200 {
		return r, 0, ErrUnknown
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 16385))
	if err != nil || len(b) > 16384 || !decodeReceipt(b, &r) || r.ID != q.ID {
		return Receipt{}, 0, ErrUnknown
	}
	if q.Action == "balance" {
		if r.Status != "" || r.Reference != "" || r.Reason != "" {
			return Receipt{}, 0, ErrUnknown
		}
	} else {
		if r.Status == "rejected" && r.Reason != "" && r.Reference == "" && r.Balance == "" && (r.Currency == "" || c.igspOperator == "" && r.Currency == q.Currency) {
			return r, 0, nil
		}
		if r.Status != "applied" || r.Reference == "" || r.Reason != "" {
			return Receipt{}, 0, ErrUnknown
		}
	}
	units, err := money.Parse(r.Balance, 2)
	if err != nil || r.Currency != q.Currency {
		return Receipt{}, 0, ErrUnknown
	}
	return r, units, nil
}

// Reject ambiguous receipts rather than guessing which field was authoritative.
func decodeReceipt(data []byte, out *Receipt) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return false
	}
	fields := map[string]*string{
		"status": &out.Status, "transaction_id": &out.ID, "operator_transaction_id": &out.Reference,
		"balance": &out.Balance, "currency": &out.Currency, "reason": &out.Reason,
	}
	for d.More() {
		tok, err := d.Token()
		k, ok := tok.(string)
		target := fields[k]
		if err != nil || !ok || target == nil || d.Decode(target) != nil || *target == "" {
			return false
		}
		delete(fields, k)
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}
