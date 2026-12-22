// Package signing implements the Open RGS HTTP Message Signatures profile.
package signing

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"time"

	"github.com/yaronf/httpsign"
)

var ErrInvalid = errors.New("invalid request signature")

// Profile identifies a single operator, environment and direction. Rotate by
// keeping the previous verification key available until its messages expire.
type Profile struct {
	Tag  string
	Keys map[string][]byte
}

type Nonces interface {
	Claim(context.Context, string, string, string, time.Time) error
}

const lifetime = 30 * time.Second

var digestOptions = httpsign.NewDigestOptions().SetMaxBodySize(1 << 20)

func fields(req *http.Request) httpsign.Fields {
	f := httpsign.NewFields().AddHeaders("@method", "@authority", "@path", "@query")
	if req.Method == "POST" {
		f.AddHeaders("content-type", "content-digest")
	}
	return *f.AddHeaderOptional("x-operator-id").AddHeaderOptional("idempotency-key")
}

func (p Profile) Sign(req *http.Request, keyID string) error {
	key := p.Keys[keyID]
	if p.Tag == "" || keyID == "" || len(key) < 32 {
		return ErrInvalid
	}
	if req.Method == "POST" {
		if req.Body == nil || req.Header.Get("Content-Type") != "application/json" {
			return ErrInvalid
		}
		d, err := httpsign.GenerateContentDigestHeader(&req.Body, []string{httpsign.DigestSha256}, digestOptions)
		if err != nil {
			return err
		}
		req.Header.Set("Content-Digest", d)
	} else if req.Method != "GET" || req.ContentLength != 0 {
		return ErrInvalid
	}
	config := httpsign.NewSignConfig().SetKeyID(keyID).SetTag(p.Tag).SignAlg(true).SignCreated(true).SetNonce(rand.Text()).SetExpiresAfter(int64(lifetime / time.Second))
	signer, err := httpsign.NewHMACSHA256Signer(key, config, fields(req))
	if err != nil {
		return err
	}
	input, sig, err := httpsign.SignRequest("rgs", *signer, req)
	if err != nil {
		return err
	}
	req.Header.Set("Signature-Input", input)
	req.Header.Set("Signature", sig)
	return nil
}

func (p Profile) Verify(req *http.Request, store Nonces) error {
	if store == nil || p.Tag == "" || (req.Method != "POST" && req.Method != "GET") {
		return ErrInvalid
	}
	for _, h := range []string{"Signature", "Signature-Input", "Content-Type", "Content-Digest", "Idempotency-Key"} {
		if len(req.Header.Values(h)) > 1 {
			return ErrInvalid
		}
	}
	if req.Method == "GET" && req.ContentLength != 0 {
		return ErrInvalid
	}
	d, err := httpsign.RequestDetails("rgs", req)
	if err != nil || d.KeyID == nil || *d.KeyID == "" ||
		d.Tag == nil || *d.Tag != p.Tag || d.Alg != "hmac-sha256" ||
		d.Nonce == nil || len(*d.Nonce) < 16 || len(*d.Nonce) > 128 ||
		d.Created == nil || d.Expires == nil || !d.Expires.After(*d.Created) ||
		d.Expires.Sub(*d.Created) > lifetime || !time.Now().Before(*d.Expires) {
		return ErrInvalid
	}
	key := p.Keys[*d.KeyID]
	if len(key) < 32 {
		return ErrInvalid
	}
	config := httpsign.NewVerifyConfig().SetKeyID(*d.KeyID).SetVerifyCreated(true).SetNotOlderThan(lifetime).SetRejectExpired(true)
	verifier, err := httpsign.NewHMACSHA256Verifier(key, config, fields(req))
	if err != nil || httpsign.VerifyRequest("rgs", *verifier, req) != nil {
		return ErrInvalid
	}
	if req.Method == "POST" {
		if req.Body == nil || req.Header.Get("Content-Type") != "application/json" ||
			httpsign.ValidateContentDigestHeader(req.Header.Values("Content-Digest"), &req.Body, []string{httpsign.DigestSha256}, digestOptions) != nil {
			return ErrInvalid
		}
	}
	// Claim only authenticated messages so malformed traffic cannot burn a nonce.
	return store.Claim(req.Context(), p.Tag, *d.KeyID, *d.Nonce, *d.Expires)
}
