package admin

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/TsadaLabs/rgs/internal/journal"
	"github.com/TsadaLabs/rgs/internal/platform"
	"github.com/TsadaLabs/rgs/internal/sessions"
	"github.com/jackc/pgx/v5"
)

type change struct {
	media                                                                           map[string]*zip.File
	Category                                                                        string
	Archive, Cover                                                                  []byte
	Operators                                                                       []string
	ReplacePolicy                                                                   bool
	Studio, Title, Member, Game, Digest, Operator, Endpoint, Currency, Player, Kind string
	Countries                                                                       []string
	Min, Max                                                                        int64
	Files                                                                           map[string][]byte
}

var roles = map[string]string{
	"studio": "admin", "join": "admin", "remove": "admin", "upload": "studio", "approve": "publisher",
	"create": "admin", "rotate": "admin", "policy": "admin", "activate": "publisher", "pause": "publisher", "rollback": "publisher",
	"ticket": "admin operator",
}
var country = regexp.MustCompile("^[A-Z]{2}$")
var playerName = regexp.MustCompile("^[a-zA-Z0-9_-]{1,60}$")
var denied = errors.New("access denied")
var invalid = errors.New("invalid request")

func (s *Server) panel(w http.ResponseWriter, r *http.Request) {
	login, ok := s.sessions.get(key(r, "console"), false)
	if !ok {
		w.WriteHeader(401)
		return
	}
	u := login.user
	action := r.PathValue("action")
	if u.Role != "owner" && (!strings.Contains(" admin publisher studio operator ", " "+u.Role+" ") ||
		action != "" && !strings.Contains(" "+roles[action]+" ", " "+u.Role+" ")) {
		s.audit(r, u, "panel", "", "access denied")
		w.WriteHeader(403)
		return
	}
	// The single-owner shortcuts exist only on the sandbox console.
	if action == "sandbox-approve" || action == "trial" || action == "publish" {
		if u.Role != "owner" || u.Actor != "owner" {
			w.WriteHeader(403)
			return
		}
	}
	ctx := r.Context()
	if r.Method == "GET" {
		var raw json.RawMessage
		scope := u.Role
		if scope == "owner" {
			scope = "admin"
		}
		if s.Engine.DB.QueryRow(ctx, overview, u.Actor, scope, u.Operator, login.studio).Scan(&raw) != nil {
			w.WriteHeader(503)
			return
		}
		write(w, raw)
		return
	}
	var c change
	if action == "upload" && strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data;") {
		cleanup, err := c.multipart(r)
		if cleanup != nil {
			defer cleanup()
		}
		if err != nil {
			w.WriteHeader(400)
			return
		}
	} else {
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if dec.Decode(&c) != nil {
			w.WriteHeader(400)
			return
		}
	}
	if action == "upload" && c.prepare() != nil {
		w.WriteHeader(400)
		return
	}
	tx, err := s.Engine.DB.Begin(ctx)
	if err != nil {
		w.WriteHeader(503)
		return
	}
	defer tx.Rollback(context.Background())
	result, err := apply(ctx, tx, u, login.studio, action, c)
	if err != nil {
		tx.Rollback(ctx)
		s.audit(r, u, action, "", "denied or invalid")
		if errors.Is(err, denied) {
			w.WriteHeader(403)
		} else {
			w.WriteHeader(409)
		}
		return
	}
	if upload, ok := result.(map[string]string); action == "upload" && ok {
		c.Digest = upload["digest"]
	}
	target := strings.Join([]string{c.Studio, c.Game, c.Digest, c.Member}, " ")
	if journal.Audit(ctx, tx, u.Actor, c.Operator, action, target, "sandbox configuration") != nil || tx.Commit(ctx) != nil {
		w.WriteHeader(503)
		return
	}
	write(w, result)
}

