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
