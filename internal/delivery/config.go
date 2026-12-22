package delivery

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net/http"

	"github.com/TsadaLabs/rgs/internal/signing"
	"github.com/TsadaLabs/rgs/internal/wallet"
)

// Bootstrap is passed through a private pipe, never command-line arguments.
type Bootstrap struct {
	Operator, URL, Key string
	Profile            signing.Profile
	Certificate        []byte
}

func (b Bootstrap) Client() (*wallet.Client, error) {
	cert, err := x509.ParseCertificate(b.Certificate)
	if err != nil || b.Operator == "" || len(b.Profile.Keys[b.Key]) < 32 {
		return nil, errors.New("invalid worker bootstrap")
	}
	roots := x509.NewCertPool()
	roots.AddCert(cert)
	return wallet.New(b.URL, &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}, b.Key, b.Profile)
}
