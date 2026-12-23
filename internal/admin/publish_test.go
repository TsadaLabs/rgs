package admin

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/TsadaLabs/rgs/examples"
)

func TestSandboxArchive(t *testing.T) {
	var sample bytes.Buffer
	if err := examples.Prism(&sample); err != nil {
		t.Fatal(err)
	}
	c := change{Game: "prism", Archive: sample.Bytes()}
	if err := c.prepare(); err != nil || len(c.Files) != 6 || len(c.Files["pulse.csv"]) == 0 {
		t.Fatal("sample", err)
	}
	archive := func(names ...string) []byte {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for _, name := range names {
			dst, err := z.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			body := "body"
			if name == "huge.js" {
				body = strings.Repeat("x", 3<<20+1)
			}
			if _, err = dst.Write([]byte(body)); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	if _, err := unpack(archive("game/index.html", "game/index.json", "__MACOSX/game/._index.html")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"foo/game.js", "../game.js", "/a.js", "index.json", "INDEX.JSON", "sdk.js", "huge.js", "a/b/c.js"} {
		if _, err := unpack(archive("index.html", "index.json", name)); err == nil {
			t.Fatal(name)
		}
	}
	for _, v := range []change{{Archive: []byte("malformed")}, {Cover: []byte("<svg/>")}, {Category: "invalid"}, {Archive: sample.Bytes(), Files: c.Files}} {
		if v.prepare() == nil {
			t.Fatal("invalid upload accepted")
		}
	}
}
