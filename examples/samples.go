// Package examples exposes the source files of the sample game for sandbox uploads.
package examples

import (
	"archive/zip"
	"embed"
	"io"
)

//go:embed prism/*
var files embed.FS

func Prism(w io.Writer) error {
	z := zip.NewWriter(w)
	names, err := files.ReadDir("prism")
	if err != nil {
		return err
	}
	for _, f := range names {
		b, err := files.ReadFile("prism/" + f.Name())
		if err != nil {
			return err
		}
		dst, err := z.Create(f.Name())
		if err != nil {
			return err
		}
		if _, err = dst.Write(b); err != nil {
			return err
		}
	}
	return z.Close()
}
