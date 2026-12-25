package catalog

import (
	"io/fs"
	"math/big"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/klauspost/compress/zstd"

	"github.com/TsadaLabs/rgs/examples/orchard"
)

func TestPackage(t *testing.T) {
	levels := []int64{100000, 1000000}
	r, err := Load(orchard.Math(), levels)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Load(orchard.Math(), levels)
	if err != nil || r.Digest != again.Digest {
		t.Fatal("unstable digest")
	}
	for _, m := range r.Modes {
		if m.RTP.Cmp(big.NewRat(95, 100)) != 0 {
			t.Fatal(m.Name, m.RTP)
		}
	}
	files := fstest.MapFS{}
	dir, _ := fs.ReadDir(orchard.Math(), ".")
	for _, file := range dir {
		data, _ := fs.ReadFile(orchard.Math(), file.Name())
		files[file.Name()] = &fstest.MapFile{Data: data}
	}
	index := string(files["index.json"].Data)
	for _, tc := range []struct{ name, data string }{
		{"base.csv", "1,0,0\n"}, {"bonus.csv", "1,2,0\n2,1,1\n3,2,750\n4,2,1250"},
		{"base.csv", string(files["base.csv"].Data) + "5,1,1\n"},
		{"bonus.jsonl", "{}"}, {"index.json", strings.ReplaceAll(index, "base.csv", "../base.csv")},
		{"index.json", strings.ReplaceAll(index, "BONUS", "base")}, {"index.json", strings.ReplaceAll(index, "5", "0.1")},
	} {
		old := files[tc.name].Data
		files[tc.name].Data = []byte(tc.data)
		if bad, err := Load(files, levels); err == nil || bad != nil {
			t.Fatal(tc.name)
		}
		files[tc.name].Data = old
	}
	if _, err := Load(files, []int64{10000}); err == nil {
		t.Fatal("fractional cents accepted")
	}
	enc, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	compressed := enc.EncodeAll(files["base.jsonl"].Data, nil)
	files["base.jsonl.zst"] = &fstest.MapFile{Data: compressed}
	files["index.json"].Data = []byte(strings.ReplaceAll(index, "base.jsonl", "base.jsonl.zst"))
	if _, err := Load(files, levels); err != nil {
		t.Fatal(err)
	}
	files["base.jsonl.zst"].Data = compressed[:len(compressed)-1]
	if _, err := Load(files, levels); err == nil {
		t.Fatal("truncated zstd accepted")
	}
}

func TestIndependentExtra(t *testing.T) {
	files := fstest.MapFS{
		"index.json": {Data: []byte(`{"modes":[{"name":"MAIN","endRound":"always+extra","cost":1,"weights":"main.csv","events":"main.jsonl","extra":{"weights":"extra.csv","events":"extra.jsonl"}}]}`)},
		"main.csv":   {Data: []byte("1,1,0\n2,1,100")},
		"extra.csv":  {Data: []byte("1,2,0\n2,1,75")},
		"main.jsonl": {Data: []byte(`{"id":1,"events":[],"payoutMultiplier":0}
{"id":2,"events":[{"a":1}],"payoutMultiplier":100}`)},
		"extra.jsonl": {Data: []byte(`{"id":1,"events":[],"payoutMultiplier":0}
{"id":2,"events":[{"b":2}],"payoutMultiplier":75}`)},
	}
	levels := []int64{1000000}
	r, err := Load(files, levels)
	if err != nil {
		t.Fatal(err)
	}
	m := r.Modes["MAIN"]
	if m.EndRound != "always" || m.Maximum != 175 || m.Winning != 4 || m.Index.Total() != 6 || m.RTP.Cmp(big.NewRat(3, 4)) != 0 {
		t.Fatal(m)
	}
	payout, state, err := m.Index.At(3)
	if payout != 175 || string(state) != `[{"a":1},{"b":2}]` || err != nil {
		t.Fatal(payout, string(state), err)
	}
	original := files["index.json"].Data
	for _, manifest := range []string{
		strings.Replace(string(original), "always+extra", "always", 1),
		strings.Replace(string(original), "extra.csv", "../extra.csv", 1),
		strings.Replace(string(original), `"extra":`, `"missing":`, 1),
	} {
		files["index.json"].Data = []byte(manifest)
		if _, err := Load(files, levels); err == nil {
			t.Fatal("invalid extension accepted")
		}
	}
	files["index.json"].Data = original
	files["extra.csv"].Data = []byte("1,2,0\n2,1,74")
	if _, err := Load(files, levels); err == nil {
		t.Fatal("unchecked secondary payout")
	}
}
