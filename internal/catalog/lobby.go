package catalog

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/language"
)

// Lobby holds optional, studio-declared metadata from the release manifest.
// Pointers distinguish an explicit false from an unreported feature.
type Lobby struct {
	Languages        []string          `json:"languages,omitempty"`
	ReleaseDate      string            `json:"release_date,omitempty"`
	HasBonusBuy      *bool             `json:"has_bonus_buy,omitempty"`
	HasFreespins     *bool             `json:"has_freespins,omitempty"`
	HasJackpot       *bool             `json:"has_jackpot,omitempty"`
	Volatility       string            `json:"volatility,omitempty"`
	MaxWinMultiplier json.Number       `json:"max_win_multiplier,omitempty"`
	Tags             []string          `json:"tags,omitempty"`
	Images           map[string]string `json:"images,omitempty"`
}

var multiplier = regexp.MustCompile(`^(0|[1-9][0-9]{0,11})(\.[0-9]{1,6})?$`)

func (l Lobby) valid() bool {
	if l.ReleaseDate != "" {
		if _, err := time.Parse(time.DateOnly, l.ReleaseDate); err != nil {
			return false
		}
	}
	switch l.Volatility {
	case "", "low", "medium", "high", "very_high":
	default:
		return false
	}
	if v := l.MaxWinMultiplier.String(); v != "" && (!multiplier.MatchString(v) || strings.Trim(v, "0.") == "") {
		return false
	}
	if len(l.Languages) > 64 || len(l.Tags) > 32 || l.Languages != nil && len(l.Languages) == 0 || l.Tags != nil && len(l.Tags) == 0 || l.Images != nil && len(l.Images) == 0 {
		return false
	}
	for _, values := range [][]string{l.Languages, l.Tags} {
		seen := map[string]bool{}
		for _, v := range values {
			key := strings.ToLower(v)
			if seen[key] || v == "" || strings.TrimSpace(v) != v || utf8.RuneCountInString(v) > 48 || strings.IndexFunc(v, unicode.IsControl) >= 0 {
				return false
			}
			seen[key] = true
		}
	}
	for _, v := range l.Languages {
		if _, err := language.Parse(v); err != nil || len(v) > 16 || strings.Contains(v, "_") {
			return false
		}
	}
	for shape, path := range l.Images {
		if (shape != "square" && shape != "portrait" && shape != "landscape") || path == "" {
			return false
		}
	}
	return true
}
