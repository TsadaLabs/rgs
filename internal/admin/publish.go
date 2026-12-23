package admin

import (
	"archive/zip"
	"bytes"
	"context"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/jackc/pgx/v5"
)

// Decode in memory only. Limit both the metadata and the actual bytes read.
// Accept a flat archive or one enclosing directory, including Finder archives.
func unpack(data []byte) (map[string][]byte, error) {
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(z.File) > 100 {
		return nil, invalid
	}
	files := map[string][]byte{}
	seen := map[string]bool{}
	remaining := int64(6 << 20)
	dir := ""
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "__MACOSX/") || f.FileInfo().IsDir() {
			continue
		}
		folder, name := "", f.Name
		if i := strings.IndexByte(name, '/'); i >= 0 {
			folder, name = name[:i+1], name[i+1:]
			if folder == "/" || folder == "../" || folder == "./" || strings.Contains(folder, "\\") {
				return nil, invalid
			}
		}
		if name == ".DS_Store" {
			continue
		}
		if len(files) == 0 {
			dir = folder
		}
		if folder != dir || !f.Mode().IsRegular() || !platform.ValidName(name) || seen[strings.ToLower(name)] || len(files) >= 40 || f.UncompressedSize64 > 3<<20 {
			return nil, invalid
		}
		seen[strings.ToLower(name)] = true
		src, err := f.Open()
		if err != nil {
			return nil, invalid
		}
		b, err := io.ReadAll(io.LimitReader(src, min(remaining, 3<<20)+1))
		src.Close()
		remaining -= int64(len(b))
		if err != nil || len(b) > 3<<20 || remaining < 0 {
			return nil, invalid
		}
		files[name] = b
	}
	if len(files["index.html"]) == 0 || len(files["index.json"]) == 0 {
		return nil, invalid
	}
	return files, nil
}

func (c *change) prepare() error {
	c.Title = strings.TrimSpace(c.Title)
	if c.Title == "" {
		c.Title = c.Game
	}
	if c.Category == "" {
		c.Category = "Instant"
	}
	if utf8.RuneCountInString(c.Title) > 80 || (c.Category != "Instant" && c.Category != "Slots") {
		return invalid
	}
	if len(c.Cover) > 0 {
		cfg, format, err := image.DecodeConfig(bytes.NewReader(c.Cover))
		if err != nil || len(c.Cover) > 512<<10 || (format != "jpeg" && format != "png") || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width*cfg.Height > 8000000 {
			return invalid
		}
	}
	if len(c.Archive) > 0 {
		if len(c.Files) > 0 {
			return invalid
		}
		files, err := unpack(c.Archive)
		if err != nil {
			return err
		}
		c.Files = files
	}
	return nil
}

// An isolated, demo-only operator has no wallet or public launcher. One per
// digest lets previews coexist with any current assignment, including rollback.
func trial(ctx context.Context, tx pgx.Tx, c change) (any, error) {
	op := "@preview:" + c.Digest
	if len(c.Digest) != 64 {
		return nil, invalid
	}
	if _, err := tx.Exec(ctx, "INSERT INTO operators VALUES($1,true) ON CONFLICT DO NOTHING", op); err != nil {
		return nil, err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO assignments(operator,game,digest,currency,countries)
 SELECT $1,game,digest,'USD',ARRAY['CA'] FROM packages WHERE game=$2 AND digest=$3 AND status='approved' AND warm
 ON CONFLICT(operator,game) DO UPDATE SET enabled=true`, op, c.Game, c.Digest)
	if err != nil || tag.RowsAffected() != 1 {
		return nil, invalid
	}
	return ticket(ctx, tx, op, c.Game, "preview", "demo")
}

// Apply every selection in one transaction. Reuse policy and activation
// checks. Preserve operator-specific limits on upgrades unless explicitly edited.
func publish(ctx context.Context, tx pgx.Tx, u identity, c change) (any, error) {
	if len(c.Operators) == 0 || len(c.Operators) > 100 || c.Game == "demo-orchard" {
		return nil, invalid
	}
	seen := map[string]bool{}
	for _, op := range c.Operators {
		if !platform.ID.MatchString(op) || seen[op] {
			return nil, invalid
		}
		seen[op] = true
		c.Operator = op
		var ready, exists bool
		err := tx.QueryRow(ctx, `SELECT w.ready=w.generation AND o.enabled,
    EXISTS(SELECT FROM assignments WHERE operator=$1 AND game=$2)
    FROM sandbox_wallets w JOIN operators o ON o.id=w.operator WHERE w.operator=$1 FOR SHARE OF w,o`, op, c.Game).Scan(&ready, &exists)
		if err != nil || !ready {
			return nil, invalid
		}
		if !exists || c.ReplacePolicy {
			if _, err = apply(ctx, tx, u, "", "policy", c); err != nil {
				return nil, err
			}
		}
		if _, err = apply(ctx, tx, u, "", "activate", c); err != nil {
			return nil, err
		}
		if err = journal.Audit(ctx, tx, u.Actor, op, "activate", c.Game+" "+c.Digest, "sandbox publication"); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

func (s *Server) cover(w http.ResponseWriter, r *http.Request) {
	login, ok := s.sessions.get(key(r, "console"), false)
	if !ok || login.user.Role != "owner" {
		w.WriteHeader(403)
		return
	}
	var b []byte
	if s.Engine.DB.QueryRow(r.Context(), "SELECT cover FROM packages WHERE digest=$1", r.PathValue("digest")).Scan(&b) != nil || len(b) == 0 {
		w.WriteHeader(404)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Write(b)
}
