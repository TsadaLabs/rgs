//go:build integration

package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/TsadaLabs/rgs/internal/igsp"
	"github.com/TsadaLabs/rgs/internal/sessions"
)

func TestOperatorCatalog(t *testing.T) {
	h := setup(t, "", 0)
	ctx := t.Context()
	exec := func(statement string, args ...any) {
		t.Helper()
		_, err := h.db.Exec(ctx, statement, args...)
		must(t, err)
	}
	exec("INSERT INTO games VALUES('zz-party')")
	exec("INSERT INTO studio_games VALUES('zz-party','orchard')")
	exec("INSERT INTO releases(game,digest) VALUES('zz-party',$1)", h.release.Digest)
	exec("INSERT INTO assignments(operator,game,digest,currency,countries) VALUES('local','zz-party',$1,'USD',ARRAY['CA','DE'])", h.release.Digest)
	defer exec("DELETE FROM assignments WHERE operator='local' AND game='zz-party'")
	type page struct {
		Data []igsp.Game
		Meta struct {
			AsOf    time.Time `json:"as_of"`
			HasMore bool      `json:"has_more"`
		}
		Cursor struct{ Next string }
	}
	resource := "games"
	get := func(operator, query string, want int) page {
		t.Helper()
		req, err := http.NewRequest("GET", h.app.URL+"/igsp/v1/"+resource+query, nil)
		must(t, err)
		req.Header.Set("X-Operator-ID", operator)
		if operator != "" {
			must(t, h.operators[operator].Signing.Sign(req, "key"))
		}
		res := h.send(req)
		if res.code != want {
			t.Fatalf("catalog: %d, want %d", res.code, want)
		}
		var p page
		if want == 200 {
			must(t, json.Unmarshal(res.body, &p))
		} else {
			var e struct{ Error string }
			must(t, json.Unmarshal(res.body, &e))
			if e.Error == "" {
				t.Fatal("missing error")
			}
		}
		return p
	}
	get("", "", 401)
	get("local", "?limit=0", 400)
	get("local", "?limit=1&limit=2", 400)
	get("local", "?updated_after=bad", 400)
	first := get("local", "?limit=1", 200)
	if len(first.Data) != 1 || first.Data[0].ID != sessions.Game || !first.Meta.HasMore || first.Cursor.Next == "" {
		t.Fatal("first page")
	}
	query := "?limit=1&cursor=" + url.QueryEscape(first.Cursor.Next)
	resource = "providers"
	get("", "", 401)
	get("local", query, 410)
	providers := get("local", "", 200)
	if len(providers.Data) != 1 || providers.Data[0].ID != "orchard" || providers.Data[0].Name != "Orchard Lab" || !slices.Equal(providers.Data[0].Currencies, []string{"USD"}) {
		t.Fatal("studio projection")
	}
	resource = "games"
	get("other", query, 410)
	get("local", query+"&updated_after=2026-01-01T00:00:00Z", 410)
	get("local", "?limit=2&cursor="+first.Cursor.Next, 410)
	exec("UPDATE assignments SET enabled=false WHERE game='zz-party' AND operator='local'")
	second := get("local", query, 200)
	if len(second.Data) != 1 || !second.Meta.AsOf.Equal(first.Meta.AsOf) || second.Meta.HasMore || second.Cursor.Next != "" {
		t.Fatal("snapshot changed")
	}
	game := second.Data[0]
	if game.ID != "zz-party" || game.Status != "active" || game.ProviderID != "orchard" || !game.HasDemo ||
		slices.Contains(game.RestrictedCountries, "CA") || slices.Contains(game.RestrictedCountries, "DE") || !slices.Contains(game.RestrictedCountries, "US") {
		t.Fatal("invalid game or country policy")
	}
	since := func(at time.Time) page {
		return get("local", "?limit=1&updated_after="+url.QueryEscape(at.Format(time.RFC3339Nano)), 200)
	}
	delta := since(first.Meta.AsOf)
	if len(delta.Data) != 1 || delta.Data[0].ID != "zz-party" || delta.Data[0].Status != "inactive" {
		t.Fatal("missing withdrawal", len(delta.Data))
	}
	if len(since(delta.Meta.AsOf).Data) != 0 {
		t.Fatal("unchanged catalog emitted a diff")
	}
	exec("UPDATE assignments SET enabled=true WHERE game='zz-party' AND operator='local'")
	back := since(delta.Meta.AsOf)
	if len(back.Data) != 1 || back.Data[0].Status != "active" {
		t.Fatal("missing reactivation")
	}
	if len(get("other", "", 200).Data) != 1 {
		t.Fatal("operator isolation")
	}
	resource = "providers"
	exec("UPDATE assignments SET enabled=false WHERE operator='local'")
	defer exec("UPDATE assignments SET enabled=true WHERE operator='local' AND game=$1", sessions.Game)
	withdrawn := since(providers.Meta.AsOf)
	if len(withdrawn.Data) != 1 || withdrawn.Data[0].Status != "inactive" || len(get("local", "", 200).Data) != 0 {
		t.Fatal("studio withdrawal")
	}
}
