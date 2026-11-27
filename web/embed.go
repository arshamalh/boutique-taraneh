// Package web embeds the built Svelte app (web/build) into the Go binary.
// Build it first (`make web`, or `npm run build` in web/); go build fails with
// "pattern all:build: no matching files" until then.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var build embed.FS

// Files returns the static site rooted at build/.
func Files() (fs.FS, error) { return fs.Sub(build, "build") }
