package transcripts

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"strings"

	"go.laravel.com/storage"
	"go.laravel.com/web"
)

// Show streams the text of a voice guide, as WebVTT on request.
func Show(r *web.Request) *web.Response {
	lines, err := storage.Use("local").Get(r, "transcripts/"+r.PathValue("language")+".txt")
	if errors.Is(err, fs.ErrNotExist) {
		return web.Abortf(http.StatusNotFound, "There is no transcript in %q.", r.PathValue("language"))
	}
	if err != nil {
		return web.Fail(err)
	}

	captions := r.Accepts("text/vtt") && !r.Accepts("text/plain")
	res := web.Stream(func(w io.Writer) error {
		if captions {
			if _, err := io.WriteString(w, "WEBVTT\n\n"); err != nil {
				return err
			}
		}
		for i, line := range strings.Split(strings.TrimSpace(string(lines)), "\n") {
			if _, err := fmt.Fprintf(w, "%d %s\n", i+1, line); err != nil {
				return err
			}
		}

		return nil
	})
	if captions {
		res.Header.Set("Content-Type", "text/vtt; charset=utf-8")
	}

	return res
}
