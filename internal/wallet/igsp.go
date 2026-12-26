package wallet

import (
	"errors"
	"net/http"
	"regexp"
	"unicode/utf8"

	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/TsadaLabs/rgs/internal/signing"
)

const IGSPHookPath = "/igsp/v1/wallet"

var operatorToken = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
var gameID = regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)
var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// NewIGSP explicitly selects the Tsada profile for one configured operator.
// No fallback to the simulator or the native wallet path is permitted.
func NewIGSP(endpoint, operator string, transport http.RoundTripper, key string, p signing.Profile) (*Client, error) {
	if !operatorToken.MatchString(operator) || p.Tag == "" || key == "" || len(p.Keys[key]) < 32 {
		return nil, errors.New("invalid iGSP operator or signing profile")
	}
	return newClient(endpoint, transport, key, p, operator)
}

type hookRequest struct {
	Request
	Type string `json:"type,omitempty"`
}

func igspHook(q Request) (hookRequest, error) {
	validID := func(s string) bool { return s != "" && len(s) <= 256 && utf8.ValidString(s) }
	if !validID(q.Player) || !validID(q.Session) || !gameID.MatchString(q.Game) || !currencyCode.MatchString(q.Currency) {
		return hookRequest{}, ErrBlocked
	}
	h := hookRequest{Request: q}
	switch q.Action {
	case "balance":
		if q.Amount != "" || q.Round != "" || q.Bet != "" || q.ID != "" {
			return hookRequest{}, ErrBlocked
		}
	case "bet", "win", "refund":
		units, err := money.Parse(q.Amount, 2)
		if err != nil || units <= 0 || !validID(q.ID) || !validID(q.Round) ||
			q.Action == "bet" && q.Bet != "" || q.Action != "bet" && (!validID(q.Bet) || q.ID == q.Bet) {
			return hookRequest{}, ErrBlocked
		}
		h.Type = "bet"
		if q.Action == "win" {
			h.Type = "win"
		}
	default:
		return hookRequest{}, ErrBlocked
	}
	return h, nil
}
