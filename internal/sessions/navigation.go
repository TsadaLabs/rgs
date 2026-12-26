package sessions

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

var ErrNavigation = errors.New("unregistered player destination")
var httpsOrigin = regexp.MustCompile(`^https://[a-z0-9][a-z0-9.-]*(:[0-9]{1,5})?$`)

func validLobby(raw string, allowed []string) bool {
	u, err := url.Parse(raw)
	return err == nil && len(raw) <= 2048 && u.User == nil && u.Scheme == "https" &&
		httpsOrigin.MatchString("https://"+u.Host) && !strings.Contains(raw, "\\") && slices.Contains(allowed, raw)
}

// Only signed operator sessions may select a registered destination. The
// embedded parent is a server setting, never an address from the launch URL.
func (s Store) SetNavigation(ctx context.Context, operator string, framed bool, in *Launch) error {
	var urls []string
	var origin string
	if err := s.DB.QueryRow(ctx, "SELECT lobby_urls,embed_origin FROM operators WHERE id=$1 AND enabled", operator).Scan(&urls, &origin); err != nil {
		return err
	}
	if in.LobbyURL != "" && (!framed || !validLobby(in.LobbyURL, urls)) {
		return ErrNavigation
	}
	if framed && origin != "" {
		if !httpsOrigin.MatchString(origin) {
			return ErrNavigation
		}
		in.EmbedOrigin = origin
	}
	return nil
}

// The outer player authenticates with its one-time launch's session token.
// The child only needs a non-secret reference to select its ancestor policy.
type Navigation struct {
	LobbyURL, Parent, Ref string
}

func (s Store) PlayerNavigation(ctx context.Context, digest, token, ref string) (Navigation, error) {
	var nav Navigation
	if token == "" && ref == "" {
		return nav, nil
	}
	var err error
	if token != "" {
		hash := sha256.Sum256([]byte(token))
		var allowed []string
		err = s.DB.QueryRow(ctx, `SELECT s.lobby_url,o.lobby_urls,s.embed_origin,s.ref
 FROM game_sessions s JOIN operators o ON o.id=s.operator
 WHERE s.token_hash=$1 AND s.digest=$2 AND s.expires>now() AND o.enabled AND (s.embed_origin='' OR s.embed_origin=o.embed_origin)`, hash[:], digest).Scan(&nav.LobbyURL, &allowed, &nav.Parent, &nav.Ref)
		if nav.LobbyURL != "" && !validLobby(nav.LobbyURL, allowed) {
			nav.LobbyURL = ""
		}
	} else {
		err = s.DB.QueryRow(ctx, `SELECT s.embed_origin FROM game_sessions s JOIN operators o ON o.id=s.operator
 WHERE s.ref=$1 AND s.digest=$2 AND s.expires>now() AND o.enabled AND o.embed_origin=s.embed_origin AND s.token_hash IS NOT NULL`, ref, digest).Scan(&nav.Parent)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return Navigation{}, nil
	}
	if err != nil {
		return Navigation{}, err
	}
	if !httpsOrigin.MatchString(nav.Parent) {
		nav.Parent = ""
		nav.Ref = ""
	}
	return nav, nil
}
