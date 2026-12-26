// Package igsp projects approved Tsada RGS releases onto the public iGSP Tsada profile.
package igsp

import (
	"math/big"
	"slices"
	"time"

	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/money"
	"golang.org/x/text/language"
)

// Game is the complete public card. The internal release never crosses the API.
type Game struct {
	ID                  string    `json:"id"`
	ProviderID          string    `json:"provider_id"`
	Name                string    `json:"name"`
	Thumbnail           string    `json:"thumbnail"`
	Categories          []string  `json:"categories"`
	Currencies          []string  `json:"currencies"`
	Devices             []string  `json:"devices"`
	RestrictedCountries []string  `json:"restricted_countries"`
	HasDemo             bool      `json:"has_demo"`
	Status              string    `json:"status"`
	UpdatedAt           time.Time `json:"updated_at"`
	GameTerms
}

type GameTerms struct {
	catalog.Lobby
	RTP string `json:"rtp,omitempty"`
}

var countries = func() []string {
	var codes []string
	for _, r := range language.Supported.Regions() {
		if r.IsCountry() && len(r.String()) == 2 {
			codes = append(codes, r.String())
		}
	}
	slices.Sort(codes)
	return codes
}()

// RestrictedCountries converts the server's assignment allowlist to the
// operator contract. Launch authorization always checks the original policy.
func RestrictedCountries(allowed []string) []string {
	out := make([]string, 0, len(countries))
	for _, code := range countries {
		if !slices.Contains(allowed, code) {
			out = append(out, code)
		}
	}
	return out
}

// Terms keeps stake limits private. Only playable modes contribute to the
// displayed RTP. A nil result means this assignment offers no playable stake.
func Terms(r *catalog.Release, minUnits, maxUnits int64, assetBase string) (*GameTerms, error) {
	var rate *big.Rat
	var mixed bool
	for _, mode := range r.Modes {
		for _, level := range r.Levels {
			debit, _, err := money.Calculate(level, mode.Cost.String(), 0, 2)
			if err != nil {
				return nil, err
			}
			if debit < minUnits || debit > maxUnits {
				continue
			}
			if rate == nil {
				rate = mode.RTP
			} else if rate.Cmp(mode.RTP) != 0 {
				mixed = true
			}
			break
		}
	}
	if rate == nil {
		return nil, nil
	}
	terms := &GameTerms{Lobby: r.Lobby}
	if len(r.Images) > 0 {
		terms.Images = make(map[string]string, len(r.Images))
		for shape, name := range r.Images {
			terms.Images[shape] = assetBase + name
		}
	}
	if !mixed {
		terms.RTP = rate.FloatString(8)
	}
	return terms, nil
}
