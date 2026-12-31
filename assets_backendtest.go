//go:build backendtest

package main

import (
	"io/fs"
	"testing/fstest"
)

func webAssets() fs.FS {
	return fstest.MapFS{"index.html": {Data: []byte("test")}}
}
