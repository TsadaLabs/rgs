package platform

import (
	"context"
	"encoding/json"
	"github.com/TsadaLabs/rgs/internal/catalog"
	sdk "github.com/TsadaLabs/rgs/sdk/ts"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

type loaded struct {
	Assets  map[string]Asset
	Release *catalog.Release
	Files   map[string][]byte
}
type Cache struct{ versions sync.Map }

func Host(hash string) string {
	if len(hash) != 64 {
		return ""
	}
	return hash[:32] + "." + hash[32:] + ".localhost:18090"
}
func (c *Cache) Find(hash string) *catalog.Release {
	if v, ok := c.versions.Load(hash); ok {
		return v.(loaded).Release
	}
	return nil
}
func (c *Cache) Origin(origin string) bool {
	h := strings.ReplaceAll(strings.TrimSuffix(strings.TrimPrefix(origin, "http://"), ".localhost:18090"), ".", "")
	return origin == "http://"+Host(h) && c.Find(h) != nil
}
func (c *Cache) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := strings.ReplaceAll(strings.TrimSuffix(r.Host, ".localhost:18090"), ".", "")
	v, ok := c.versions.Load(h)
	if !ok || r.Host != Host(h) || r.Method != "GET" {
		w.WriteHeader(404)
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	v.(loaded).serve(w, r, name)
}
func serveAsset(w http.ResponseWriter, files map[string][]byte, name string) {
	mime := map[string]string{".js": "text/javascript", ".html": "text/html", ".css": "text/css", ".png": "image/png", ".jpg": "image/jpeg", ".webp": "image/webp"}[path.Ext(name)]
	data := files[name]
	if name == "thumbnail.svg" {
		mime = "image/svg+xml"
		data = []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 200 200"><rect width="200" height="200" rx="22" fill="#24194a"/><path fill="#bc95ff" d="M100 18 174 81 100 182 26 81Z"/><path fill="#def" d="M100 18 129 81 68 81Z"/><path fill="#7158bd" d="M100 182 129 81 68 81Z"/></svg>`)
	}
	if name == "sdk.js" {
		data = sdk.Source
	}
	if mime == "" || len(data) == 0 {
		w.WriteHeader(404)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(data)
}
func (c *Cache) warm(hash string, raw []byte) bool {
	var p Package
	if Digest(raw) != hash || json.Unmarshal(raw, &p) != nil {
		return false
	}
	release, err := p.Load(raw)
	if err != nil {
		return false
	}
	for _, a := range p.Assets {
		if !a.intact() {
			return false
		}
	}
	c.versions.Store(hash, loaded{Release: release, Files: p.Files, Assets: p.Assets})
	return true
}
func (c *Cache) Warm(ctx context.Context, db *pgxpool.Pool) {
	for ctx.Err() == nil {
		var hash string
		var raw []byte
		if db.QueryRow(ctx, `SELECT digest,content FROM packages WHERE status='approved' AND NOT warm AND coalesce(problem,'')='' ORDER BY created_at LIMIT 1`).Scan(&hash, &raw) != nil {
			time.Sleep(300 * time.Millisecond)
			continue
		}
		ok := c.warm(hash, raw)
		db.Exec(ctx, `UPDATE packages SET warm=$2,problem=CASE WHEN $2 THEN '' ELSE 'warmup failed' END WHERE digest=$1`, hash, ok)
	}
}
