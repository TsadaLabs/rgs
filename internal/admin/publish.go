package admin

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/jackc/pgx/v5"
)

// Multipart avoids a second, Base64-encoded copy of the ZIP in memory.
// Metadata is bounded separately. Only the server can create asset references.
func (c *change) multipart(r *http.Request) (func(), error) {
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, invalid
	}
	file, err := os.CreateTemp("", "rgs-archive-*")
	if err != nil {
		return nil, invalid
	}
	cleanup := func() { file.Close(); os.Remove(file.Name()) }
	var size int64
	var metadata bool
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return cleanup, invalid
		}
		switch part.FormName() {
		case "metadata":
			if metadata {
				return cleanup, invalid
			}
			raw, err := io.ReadAll(io.LimitReader(part, (1<<20)+1))
			if err != nil || len(raw) > 1<<20 {
				return cleanup, invalid
			}
			var meta struct {
				Title, Game, Studio, Category string
				Cover                         []byte
			}
			if json.Unmarshal(raw, &meta) != nil {
				return cleanup, invalid
			}
			c.Title, c.Game, c.Studio, c.Category, c.Cover = meta.Title, meta.Game, meta.Studio, meta.Category, meta.Cover
			metadata = true
		case "archive":
			if size != 0 {
				return cleanup, invalid
			}
			size, err = io.Copy(file, io.LimitReader(part, platform.MaxArchive+1))
			if err != nil || size < 1 || size > platform.MaxArchive {
				return cleanup, invalid
			}
		default:
			return cleanup, invalid
		}
	}
	if !metadata || size == 0 {
		return cleanup, invalid
	}
	c.Files, c.media, err = readArchive(file, size)
	return cleanup, err
}

func readArchive(input io.ReaderAt, size int64) (map[string][]byte, map[string]*zip.File, error) {
	if size < 1 || size > platform.MaxArchive {
		return nil, nil, invalid
	}
	z, err := zip.NewReader(input, size)
	if err != nil || len(z.File) > 2*platform.MaxEntries {
		return nil, nil, invalid
	}
	files := map[string][]byte{}
	media := map[string]*zip.File{}
	seen := map[string]bool{}
	remaining := uint64(platform.MaxArchive)
	inline := int64(6 << 20)
	dir := ""
	for _, f := range z.File {
		if strings.HasPrefix(f.Name, "__MACOSX/") || f.FileInfo().IsDir() || f.Name == ".DS_Store" {
			continue
		}
		if len(seen) == 0 {
			folder, _, nested := strings.Cut(f.Name, "/")
			if nested && folder != "assets" {
				if !platform.ValidName(folder) {
					return nil, nil, invalid
				}
				dir = folder + "/"
			}
		}
		name, ok := strings.CutPrefix(f.Name, dir)
		if name == ".DS_Store" {
			continue
		}
		lower := strings.ToLower(name)
		if !ok || !f.Mode().IsRegular() || seen[lower] || len(seen) >= platform.MaxEntries || f.UncompressedSize64 > remaining {
			return nil, nil, invalid
		}
		seen[lower] = true
		remaining -= f.UncompressedSize64
		if platform.ValidAsset(name) {
			if f.UncompressedSize64 < 1 || f.UncompressedSize64 > platform.MaxAsset {
				return nil, nil, invalid
			}
			media[name] = f
			continue
		}
		if !platform.ValidName(name) || len(files) >= 40 || f.UncompressedSize64 > 3<<20 {
			return nil, nil, invalid
		}
		src, err := f.Open()
		if err != nil {
			return nil, nil, invalid
		}
		b, err := io.ReadAll(io.LimitReader(src, min(inline, 3<<20)+1))
		src.Close()
		inline -= int64(len(b))
		if err != nil || uint64(len(b)) != f.UncompressedSize64 || inline < 0 {
			return nil, nil, invalid
		}
		files[name] = b
	}
	if len(files["index.html"]) == 0 || len(files["index.json"]) == 0 {
		return nil, nil, invalid
	}
	return files, media, nil
}

func (c *change) saveMedia() (map[string]platform.Asset, error) {
	assets := map[string]platform.Asset{}
	for name, f := range c.media {
		src, err := f.Open()
		if err != nil {
			return nil, invalid
		}
		a, err := platform.PutAsset(src, int64(f.UncompressedSize64))
		src.Close()
		if err != nil {
			return nil, invalid
		}
		assets[name] = a
	}
	return assets, nil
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
		files, media, err := readArchive(bytes.NewReader(c.Archive), int64(len(c.Archive)))
		if err != nil {
			return err
		}
		c.Files, c.media = files, media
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