func apply(ctx context.Context, tx pgx.Tx, u identity, studio, action string, c change) (any, error) {
	one := func(q string, args ...any) error {
		tag, err := tx.Exec(ctx, q, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return invalid
		}
		return nil
	}
	id := platform.ID.MatchString
	if len(c.Operator) > 40 || len(c.Member) > 40 || len(c.Studio) > 40 || len(c.Game) > 40 || len(c.Digest) > 64 {
		return nil, invalid
	}
	switch action {
	case "studio":
		if !id(c.Studio) || len(strings.TrimSpace(c.Title)) < 2 || len(c.Title) > 80 {
			return nil, invalid
		}
		return nil, one("INSERT INTO studios VALUES($1,$2)", c.Studio, c.Title)
	case "join", "remove":
		if users[c.Member].Role != "studio" {
			return nil, invalid
		}
		if action == "join" {
			return nil, one("INSERT INTO members VALUES($1,$2)", c.Studio, c.Member)
		}
		return nil, one("DELETE FROM members WHERE studio=$1 AND actor=$2", c.Studio, c.Member)
	case "upload":
		if !id(c.Game) || c.Game == sessions.Game {
			return nil, invalid
		}
		var allowed bool
		if studio != "" && c.Studio != studio {
			return nil, denied
		}
		if studio == "" && u.Role != "owner" && tx.QueryRow(ctx, "SELECT true FROM members WHERE studio=$1 AND actor=$2 FOR SHARE", c.Studio, u.Actor).Scan(&allowed) != nil {
			return nil, denied
		}
		if _, err := tx.Exec(ctx, "INSERT INTO games VALUES($1) ON CONFLICT DO NOTHING", c.Game); err != nil {
			return nil, err
		}
		if err := one(`INSERT INTO studio_games VALUES($1,$2) ON CONFLICT(game) DO UPDATE SET studio=excluded.studio WHERE studio_games.studio=$2`, c.Game, c.Studio); err != nil {
			return nil, denied
		}
		assets, err := c.saveMedia()
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(platform.Package{Assets: assets, Game: c.Game, Files: c.Files, Title: c.Title, Category: c.Category, CoverDigest: platform.Digest(c.Cover)})
		if err != nil || len(raw) > platform.MaxBody {
			return nil, invalid
		}
		digest := platform.Digest(raw)
		return map[string]string{"digest": digest}, one("INSERT INTO packages(digest,game,uploader,content,title,category,cover) VALUES($1,$2,$3,$4,$5,$6,$7)", digest, c.Game, u.Actor, raw, c.Title, c.Category, c.Cover)
	case "sandbox-approve":
		return nil, one(`WITH approved AS (UPDATE packages SET status='approved',sandbox_approved_by=$2 WHERE digest=$1 AND status='verified' AND uploader=$2 AND $2='owner' RETURNING game,digest)
 INSERT INTO releases(game,digest) SELECT * FROM approved`, c.Digest, u.Actor)
	case "trial":
		return trial(ctx, tx, c)
	case "publish":
		return publish(ctx, tx, u, c)
	case "approve":
		return nil, one(`WITH approved AS (UPDATE packages SET status='approved',approver=$2 WHERE digest=$1 AND status='verified' AND uploader<>$2 RETURNING game,digest)
 INSERT INTO releases(game,digest) SELECT * FROM approved`, c.Digest, u.Actor)
	case "create":
		if !id(c.Operator) || c.Endpoint != "https://simulator.invalid/v1/wallet" {
			return nil, invalid
		}
		return nil, one(`WITH new_op AS (INSERT INTO operators(id) VALUES($1) RETURNING id)
 INSERT INTO sandbox_wallets(operator,endpoint) SELECT id,$2 FROM new_op`, c.Operator, c.Endpoint)
	case "rotate":
		return nil, one("UPDATE sandbox_wallets SET generation=generation+1 WHERE operator=$1 AND generation=ready", c.Operator)
	case "policy":
		if c.Currency != "USD" && c.Currency != "EUR" || len(c.Countries) == 0 || len(c.Countries) > 40 || c.Min < 1 || c.Max < c.Min || c.Max > 9007199254740991 {
			return nil, invalid
		}
		for _, co := range c.Countries {
			if !country.MatchString(co) {
				return nil, invalid
			}
		}
		return nil, one(`INSERT INTO assignments(operator,game,digest,currency,countries,enabled,min_units,max_units)
 SELECT $1,$2,$3,$4,$5,false,$6,$7 FROM releases v JOIN sandbox_wallets w ON w.operator=$1
 WHERE v.game=$2 AND v.digest=$3 AND (v.game='demo-orchard' OR EXISTS(SELECT FROM packages p WHERE p.digest=v.digest AND p.warm))
 ON CONFLICT(operator,game) DO UPDATE SET currency=$4,countries=$5,min_units=$6,max_units=$7`, c.Operator, c.Game, c.Digest, c.Currency, c.Countries, c.Min, c.Max)
	case "pause":
		return nil, one("UPDATE assignments SET enabled=false WHERE operator=$1 AND game=$2 AND EXISTS(SELECT FROM sandbox_wallets WHERE operator=$1)", c.Operator, c.Game)
	case "activate", "rollback":
		return nil, one(`UPDATE assignments a SET enabled=true,digest=v.digest,previous=CASE WHEN a.digest<>v.digest THEN a.digest ELSE a.previous END
 FROM releases v WHERE a.operator=$1 AND a.game=$2 AND v.game=a.game AND EXISTS(SELECT FROM sandbox_wallets w WHERE w.operator=a.operator)
 AND v.digest=CASE WHEN $4 THEN a.previous ELSE $3 END AND (v.game='demo-orchard' OR EXISTS(SELECT FROM packages p WHERE p.digest=v.digest AND p.status='approved' AND p.warm))`, c.Operator, c.Game, c.Digest, action == "rollback")
	case "ticket":
		if !id(c.Operator) || u.Role == "operator" && u.Operator != c.Operator {
			return nil, denied
		}
		if !playerName.MatchString(c.Player) || (c.Kind != "demo" && c.Kind != "wallet" && c.Kind != "validate") {
			return nil, invalid
		}
		return ticket(ctx, tx, c.Operator, c.Game, c.Player, c.Kind)
	}
	return nil, invalid
}

