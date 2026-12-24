package platform

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ZIP limits include the original package as well as all expanded files.
const (
	MaxArchive = 250 << 20
	MaxAsset   = 32 << 20
	MaxEntries = 2000
)

type Asset struct {
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}

var assetHash = regexp.MustCompile("^[0-9a-f]{64}$")
var mediaTypes = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp",
	".mp3": "audio/mpeg", ".ogg": "audio/ogg", ".wav": "audio/wav",
	".atlas": "text/plain", ".skel": "application/octet-stream", ".json": "application/json",
	".woff2": "font/woff2",
}

// Only the assets/ subtree is public. Nested data cannot be a math source.
func ValidAsset(name string) bool {
	if len(name) > 240 || !strings.HasPrefix(name, "assets/") || mediaTypes[path.Ext(name)] == "" {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if !ValidName(part) {
			return false
		}
	}
	return true
}

var missingAsset = errors.New("invalid or unavailable release asset")

// Publish an immutable content-addressed file. No archive path reaches disk.
// The admin and player share this directory, mounted read-only on the player.
func PutAsset(r io.Reader, size int64) (Asset, error) {
	root := os.Getenv("RGS_ASSET_DIR")
	if root == "" || size < 1 || size > MaxAsset {
		return Asset{}, missingAsset
	}
	f, err := os.CreateTemp(root, ".upload-")
	if err != nil {
		return Asset{}, err
	}
	defer os.Remove(f.Name())
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, size+1))
	closeErr := f.Close()
	if err != nil || n != size || closeErr != nil {
		return Asset{}, missingAsset
	}
	a := Asset{fmt.Sprintf("%x", h.Sum(nil)), n}
	if err = os.Rename(f.Name(), filepath.Join(root, a.Hash)); err != nil {
		return Asset{}, err
	}
	return a, nil
}

func (a Asset) open() (*os.File, error) {
	root := os.Getenv("RGS_ASSET_DIR")
	if root == "" || !assetHash.MatchString(a.Hash) || a.Size < 1 || a.Size > MaxAsset {
		return nil, missingAsset
	}
	f, err := os.Open(filepath.Join(root, a.Hash))
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != a.Size {
		f.Close()
		return nil, missingAsset
	}
	return f, nil
}

func (a Asset) intact() bool {
	f, err := a.open()
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return err == nil && fmt.Sprintf("%x", h.Sum(nil)) == a.Hash
}

func (v loaded) serve(w http.ResponseWriter, r *http.Request, name string) {
	if a, ok := v.Assets[name]; ok && ValidAsset(name) {
		f, err := a.open()
		if err != nil {
			w.WriteHeader(404)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", mediaTypes[path.Ext(name)])
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		http.ServeContent(w, r, name, time.Time{}, f)
		return
	}
	serveAsset(w, v.Files, name)
}
