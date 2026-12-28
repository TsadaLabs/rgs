package platform

import (
	"encoding/json"
	"github.com/TsadaLabs/rgs/internal/sessions"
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

func TestMediaRelease(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RGS_ASSET_DIR", dir)
	p := sample(t)
	const name = "assets/music/clip.mp3"
	for _, bad := range []string{"assets/../clip.mp3", "assets/.x.mp3", "assets//x.mp3", "assets/x.js", "assets/x.svg", "assets/x.csv", "assets/clip.mp3/../z.wav", "private/a.png"} {
		if ValidAsset(bad) {
			t.Fatal(bad)
		}
	}
	if _, err := PutAsset(strings.NewReader("abc"), 2); err == nil {
		t.Fatal("accepted excess data")
	}
	a, err := PutAsset(strings.NewReader("abc"), 3)
	if err != nil {
		t.Fatal(err)
	}
	p.Assets = map[string]Asset{name: a}
	data, _ := json.Marshal(p)
	digest := Digest(data)
	c := new(Cache)
	if !c.warm(digest, data) {
		t.Fatal("media warmup")
	}
	for _, framed := range []bool{false, true} {
		url := "http://" + Host(digest) + "/" + name
		if framed {
			url = "https://play.invalid/r/" + digest + "/" + name
		}
		r := httptest.NewRequest("GET", url, nil)
		r.Header.Set("Range", "bytes=1-2")
		w := httptest.NewRecorder()
		if framed {
			c.Frame(w, r, "https://api.invalid", "https://play.invalid", sessions.Navigation{})
		} else {
			c.ServeHTTP(w, r)
		}
		if w.Code != 206 || w.Body.String() != "bc" || w.Header().Get("Content-Type") != "audio/mpeg" || !strings.Contains(w.Header().Get("Cache-Control"), "immutable") {
			t.Fatal(w.Code, w.Header())
		}
	}
	if err := os.WriteFile(dir+"/"+a.Hash, []byte("def"), 0600); err != nil {
		t.Fatal(err)
	}
	if new(Cache).warm(digest, data) {
		t.Fatal("accepted changed media")
	}
	t.Setenv("RGS_ASSET_DIR", "")
	if new(Cache).warm(digest, data) {
		t.Fatal("accepted missing media")
	}
}

func TestLobbyMetadata(t *testing.T) {
	p := sample(t)
	var index map[string]any
	if err := json.Unmarshal(p.Files["index.json"], &index); err != nil {
		t.Fatal(err)
	}
	index["languages"] = []string{"en", "pt-BR"}
	index["release_date"] = "2026-12-25"
	index["has_bonus_buy"] = true
	index["has_freespins"] = true
	index["has_jackpot"] = false
	index["volatility"] = "high"
	index["max_win_multiplier"] = 25000
	index["tags"] = []string{"cats", "candy"}
	index["images"] = map[string]string{"portrait": "art.webp"}
	p.Files["art.webp"] = []byte("fixture")
	p.Files["index.json"], _ = json.Marshal(index)
	raw, _ := json.Marshal(p)
	r, err := p.Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	if r.Images["portrait"] != "art.webp" || r.HasJackpot == nil || *r.HasJackpot || r.MaxWinMultiplier.String() != "25000" || len(r.Languages) != 2 || len(r.Tags) != 2 {
		t.Fatal("missing game metadata")
	}
	for k, v := range map[string]any{
		"release_date": "2025-02-29", "languages": []string{"en", "EN"}, "images": map[string]string{"square": "index.json"},
		"volatility": "invalid", "max_win_multiplier": 0, "tags": []string{" "},
	} {
		old := index[k]
		index[k] = v
		p.Files["index.json"], _ = json.Marshal(index)
		raw, _ = json.Marshal(p)
		if _, err := p.Load(raw); err == nil {
			t.Fatal("accepted invalid", k)
		}
		index[k] = old
	}
}

func TestPlayerAncestors(t *testing.T) {
	const game = "https://play.invalid"
	const parent = "https://casino.invalid"
	const lobby = parent + "/games?category=slots&lang=en"
	c := new(Cache)
	c.versions.Store("game", loaded{Files: map[string][]byte{"index.html": []byte("<main>demo</main>")}})
	for _, tc := range []struct {
		name   string
		nav    sessions.Navigation
		policy string
	}{
		{"", sessions.Navigation{}, "'none'"},
		{"index.html", sessions.Navigation{}, game},
		{"", sessions.Navigation{Parent: parent, LobbyURL: lobby, Ref: "ref"}, parent},
		{"index.html", sessions.Navigation{Parent: parent}, game + " " + parent},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", game+"/r/game/"+tc.name+"?lobby_url=https://untrusted.invalid&sessionID=test-secret", nil)
		c.Frame(w, r, "https://api.invalid", game, tc.nav)
		body := w.Body.String()
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors "+tc.policy+";") || strings.Contains(body, "untrusted") || strings.Contains(body, "test-secret") {
			t.Fatal("incorrect frame isolation")
		}
		if tc.name == "" {
			for _, element := range []string{"<nav", `id="lobby"`, `id="info"`, `id="settings"`, `id="fullscreen"`} {
				if strings.Contains(body, element) != (tc.nav.Parent == "") {
					t.Fatalf("unexpected toolbar element %q for parent %q", element, tc.nav.Parent)
				}
			}
			dest := "https://api.invalid/"
			if tc.nav.Parent != "" {
				dest = parent + "/games?category=slots&amp;lang=en"
			}
			if !strings.Contains(body, `data-lobby="`+dest+`"`) || !strings.Contains(body, `sandbox="allow-scripts"`) {
				t.Fatal("wrong player template")
			}
		} else if strings.Contains(body, parent) {
			t.Fatal("parent leaked to game")
		}
	}
}
