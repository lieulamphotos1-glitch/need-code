//go:build !embedweb

package web

import (
	"io/fs"
	"testing/fstest"
)

// DistFS tra ve trang giu cho trong RAM khi build dev hoac chay go test ma khong can web/dist.
func DistFS() fs.FS {
	return fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte("<!doctype html><html lang=\"vi\"><head><meta charset=\"utf-8\"><title>NeedCode</title></head><body><main><h1>NeedCode (Chế độ Dev)</h1><p>Hãy chạy Vite dev server hoặc biên dịch với -tags embedweb.</p></main></body></html>"),
		},
	}
}
