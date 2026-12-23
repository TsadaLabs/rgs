package admin

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/TsadaLabs/rgs/internal/platform"
)

// A static, scriptless preview. Never serve submitted HTML as an admin page.
func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	login, ok := s.sessions.get(key(r, "console"), false)
	if !ok {
		w.WriteHeader(401)
		return
	}
	u := login.user
	digest := r.PathValue("digest")
	if len(digest) != 64 || !s.audit(r, u, "preview", digest, "requested") {
		w.WriteHeader(403)
		return
	}
	var raw []byte
	err := s.Engine.DB.QueryRow(r.Context(), `SELECT content FROM packages JOIN studio_games USING(game)
 WHERE digest=$1 AND status IN ('verified','approved') AND ($2 IN ('publisher','owner') OR ($2='studio'
 AND (studio_games.studio=$4 OR ($4='' AND EXISTS(SELECT FROM members m WHERE m.studio=studio_games.studio AND actor=$3)))))`, digest, u.Role, u.Actor, login.studio).Scan(&raw)
	if err != nil {
		w.WriteHeader(404)
		return
	}
	var p platform.Package
	if platform.Digest(raw) != digest || json.Unmarshal(raw, &p) != nil {
		w.WriteHeader(409)
		return
	}
	names := []string{}
	for name := range p.Files {
		if strings.HasSuffix(name, ".css") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var out strings.Builder
	out.WriteString(`<!doctype html><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'"><style>`)
	for _, name := range names {
		out.Write(p.Files[name])
	}
	out.WriteString("</style>")
	out.Write(p.Files["index.html"])
	write(w, map[string]string{"html": out.String()})
}
