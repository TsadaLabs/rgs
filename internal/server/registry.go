package server

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/igsp"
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

func (s Server) games(ctx context.Context, tx pgx.Tx, op string) ([]igsp.Game, error) {
	rows, err := tx.Query(ctx, `SELECT a.game,a.digest,a.currency,a.countries,a.min_units,a.max_units,
 coalesce(sg.studio,'orchard'),coalesce(nullif(p.title,''),a.game),lower(coalesce(p.category,'Slots')),
 coalesce(octet_length(p.cover)>0,false) AND EXISTS (SELECT FROM assignments l JOIN operators lo ON lo.id=l.operator WHERE l.operator='local' AND l.digest=a.digest AND l.enabled AND lo.enabled)
 FROM assignments a JOIN operators o ON a.operator=o.id
 LEFT JOIN studio_games sg ON sg.game=a.game
 LEFT JOIN packages p ON p.digest=a.digest AND p.game=a.game
 WHERE a.operator=$1 AND a.enabled AND o.enabled ORDER BY a.game`, op)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []igsp.Game{}
	for rows.Next() {
		var item igsp.Game
		var digest, currency, category string
		var allowed []string
		var minUnits, maxUnits int64
		var covered bool
		if err = rows.Scan(&item.ID, &digest, &currency, &allowed, &minUnits, &maxUnits, &item.ProviderID, &item.Name, &category, &covered); err != nil {
			return nil, err
		}
		v := s.version(digest)
		if v == nil {
			return nil, errors.New("assigned catalog release unavailable")
		}
		base := s.origin(item.ID, digest) + "/"
		if s.Framed && item.ID != sessions.Game {
			base += "r/" + digest + "/"
		}
		terms, err := igsp.Terms(v, minUnits, maxUnits, base)
		if err != nil {
			return nil, err
		}
		if terms == nil {
			continue
		}
		item.GameTerms = *terms
		item.Currencies = []string{currency}
		item.Categories = []string{category}
		item.Devices = []string{"desktop", "mobile", "tablet"}
		item.RestrictedCountries = igsp.RestrictedCountries(allowed)
		item.HasDemo = true
		item.Status = "active"
		if item.ID == sessions.Game {
			item.Name = "Orchard"
			item.Thumbnail = s.Game + "/orchard.svg"
		} else if covered {
			// The sandbox cover handler only serves the local operator's catalog.
			item.Thumbnail = strings.TrimSuffix(s.API, "/") + "/covers/" + digest
		} else {
			item.Thumbnail = base + "thumbnail.svg"
			for _, shape := range []string{"square", "portrait", "landscape"} {
				if image := item.Images[shape]; image != "" {
					item.Thumbnail = image
					break
				}
			}
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
