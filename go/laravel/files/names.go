package files

import (
	"net/http"
	"unicode/utf8"

	"go.laravel.com/web"
)

// Named refuses files with a name that is not UTF-8, for handlers that show it.
func Named(uploads ...*web.Upload) error {
	for _, upload := range uploads {
		if upload != nil && !utf8.ValidString(upload.Name) {
			return web.Errorf(http.StatusBadRequest, "The name of a file is not valid UTF-8.")
		}
	}

	return nil
}
