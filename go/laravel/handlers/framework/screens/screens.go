// Package screens serves the screens at the service desks, which sign in with a key.
package screens

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

const KeyHeader = "X-Screen-Key"

// Guard finds the account of the screens, for a request with their key. An
// address would not do to find it, because anybody can register one.
func Guard(r *web.Request) (*models.User, error) {
	expected := services.From(r).ScreenKey
	given := r.Header.Get(KeyHeader)
	if expected == "" || subtle.ConstantTimeCompare([]byte(given), []byte(expected)) != 1 {
		return nil, nil
	}

	user, err := model.Query[models.User]().WhereEq("is_screen", true).WhereNull("suspended_at").First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}

	return &user, err
}

// ByQuery is for old screens, which can only open a URL.
//
// Deliberate: a key in a URL ends up in logs and histories. It is here because
// a document has to be able to say that a key goes in the query. A real
// application takes keys in a header only.
func ByQuery(r *web.Request) (*models.User, error) {
	if key := r.URL.Query().Get("screen_key"); key != "" {
		clone := r.Clone(r.Context())
		clone.Header.Set(KeyHeader, key)

		return Guard(r.WithHTTP(clone))
	}

	return nil, nil
}

func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}

// Greeting is open to everybody, and knows the screens.
func Greeting(r *web.Request) *web.Response {
	if user := r.User[models.User](); user != nil {
		return web.Text("Welcome back, " + user.Name)
	}

	return web.Text("Welcome")
}

// Heartbeat accepts what a screen reports, by PUT or, from old ones, by POST.
func Heartbeat(r *web.Request) *web.Response {
	if r.Method == http.MethodPost {
		return web.NoContent().WithHeader("Warning", `299 - "use PUT"`)
	}

	in, err := r.JSON[map[string]json.Number]()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"screen": r.PathValue("screen"), "readings": len(in), "uptime": in["uptime"]})
}

// Mirror answers any method with what it was sent.
func Mirror(r *web.Request) *web.Response {
	peeked, err := r.PeekBody(16)
	if err != nil {
		return web.Fail(err)
	}
	size, err := io.Copy(io.Discard, r.Body)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"method": r.Method,
		"start":  strings.ToValidUTF8(string(peeked), "\uFFFD"),
		"size":   size,
		"ip":     r.IP(),
		"ajax":   r.IsAJAX(),
	})
}

// Firmware is a plain handler from before the application used Laravel.
type Firmware struct{ Version string }

func (f Firmware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("current") {
	case f.Version:
		w.WriteHeader(http.StatusNotModified)
	case "":
		http.Error(w, "current is required", http.StatusBadRequest)
	default:
		w.Header().Set("Content-Type", "application/vnd.helpdesk.firmware+json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{"version": f.Version})
	}
}

// Checksum reads the raw body of an upload.
func Checksum(w http.ResponseWriter, r *http.Request) {
	n, err := io.Copy(io.Discard, r.Body)
	if err != nil {
		http.Error(w, "the body could not be read", http.StatusBadRequest)
		return
	}
	w.Header().Set("X-Received-Bytes", strconv.FormatInt(n, 10))
	w.WriteHeader(http.StatusAccepted)
}
