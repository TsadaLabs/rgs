// Package catalog validates an entire release before exposing any of its modes.
package catalog

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"

	selection "github.com/TsadaLabs/rgs/internal/math"
	"github.com/TsadaLabs/rgs/internal/money"
)

const maxFile = 32 << 20
const maxExpanded = 64 << 20
const maxRecords = 1_000_000

var modeName = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,32}$`)

type Table struct{ Weights, Events string }

type Definition struct {
	Extra    *Table `json:"extra,omitempty"`
	Name     string
	Cost     json.Number
	Weights  string
	Events   string
	EndRound string
}

type Mode struct {
	Definition
	Index            selection.Index
	RTP              *big.Rat
	Winning, Maximum uint64
}

type Release struct {
	Lobby
	Digest string
	Modes  map[string]*Mode
	Names  []string
	Levels []int64
}

// Load accepts a trusted filesystem root. Only regular, single-component files
// in that root are permitted. For disk imports pass an os.Root-backed FS.
func Load(root fs.FS, levels []int64) (*Release, error) {
	if len(levels) == 0 || len(levels) > 64 {
		return nil, errors.New("invalid bet levels")
	}
	for i, n := range levels {
		if n <= 0 || i > 0 && n <= levels[i-1] {
			return nil, errors.New("invalid bet order")
		}
	}
	files, err := fs.ReadDir(root, ".")
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, f := range files {
		if f.Type().IsRegular() {
			allowed[f.Name()] = true
		}
	}
	if !allowed["index.json"] {
		return nil, errors.New("missing manifest")
	}
	f, err := root.Open("index.json")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil || len(raw) > 65536 {
		return nil, errors.New("invalid manifest size")
	}
	var manifest struct {
		Modes []Definition
		Lobby
	}
	if err = json.Unmarshal(raw, &manifest); err != nil || !manifest.Lobby.valid() || len(manifest.Modes) == 0 || len(manifest.Modes) > 20 {
		return nil, errors.New("invalid manifest")
	}
	release := &Release{Lobby: manifest.Lobby, Levels: append([]int64(nil), levels...), Modes: map[string]*Mode{}}
	hash := sha256.New()
	fmt.Fprintf(hash, "%x:%v", sha256.Sum256(raw), levels)
	seen := map[string]bool{}
	budget := int64(maxExpanded)
	rows := maxRecords
	for _, d := range manifest.Modes {
		lower := strings.ToLower(d.Name)
		if !modeName.MatchString(d.Name) || seen[lower] {
			return nil, errors.New("invalid or duplicate mode")
		}
		seen[lower] = true
		// Older importers must reject this mode instead of dropping a payment.
		if (d.Extra != nil) != (d.EndRound == "always+extra") {
			return nil, errors.New("extra table requires always+extra")
		}
		switch d.EndRound {
		case "always+extra":
			d.EndRound = "always"
		case "":
			d.EndRound = "no_change"
		case "always", "never", "no_change":
		default:
			return nil, errors.New("invalid closure policy")
		}
		valid := func(d Table) bool {
			return allowed[d.Weights] && allowed[d.Events] && strings.HasSuffix(d.Weights, ".csv") && (strings.HasSuffix(d.Events, ".jsonl") || strings.HasSuffix(d.Events, ".jsonl.zst") || strings.HasSuffix(d.Events, ".jsonl.zstd"))
		}
		if !valid(Table{d.Weights, d.Events}) || (d.Extra != nil && !valid(*d.Extra)) {
			return nil, errors.New("invalid package path")
		}
		mode := &Mode{Definition: d}
		if err := mode.load(root, levels, hash, &budget, &rows); err != nil {
			return nil, fmt.Errorf("%s: %w", d.Name, err)
		}
		if d.Extra != nil {
			extra := Mode{Definition: Definition{Cost: d.Cost, Weights: d.Extra.Weights, Events: d.Extra.Events}}
			if err := extra.load(root, levels, hash, &budget, &rows); err != nil {
				return nil, fmt.Errorf("%s extra: %w", d.Name, err)
			}
			product, err := selection.Product(mode.Index, extra.Index)
			if err != nil {
				return nil, err
			}
			// Individual payments are already exact multiples of the currency quantum.
			// Their sum must still fit the wallet at every permitted stake.
			maximum := mode.Maximum + extra.Maximum
			for _, level := range levels {
				if _, _, err := money.Calculate(level, d.Cost.String(), maximum, 2); err != nil || maximum < mode.Maximum {
					return nil, errors.New("unrepresentable combined payout")
				}
			}
			losses := (mode.Index.Total() - mode.Winning) * (extra.Index.Total() - extra.Winning)
			mode.Index = product
			mode.Maximum = maximum
			mode.Winning = product.Total() - losses
			mode.RTP.Add(mode.RTP, extra.RTP)
		}
		release.Modes[d.Name] = mode
		release.Names = append(release.Names, d.Name)
	}
	release.Digest = fmt.Sprintf("%x", hash.Sum(nil))
	return release, nil
}

func (m *Mode) load(root fs.FS, levels []int64, digest io.Writer, budget *int64, rows *int) error {
	weights, err := root.Open(m.Weights)
	if err != nil {
		return err
	}
	defer weights.Close()
	events, err := root.Open(m.Events)
	if err != nil {
		return err
	}
	defer events.Close()
	for _, f := range []fs.File{weights, events} {
		stat, err := f.Stat()
		if err != nil || !stat.Mode().IsRegular() || stat.Size() > maxFile {
			return errors.New("invalid package file")
		}
	}
	wh, eh := sha256.New(), sha256.New()
	w := bufio.NewScanner(io.TeeReader(weights, wh))
	w.Buffer(make([]byte, 128), 128)
	var stream io.Reader = io.TeeReader(events, eh)
	if !strings.HasSuffix(m.Events, ".jsonl") {
		decoder, err := zstd.NewReader(stream, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxMemory(maxExpanded))
		if err != nil {
			return err
		}
		defer decoder.Close()
		stream = decoder
	}
	limited := io.LimitedReader{R: stream, N: *budget + 1}
	e := bufio.NewScanner(&limited)
	e.Buffer(make([]byte, 4096), (1<<20)+2)
	expected := new(big.Int)
	validated := map[uint64]bool{}
	line := 0
	for e.Scan() {
		raw := e.Bytes()
		if len(raw) == 0 {
			continue
		}
		line++
		*rows--
		if *rows < 0 || len(raw) > 1<<20 || !w.Scan() {
			return fmt.Errorf("invalid row count or size at %d", line)
		}
		parts := strings.Split(w.Text(), ",")
		if len(parts) != 3 {
			return fmt.Errorf("invalid CSV row %d", line)
		}
		var nums [3]uint64
		for i, s := range parts {
			nums[i], err = strconv.ParseUint(s, 10, 64)
			if err != nil {
				return fmt.Errorf("bad integer at %d", line)
			}
		}
		weight, payout := nums[1], nums[2]
		var row struct {
			ID               *uint64
			Events           json.RawMessage
			PayoutMultiplier *uint64
		}
		if json.Unmarshal(raw, &row) != nil || row.ID == nil || row.PayoutMultiplier == nil || *row.PayoutMultiplier != payout || !bytes.HasPrefix(row.Events, []byte("[")) {
			return fmt.Errorf("mismatched record at %d", line)
		}
		var list []map[string]json.RawMessage
		if json.Unmarshal(row.Events, &list) != nil {
			return fmt.Errorf("invalid events at %d", line)
		}
		for _, item := range list {
			if item == nil {
				return fmt.Errorf("null event at %d", line)
			}
		}
		if !validated[payout] {
			for _, base := range levels {
				if _, _, err := money.Calculate(base, m.Cost.String(), payout, 2); err != nil {
					return fmt.Errorf("unrepresentable level %d at %d", base, line)
				}
			}
			validated[payout] = true
		}
		if err = m.Index.Add(weight, payout, row.Events); err != nil {
			return err
		}
		if weight > 0 && payout > 0 {
			m.Winning += weight
			m.Maximum = max(m.Maximum, payout)
		}
		expected.Add(expected, new(big.Int).Mul(new(big.Int).SetUint64(weight), new(big.Int).SetUint64(payout)))
	}
	if w.Scan() || w.Err() != nil || e.Err() != nil || limited.N <= 0 || expected.Sign() == 0 {
		return errors.New("invalid distribution or incomplete stream")
	}
	*budget = limited.N - 1
	cost, _ := new(big.Rat).SetString(m.Cost.String())
	m.RTP = new(big.Rat).SetFrac(expected, new(big.Int).SetUint64(m.Index.Total()))
	m.RTP.Quo(m.RTP, big.NewRat(100, 1)).Quo(m.RTP, cost)
	digest.Write(wh.Sum(nil))
	digest.Write(eh.Sum(nil))
	return nil
}