func ticket(ctx context.Context, tx pgx.Tx, op, game, player, kind string) (any, error) {
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	tag, err := tx.Exec(ctx, `WITH gc AS (DELETE FROM invitations WHERE expires<=now())
 INSERT INTO invitations(hash,operator,game,player,kind) SELECT $1,$2,$3,$4,$5 FROM assignments a
 LEFT JOIN sandbox_wallets w ON w.operator=a.operator WHERE a.operator=$2 AND game=$3 AND enabled
 AND (w.ready=w.generation OR ($5='demo' AND a.operator='@preview:'||a.digest))`, hash[:], op, game, player, kind)
	if err != nil || tag.RowsAffected() != 1 {
		return nil, invalid
	}
	return map[string]string{"ticket": token}, nil
}

const overview = `SELECT jsonb_build_object(
'games',coalesce((SELECT jsonb_agg(x) FROM (SELECT g.id,sg.studio,
 (SELECT count(*) FROM releases r WHERE r.game=g.id) AS versions,
 (SELECT count(*) FROM assignments a JOIN sandbox_wallets USING(operator) WHERE a.game=g.id AND a.enabled) AS active
 FROM games g LEFT JOIN studio_games sg ON sg.game=g.id WHERE $2='admin' ORDER BY g.id)x),'[]'),
'studios',coalesce((SELECT jsonb_agg(x) FROM (SELECT id,title,ARRAY(SELECT actor FROM members WHERE studio=id) AS members FROM studios
 WHERE $2='admin' OR ($2='studio' AND (id=$4 OR ($4='' AND EXISTS(SELECT FROM members WHERE studio=id AND actor=$1)))) ORDER BY id)x),'[]'),
'packages',coalesce((SELECT jsonb_agg(x) FROM (SELECT p.game,digest,studio,uploader,status,warm,problem,report,approver,sandbox_approved_by,p.title,p.category,coalesce(octet_length(p.cover)>0,false) AS covered,
 lag(report) OVER(PARTITION BY game ORDER BY created_at) AS prior FROM packages p JOIN studio_games USING(game)
 WHERE $2 IN ('admin','publisher') OR ($2='studio' AND (studio_games.studio=$4 OR ($4='' AND EXISTS (SELECT FROM members m WHERE m.studio=studio_games.studio AND actor=$1)))) ORDER BY created_at DESC LIMIT 100)x),'[]'),
'wallets',coalesce((SELECT jsonb_agg(x) FROM (SELECT operator,endpoint,environment,generation,ready FROM sandbox_wallets
 WHERE $2 IN ('admin','publisher') OR ($2='operator' AND operator=$3) ORDER BY operator)x),'[]'),
'assignments',coalesce((SELECT jsonb_agg(x) FROM (SELECT a.* FROM assignments a JOIN sandbox_wallets USING(operator) WHERE $2 IN ('admin','publisher') OR ($2='operator' AND operator=$3) ORDER BY operator,game)x),'[]'),
'releases',coalesce((SELECT jsonb_agg(x) FROM (SELECT game,digest FROM releases v WHERE $2 IN ('admin','publisher') AND (game='demo-orchard' OR EXISTS(SELECT FROM packages p WHERE p.digest=v.digest AND warm)) ORDER BY game,digest)x),'[]'),
'daily',coalesce((SELECT jsonb_agg(x) FROM (SELECT d.*,turnover-paid ggr,round(100.0*paid/nullif(turnover,0),4) rtp FROM daily d JOIN sandbox_wallets USING(operator)
 WHERE $2='admin' OR ($2='operator' AND operator=$3) ORDER BY day DESC LIMIT 300)x),'[]'),
'monitor',coalesce((SELECT jsonb_agg(x) FROM (SELECT w.operator,
 (SELECT count(*) FROM wallet_operations o JOIN rounds r ON o.round_id=r.id WHERE r.operator=w.operator AND o.status='pending') AS pending,
 (SELECT coalesce(max(extract(epoch FROM now()-o.created_at))::int,0) FROM wallet_operations o JOIN rounds r ON o.round_id=r.id WHERE r.operator=w.operator AND o.status='pending') AS oldest,
 percentile_cont(0.95) WITHIN GROUP (ORDER BY a.ms) AS p95,percentile_cont(0.99) WITHIN GROUP (ORDER BY a.ms) AS p99,
 count(*) FILTER(WHERE a.result IN ('blocked','unknown','expired')) AS errors
 FROM sandbox_wallets w LEFT JOIN (SELECT r.operator,a.result,1000*extract(epoch FROM a.finished_at-a.started_at) ms FROM delivery_attempts a JOIN wallet_operations o ON o.id=a.operation JOIN rounds r ON r.id=o.round_id WHERE NOT r.demo AND a.started_at>now()-interval '1 hour') a ON a.operator=w.operator
 WHERE $2='admin' OR ($2='operator' AND w.operator=$3) GROUP BY w.operator)x),'[]'))`
