package api_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func load(t *testing.T, name string) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(name + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Validate(t.Context()); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestOpenAPI(t *testing.T) {
	for file, n := range map[string]int{"game": 6, "operator": 6, "wallet": 1, "igsp": 5} {
		t.Run(file, func(t *testing.T) {
			doc := load(t, file)
			if doc.Info.License == nil || doc.Info.License.Name != "AGPL-3.0-only" {
				t.Fatal("missing Open RGS license")
			}
			if doc.Paths.Len() != n {
				t.Fatal("route count", doc.Paths.Len())
			}
			for path, item := range doc.Paths.Map() {
				for _, op := range item.Operations() {
					if op.OperationID == "" {
						t.Fatal(path)
					}
					if op.RequestBody != nil {
						body := op.RequestBody.Value.Content.Get("application/json")
						if body.Example != nil {
							if err := body.Schema.Value.VisitJSON(body.Example); err != nil {
								t.Fatal(path, err)
							}
						}
					}
					for _, r := range op.Responses.Map() {
						body := r.Value.Content.Get("application/json")
						if body != nil && body.Example != nil {
							if err := body.Schema.Value.VisitJSON(body.Example); err != nil {
								t.Fatal(path, err)
							}
						}
					}
				}
			}
		})
	}
}

// In production the profile and target owner come from the authenticated session.
// OpenAPI alone cannot express this stateful check.
func TestGameProfiles(t *testing.T) {
	doc := load(t, "game")
	for _, tc := range []struct {
		path     string
		wallet   bool
		key, bet string
		want     int
	}{
		{"/wallet/play", false, "", "", 200},
		{"/wallet/play", true, "", "", 400},
		{"/wallet/play", true, "c1", "", 200},
		{"/wallet/end-round", true, "c2", "", 400},
		{"/wallet/end-round", true, "c2", "28", 400},
		{"/wallet/end-round", true, "c2", "27", 200},
		{"/bet/event", true, "", "27", 200},
		{"/bet/event", true, "", "28", 400},
	} {
		op := doc.Paths.Value(tc.path).Post
		headers := http.Header{}
		headers.Set("Idempotency-Key", tc.key)
		headers.Set("X-Bet-ID", tc.bet)
		got := 200
		for _, ref := range op.Parameters {
			p := ref.Value
			required := p.Required || tc.wallet && p.Extensions["x-wallet-required"] == true
			val := headers.Get(p.Name)
			if required && val == "" || p.Name == "X-Bet-ID" && val != "" && val != "27" {
				got = 400
			}
		}
		if got != tc.want || op.Responses.Status(got) == nil {
			t.Fatal(tc, got)
		}
	}
}

func TestWalletActions(t *testing.T) {
	schema := load(t, "wallet").Paths.Value("/v1/wallet").Post.RequestBody.Value.Content.Get("application/json").Schema.Value
	for _, tc := range []struct {
		action   string
		amount   any
		original bool
		valid    bool
	}{
		{"balance", nil, false, true}, {"status", nil, false, false}, {"bet", "5.00", false, true},
		{"refund", "5.00", false, false}, {"refund", "5.00", true, true}, {"win", "7.50", true, true},
		{"win", "7.50", false, false}, {"bet", 5, false, false}, {"bet", "-5.00", false, false}, {"rollback", nil, false, false},
	} {
		body := map[string]any{"action": tc.action, "player_id": "p", "session_id": "s", "game_id": "g", "currency": "USD"}
		if tc.action != "balance" {
			body["transaction_id"] = "t"
		}
		if tc.amount != nil {
			body["round_id"] = "r"
			body["amount"] = tc.amount
		}
		if tc.original {
			body["bet_transaction_id"] = "bet-id"
		}
		b, _ := json.Marshal(body)
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		if err := schema.VisitJSON(v); (err == nil) != tc.valid {
			t.Fatal(tc, err)
		}
	}
}
