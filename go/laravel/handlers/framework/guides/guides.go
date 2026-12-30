// Package guides serves the voice guides, which are files on a disk.
package guides

import (
	"io/fs"
	"net/http"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Show sends any file of a guide by its path. The disk is private, so nobody
// gets a draft around this handler, and the path may not lead out of the guides.
func Show(r *web.Request) *web.Response {
	file := r.PathValue("path")
	if !fs.ValidPath(file) {
		return web.Abort(http.StatusNotFound)
	}
	if strings.HasSuffix(file, ".draft") {
		return web.Abortf(http.StatusForbidden, "%s is not published.", file)
	}

	return web.DiskFile(storage.From(r), "guides/"+file)
}
