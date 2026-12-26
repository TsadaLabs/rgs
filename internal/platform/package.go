// Package platform implements the local studio publishing pipeline.
package platform

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"syscall"
	"testing/fstest"
	"time"

	"github.com/TsadaLabs/rgs/internal/catalog"
	"github.com/TsadaLabs/rgs/internal/money"
	"github.com/jackc/pgx/v5/pgxpool"
)

const MaxBody = 8 << 20

var ID = regexp.MustCompile("^[a-z][a-z0-9-]{1,39}$")
var filename = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,89}$")

type Package struct {
	Assets      map[string]Asset  `json:"assets,omitempty"`
	Title       string            `json:"title,omitempty"`
	Category    string            `json:"category,omitempty"`
	CoverDigest string            `json:"coverDigest,omitempty"`
	Game        string            `json:"game"`
	Files       map[string][]byte `json:"files"`
}
type Result struct {
	Problem string           `json:"problem,omitempty"`
	Modes   []map[string]any `json:"modes,omitempty"`
	Preview json.RawMessage  `json:"preview,omitempty"`
}

func ValidName(name string) bool {
	return filename.MatchString(name) && !strings.Contains(name, "..") && !strings.EqualFold(name, "sdk.js")
}
func Digest(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }
func (p Package) Load(raw []byte) (*catalog.Release, error) {
	if !ID.MatchString(p.Game) || len(raw) > MaxBody || len(p.Files) > 40 || len(p.Files["index.html"]) == 0 {
		return nil, errors.New("invalid game, size or missing index.html")
	}
	math := fstest.MapFS{}
	seen := map[string]bool{}
	if len(p.Assets)+len(p.Files) > MaxEntries {
		return nil, missingAsset
	}
	var total int64
	for name, a := range p.Assets {
		lower := strings.ToLower(name)
		if seen[lower] || !ValidAsset(name) || !assetHash.MatchString(a.Hash) || a.Size <= 0 || a.Size > MaxAsset {
			return nil, missingAsset
		}
		seen[lower] = true
		total += a.Size
	}
	for name, data := range p.Files {
		total += int64(len(data))
		if total > MaxArchive {
			return nil, missingAsset
		}
		lower := strings.ToLower(name)
		if !ValidName(name) || seen[lower] || len(data) > 3<<20 {
			return nil, errors.New("unsafe path, duplicate or oversized file")
		}
		seen[lower] = true
		switch path.Ext(name) {
		case ".js", ".css", ".png", ".jpg", ".webp":
		case ".html":
			if name != "index.html" {
				return nil, errors.New("only index.html is allowed")
			}
		case ".csv", ".json", ".jsonl", ".zstd", ".zst":
			math[name] = &fstest.MapFile{Data: data}
		default:
			return nil, errors.New("unsupported file type")
		}
	}
	r, err := catalog.Load(math, []int64{1000000, 2000000, 5000000, 10000000})
	if err != nil {
		return nil, err
	}
	for _, name := range r.Images {
		_, asset := p.Assets[name]
		if !strings.HasPrefix(mediaTypes[path.Ext(name)], "image/") ||
			!(asset && ValidAsset(name) || len(p.Files[name]) > 0) {
			return nil, errors.New("lobby image must be a packaged public image")
		}
	}
	r.Digest = Digest(raw)
	return r, nil
}

func inspect(raw []byte) Result {
	var p Package
	if json.Unmarshal(raw, &p) != nil {
		return Result{Problem: "invalid package"}
	}
	r, err := p.Load(raw)
	if err != nil {
		return Result{Problem: err.Error()}
	}
	var out Result
	for _, name := range r.Names {
		m := r.Modes[name]
		rate := new(big.Rat).SetFrac(new(big.Int).SetUint64(m.Winning), new(big.Int).SetUint64(m.Index.Total()))
		caps := map[string]int64{}
		for _, level := range r.Levels {
			_, win, err := money.Calculate(level, m.Cost.String(), m.Maximum, 2)
			if err != nil {
				return Result{Problem: "invalid payout"}
			}
			caps[fmt.Sprint(level)] = win
		}
		out.Modes = append(out.Modes, map[string]any{"name": name, "rtp": m.RTP.FloatString(8), "hit": rate.FloatString(8), "max": m.Maximum, "payouts": caps, "cost": m.Cost})
		if out.Preview == nil {
			_, event, _ := m.Index.At(0)
			if len(event) < 16384 {
				out.Preview = event
			}
		}
	}
	return out
}

// Inspect runs in a short-lived child with no environment credentials. Uploads
// remain in memory. HTML, scripts and images are never executed by this process.
func Inspect() error {
	if err := limitMemory(); err != nil {
		return err
	}
	if err := syscall.Setrlimit(syscall.RLIMIT_CPU, &syscall.Rlimit{Cur: 4, Max: 5}); err != nil {
		return err
	}
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, MaxBody+1))
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(inspect(raw))
}
func check(ctx context.Context, data []byte) Result {
	ctx, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		return Result{Problem: "validator unavailable"}
	}
	cmd := exec.CommandContext(ctx, exe, "inspect")
	cmd.Env = []string{"GOMEMLIMIT=192MiB", "GOMAXPROCS=1"}
	cmd.Stdin = bytes.NewReader(data)
	var result Result
	b, err := cmd.Output()
	if err != nil || len(b) > 131072 || json.Unmarshal(b, &result) != nil {
		return Result{Problem: "validation failed or resource limit reached"}
	}
	return result
}
func Validate(ctx context.Context, db *pgxpool.Pool) {
	for ctx.Err() == nil {
		var hash string
		var data []byte
		var lease time.Time
		err := db.QueryRow(ctx, `UPDATE packages SET status='checking',lease=now()+interval '20 seconds'
 WHERE digest=(SELECT digest FROM packages WHERE status='queued' OR (status='checking' AND lease<now())
 ORDER BY created_at LIMIT 1 FOR UPDATE SKIP LOCKED) RETURNING digest,content,lease`).Scan(&hash, &data, &lease)
		if err != nil {
			time.Sleep(350 * time.Millisecond)
			continue
		}
		report := check(ctx, data)
		status := "verified"
		if report.Problem != "" {
			status = "invalid"
		}
		db.Exec(ctx, `UPDATE packages SET status=$2,report=$3,problem=$4,lease=NULL WHERE digest=$1 AND lease=$5`, hash, status, report, report.Problem, lease)
	}
}
