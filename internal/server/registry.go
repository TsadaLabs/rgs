package server

import (
	"context"
	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/sessions"
)

func (s Server) lookup(name string) (Operator, bool) {
	if s.Lookup != nil {
		return s.Lookup(name)
	}
	op, ok := s.Operators[name]
	return op, ok
}
func (s Server) version(digest string) *catalog.Release {
	if s.Release.Digest == digest {
		return s.Release
	}
	if s.Cache != nil {
		return s.Cache.Find(digest)
	}
	return nil
}
func (s Server) origin(game, digest string) string {
	if s.Framed || game == sessions.Game || s.Cache == nil {
		return s.Game
	}
	return "http://" + platform.Host(digest)
}
func (s Server) allowedOrigin(origin string) bool {
	return s.Game == origin || !s.Framed && s.Cache != nil && s.Cache.Origin(origin)
}
func (s Server) games(ctx context.Context, op string) ([]any, error) {
	rows, err := s.Store.DB.Query(ctx, `SELECT game,digest,currency FROM assignments a JOIN operators o ON a.operator=o.id WHERE a.operator=$1 AND a.enabled AND o.enabled ORDER BY game`, op)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []any{}
	for rows.Next() {
		var game, digest, currency string
		if err = rows.Scan(&game, &digest, &currency); err != nil {
			return nil, err
		}
		v := s.version(digest)
		if v == nil {
			continue
		}
		item := map[string]any{"game_id": game, "modes": v.Names, "currencies": []string{currency}, "devices": []string{"mobile", "desktop", "tablet"}, "demo": true}
		if game == sessions.Game {
			item["thumbnail"] = s.Game + "/orchard.svg"
		} else {
			item["thumbnail"] = s.origin(game, digest) + "/thumbnail.svg"
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
