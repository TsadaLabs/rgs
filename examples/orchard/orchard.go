package orchard

import (
	"embed"
	"io/fs"
)

//go:embed math web
var files embed.FS

func Math() fs.FS { f, _ := fs.Sub(files, "math"); return f }

func Web() fs.FS { f, _ := fs.Sub(files, "web"); return f }
