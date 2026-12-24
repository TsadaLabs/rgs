package platform

import (
	_ "embed"
	sdk "github.com/TsadaLabs/rgs/sdk/ts"
	"net/http"
	"strings"
)

//go:embed host.js
var hostJS []byte

//go:embed bridge.js
var bridgeJS []byte

// Frame runs uploaded code in an opaque sandbox. Only the fixed outer page
// holds the launch credential, talks to the API or accesses browser storage.
func (c *Cache) Frame(w http.ResponseWriter, r *http.Request, api, game string) {
	digest, name, ok := strings.Cut(strings.TrimPrefix(r.URL.Path, "/r/"), "/")
	version, found := c.versions.Load(digest)
	if !ok || !found || r.Method != "GET" || (strings.Contains(name, "/") && !ValidAsset(name)) {
		w.WriteHeader(404)
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	prefix := game + "/r/" + digest + "/"
	switch name {
	case "":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src "+game+"/r/host.js "+game+"/r/client.js; frame-src "+prefix+"index.html; connect-src "+api+"; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Write([]byte(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Tsada RGS · Play</title><style>body{margin:0;background:#10172a;color:white;font:14px system-ui}iframe{display:block;width:100%;height:100dvh;border:0}</style><body data-api="` + api + `"><iframe sandbox="allow-scripts" title="Game"></iframe><script type="module" src="/r/host.js"></script></body></html>`))
	case "index.html":
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts; default-src 'none'; script-src "+prefix+"; style-src "+prefix+" 'unsafe-inline'; img-src "+prefix+" data:; media-src "+prefix+"assets/; font-src "+prefix+"assets/; connect-src "+prefix+"assets/; frame-ancestors "+game+"; base-uri 'none'; form-action 'none'")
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
