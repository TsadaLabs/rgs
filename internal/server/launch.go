package server

import (
	"net/http"
	"regexp"

	"github.com/TsadaLabs/rgs/internal/sessions"
)

var countryCode = regexp.MustCompile(`^[A-Z]{2}$`)
var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func decodeSession(r *http.Request, in *sessions.Launch) (demo, valid bool) {
	fields := []string{"game_id", "device", "language", "currency"}
	if r.URL.Path != "/igsp/v1/sessions" {
		demo = r.URL.Path == "/v1/games/init-demo"
		if !demo {
			fields = append(fields, "country", "player_id", "session_id")
		}
		return demo, decode(r, in, fields...)
	}
	var body struct {
		Game     string  `json:"game_id"`
		Device   string  `json:"device"`
		Language string  `json:"language"`
		Currency string  `json:"currency"`
		Demo     *bool   `json:"is_demo"`
		Country  *string `json:"country"`
		Player   *string `json:"player_id"`
		External *string `json:"session_id"`
		Lobby    *string `json:"lobby_url"`
	}
	if !decode(r, &body, append(fields, "is_demo", "country", "player_id", "session_id", "lobby_url")...) ||
		body.Demo == nil || !currencyCode.MatchString(body.Currency) {
		return false, false
	}
	in.Game, in.Device, in.Language, in.Currency = body.Game, body.Device, body.Language, body.Currency
	if body.Lobby != nil {
		if *body.Lobby == "" {
			return false, false
		}
		in.LobbyURL = *body.Lobby
	}
	if *body.Demo {
		return true, body.Country == nil && body.Player == nil && body.External == nil
	}
	if body.Country == nil || body.Player == nil || body.External == nil || !countryCode.MatchString(*body.Country) {
		return false, false
	}
	in.Country, in.Player, in.External = *body.Country, *body.Player, *body.External
	return false, true
}
