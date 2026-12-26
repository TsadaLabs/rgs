package igsp

import (
	"encoding/json"
	"math/big"
	"testing"

	"github.com/TsadaLabs/rgs/internal/catalog"
)

func TestTerms(t *testing.T) {
	r := &catalog.Release{
		Levels: []int64{1000000, 10000000},
		Modes: map[string]*catalog.Mode{
			"base":  {Definition: catalog.Definition{Cost: "1"}, RTP: big.NewRat(95, 100)},
			"extra": {Definition: catalog.Definition{Cost: "1.25"}, RTP: big.NewRat(96, 100)},
		},
	}
	check := func(lo, hi int64, want string) {
		t.Helper()
		got, err := Terms(r, lo, hi, "https://cdn.example.invalid/")
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(got)
		if err != nil || string(raw) != want {
			t.Fatalf("got %s, expected %s (%v)", raw, want, err)
		}
	}
	check(1, 20000000, `{}`)
	check(1300000, 9000000, "null")
	r.HasBonusBuy = new(false)
	check(1100000, 9000000, `{"has_bonus_buy":false,"rtp":"0.96000000"}`)
	r.HasBonusBuy = new(true)
	r.Modes["extra"].RTP = big.NewRat(95, 100)
	check(1, 20000000, `{"has_bonus_buy":true,"rtp":"0.95000000"}`)
	r.Images = map[string]string{"square": "assets/cover.webp"}
	game, err := Terms(r, 1, 20000000, "https://cdn.example.invalid/r/game/")
	if err != nil || game.Images["square"] != "https://cdn.example.invalid/r/game/assets/cover.webp" || r.Images["square"] != "assets/cover.webp" {
		t.Fatal("public image URL or source metadata changed", err)
	}
}
