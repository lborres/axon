package assets

import (
	"embed"
	"io/fs"
)

//go:embed dist
var EmbeddedFiles embed.FS

func GetDistFS() (fs.FS, error) {
	return fs.Sub(EmbeddedFiles, "dist")
}
