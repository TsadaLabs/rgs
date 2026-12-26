package platform

import (
	_ "embed"
	"github.com/TsadaLabs/rgs/internal/sessions"
	sdk "github.com/TsadaLabs/rgs/sdk/ts"
	"html/template"
	"net/http"
	"strings"
)

//go:embed host.js
var hostJS []byte

//go:embed bridge.js
var bridgeJS []byte

//go:embed player.html
var playerHTML string

var player = template.Must(template.New("player").Parse(playerHTML))

// Frame runs uploaded code in an opaque sandbox. Only the fixed outer page
// holds the launch credential, talks to the API or accesses browser storage.
func (c *Cache) Frame(w http.ResponseWriter, r *http.Request, api, game string, nav sessions.Navigation) {
	digest, name, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/r/"), "/")
	version, found := c.versions.Load(digest)
	if !ok || !found || r.Method != "GET" || (strings.Contains(name, "/") && !ValidAsset(name)) {
		w.WriteHeader(404)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	prefix := game + "/r/" + digest + "/"
	outer, inner := "'none'", game
	if nav.Parent != "" {
		outer = nav.Parent
		inner += " " + nav.Parent
	}
	switch name {
	case "":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src "+game+"/r/host.js "+game+"/r/client.js; frame-src "+prefix+"index.html; connect-src "+api+"; style-src 'unsafe-inline'; frame-ancestors "+outer+"; base-uri 'none'; form-action 'none'")
		if nav.LobbyURL == "" {
			nav.LobbyURL = api + "/"
		}
		_ = player.Execute(w, struct {
			API string
			sessions.Navigation
		}{api, nav})
	case "index.html":
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts; default-src 'none'; script-src "+prefix+"; style-src "+prefix+" 'unsafe-inline'; img-src "+prefix+" data:; media-src "+prefix+"assets/; font-src "+prefix+"assets/; connect-src "+prefix+"assets/; frame-ancestors "+inner+"; base-uri 'none'; form-action 'none'")
		version.(loaded).serve(w, r, name)
	default:
		// Static modules use anonymous CORS from the opaque frame. No API or
		// credential-bearing responses share this policy.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		if name == "sdk.js" {
			w.Header().Set("Content-Type", "text/javascript")
			w.Write(bridgeJS)
			return
		}
		version.(loaded).serve(w, r, name)
	}
}

func FrameScript(w http.ResponseWriter, path string) bool {
	if path != "/r/host.js" && path != "/r/client.js" {
		return false
	}
	w.Header().Set("Content-Type", "text/javascript")
	if path == "/r/host.js" {
		w.Write(hostJS)
	} else {
		w.Write(sdk.Source)
	}
	return true
}
