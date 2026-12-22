package platform

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func sample(t *testing.T) Package {
	p := Package{Game: "prism", Files: map[string][]byte{}}
	dir := "../../examples/prism/"
	items, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		b, err := os.ReadFile(dir + item.Name())
		if err != nil {
			t.Fatal(err)
		}
		p.Files[item.Name()] = b
	}
	return p
}
func TestRestrictedFiles(t *testing.T) {
	for _, name := range []string{"../index.js", "hidden/file.js", "/file.js", "x\\f.js", "sdk.js", "server.go", "a.sh", "bad.html", "INDEX.HTML", "index.js\x00.png"} {
		p := sample(t)
		p.Files[name] = []byte("alert(1)")
		b, _ := json.Marshal(p)
		if inspect(b).Problem == "" {
			t.Fatal(name)
		}
	}
	p := sample(t)
	p.Files["game.js"] = make([]byte, 3<<20+1)
	raw, _ := json.Marshal(p)
	if inspect(raw).Problem == "" {
		t.Fatal("oversized file accepted")
	}
}
func TestWarmIntegrity(t *testing.T) {
	p := sample(t)
	data, _ := json.Marshal(p)
	digest := Digest(data)
	result := inspect(data)
	if result.Problem != "" || result.Modes[0]["rtp"] != "0.95000000" {
		t.Fatal(result.Problem)
	}
	c := new(Cache)
	if !c.warm(digest, data) {
		t.Fatal("warm")
	}
	before := c.Find(digest)
	if c.warm(digest, []byte("damaged")) || c.Find(digest) != before {
		t.Fatal("lost prior release")
	}
	for _, path := range []string{"/pulse.csv", "/index.json", "/pulse.jsonl", "/../../game.js"} {
		req := httptest.NewRequest("GET", "http://"+Host(digest)+path, nil)
		w := httptest.NewRecorder()
		c.ServeHTTP(w, req)
		if w.Code != 404 {
			t.Fatal(path)
		}
	}
	p.Files["pulse.csv"] = []byte("1,55,0\nwrong\n")
	raw, _ := json.Marshal(p)
	if !strings.Contains(inspect(raw).Problem, "row 2") {
		t.Fatal("missing row")
	}
}
