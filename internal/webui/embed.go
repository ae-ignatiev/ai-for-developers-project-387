// Package webui contains the production frontend built by Vite.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// Files returns the generated frontend without exposing its build directory.
func Files() (fs.FS, error) {
	return fs.Sub(files, "dist")
}
