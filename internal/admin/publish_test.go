package admin

import (
	"archive/zip"
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/TsadaLabs/rgs/examples"
	"github.com/TsadaLabs/rgs/internal/platform"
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
	for _, name := range []string{"foo/game.js", "../game.js", "/a.js", "index.json", "INDEX.JSON", "sdk.js", "huge.js", "a/b/c.js", "assets/../x.png", "assets/a/b.js"} {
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

func unpack(data []byte) (map[string][]byte, error) {
	files, media, err := readArchive(bytes.NewReader(data), int64(len(data)))
	if err != nil || len(media) > 0 {
		return nil, invalid
	}
	return files, nil
}

func TestMultipartMedia(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RGS_ASSET_DIR", dir)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("metadata", `{"game":"storm","title":"Storm","category":"Slots"}`); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("archive", "storm.zip")
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(part)
	const name = "assets/audio/sky.wav"
	for _, entry := range []string{name, "index.html", "index.json"} {
		w, err := z.Create("bundle/" + entry)
		if err != nil {
			t.Fatal(err)
		}
		size := 1
		if entry == name {
			size = 4 << 20
		}
		if _, err = w.Write(make([]byte, size)); err != nil {
			t.Fatal(err)
		}
	}
	if z.Close() != nil || writer.Close() != nil {
		t.Fatal("archive close")
	}
	req := httptest.NewRequest("POST", "/api/panel/actions/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	var c change
	cleanup, err := c.multipart(req)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil || c.prepare() != nil || c.Title != "Storm" || len(c.Files) != 2 || len(c.media) != 1 {
		t.Fatal("multipart", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatal("wrote before authorization")
	}
	refs, err := c.saveMedia()
	if err != nil || refs[name].Size != 4<<20 {
		t.Fatal("media", err)
	}
	if _, _, err = readArchive(bytes.NewReader(nil), platform.MaxArchive+1); err == nil {
		t.Fatal("accepted large archive")
	}
}
