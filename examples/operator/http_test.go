package operator

import (
	"strings"
	"testing"
)

func TestInvalidRequests(t *testing.T) {
	for _, s := range []string{
		`{"action":"balance","player_id":"p","session_id":"s","game_id":"g","currency":"USD","currency":"EUR"}`,
		`{"action":"status","transaction_id":"t","player_id":"p","session_id":"s","game_id":"g","currency":"USD"}`,
		`{"action":"refund","player_id":"p","session_id":"s","game_id":"g","currency":"USD","amount":"5.00","round_id":"r","transaction_id":"t"}`,
		`{"action":"balance","player_id":"p","session_id":"s","game_id":"g","currency":"USD"}{}`,
		`{"action":"balance","player_id":"p","session_id":"s","game_id":"g","currency":"USD","Amount":null}`,
	} {
		if _, err := decode(strings.NewReader(s)); err == nil {
			t.Fatal(s)
		}
	}
}
