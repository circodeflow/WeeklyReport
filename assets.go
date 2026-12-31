//go:build !backendtest

package main

import (
	"embed"
	"io/fs"
)

//go:embed all:web/dist
var assets embed.FS

func webAssets() fs.FS {
	web, _ := fs.Sub(assets, "web/dist")
	return web
}
