package evidence_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

// A sent is one request, and what the application answered.
type sent struct {
	Case, Method, Path string
	// Run is the application that it was sent to, As is who sent it, and Given
	// is what was done before.
	Run, As    string
	Given      []string
	Parameters map[string]string
	Query      any
	// RawQuery is a query that cannot be read as lists of values, or is not UTF-8.
	RawQuery       string `json:",omitempty"`
	RequestHeaders map[string]string
	RequestBody    any
	Status         int
	Type           string
	Headers        map[string]string
	Body           any
}

type listedRoute struct {
	Domain     string   `json:"domain"`
	Methods    []string `json:"methods"`
	URI        string   `json:"uri"`
	Name       string   `json:"name"`
	Handler    string   `json:"handler"`
	Middleware []string `json:"middleware"`
}

// any tells whether the route answers every method.
func (route listedRoute) any() bool {
	return len(route.Methods) == 0 || slices.Contains(route.Methods, "ANY")
}

// A recorder keeps every request the tests send, and what came back.
type recorder struct {
	*world
	t      *testing.T
	routes []listedRoute
	all    []sent
	// language is what the clients prefer, unless a request says otherwise.
	language string
	// listing is the list of routes as Laravel gives it.
	listing json.RawMessage
}

func newRecorder(t *testing.T) *recorder {
	r := &recorder{t: t, world: newWorld(t)}
	listing := tests.New(t).Command("route:list --json")
	if listing.Err != nil {
		t.Fatal(listing.Err)
	}
	r.listing = json.RawMessage(listing.Stdout)
	if err := json.Unmarshal(r.listing, &r.routes); err != nil {
		t.Fatal(err)
	}

	return r
}

// An endpoint is one method of one route.
type endpoint struct {
	*recorder
	method, path string
	guarded      bool
}

// given says something about the next request that nothing in the application shows.
func (e *endpoint) given(phrase string) *endpoint {
	e.current.once = append(e.current.once, phrase)

	return e
}

func (r *recorder) on(method, path string) *endpoint {
	return &endpoint{recorder: r, method: method, path: path}
}

func (e *endpoint) has(middleware string) bool {
	for _, route := range e.routes {
		if route.URI == e.path && (route.any() || slices.Contains(route.Methods, e.method)) {
			return slices.ContainsFunc(route.Middleware, func(name string) bool {
				return strings.Contains(name, middleware)
			})
		}
	}
	e.t.Errorf("%s %s is not a route of the application", e.method, e.path)

	return false
}

// guards checks once that the middleware of the route turns away guests,
// customers and tokens without the scope. It takes a client that acts as a user:
// one with a token or a session of its own cannot be given other scopes.
func (e *endpoint) guards(as *laraveltest.Client, target string, body any) {
	e.t.Helper()
	if e.guarded {
		return
	}
	e.guarded = true
	if e.has("auth.Authenticate") {
		e.send("guest", as.NewBrowser(), http.StatusUnauthorized, target, body)
	}
	if e.has("requireScopes") {
		e.send("wrong scope", as.WithScopes("other"), http.StatusForbidden, target, body)
	}
	if e.has("accounts.Staff") || e.has("accounts.Technician") {
		customer := as.Create(factories.User, asCustomer)
		e.send("customer", as.ActingAs(&customer), http.StatusForbidden, target, body)
	}
}

// ok sends a request that should work. The first one also checks the guards.
func (e *endpoint) ok(name string, as *laraveltest.Client, status int, target string, body any) *webtest.Response {
	e.t.Helper()
	e.guards(as, target, body)

	return e.send(name, as, status, target, body)
}

func (e *endpoint) send(name string, as *laraveltest.Client, status int, target string, body any) *webtest.Response {
	e.t.Helper()

	var content []byte
	if body != nil {
		content, _ = json.Marshal(body)
	}
	request := httptest.NewRequest(e.method, target, bytes.NewReader(content))
	request.Header.Set("Accept", "application/json")
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	return e.record(name, status, target, body, as.WithoutRedirects().Do(request))
}

// raw sends a body that is not JSON, or not well-formed.
func (e *endpoint) raw(name string, as *laraveltest.Client, status int, target, contentType, content string) *webtest.Response {
	e.t.Helper()
	request := httptest.NewRequest(e.method, target, strings.NewReader(content))
	request.Header.Set("Accept", "application/json")
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}

	return e.record(name, status, target, content, as.WithoutRedirects().Do(request))
}

// page asks for a page, as a browser does.
func (e *endpoint) page(name string, as *laraveltest.Client, status int, target string) *webtest.Response {
	e.t.Helper()
	request := httptest.NewRequest(e.method, target, nil)
	request.Header.Set("Accept", "text/html")

	return e.record(name, status, target, nil, as.WithoutRedirects().Do(request))
}

// flood sends a request too often, and records only the last one.
func (e *endpoint) flood(times int, as *laraveltest.Client, target string, body any) {
	e.t.Helper()
	var content []byte
	if body != nil {
		content, _ = json.Marshal(body)
	}
	e.current.flooded = true
	for range times {
		request := httptest.NewRequest(e.method, target, bytes.NewReader(content))
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Content-Type", "application/json")
		as.WithoutRedirects().Do(request)
	}
	e.current.flooded = false
	e.send("too many requests", as, http.StatusTooManyRequests, target, body)
}

// submit sends a form as a browser does.
func (e *endpoint) submit(name string, as *laraveltest.Client, status int, target string, fields url.Values) *webtest.Response {
	e.t.Helper()
	request := httptest.NewRequest(e.method, target, strings.NewReader(fields.Encode()))
	request.Header.Set("Accept", "text/html")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return e.record(name, status, target, fields, as.WithoutRedirects().Do(request))
}

func (e *endpoint) form(name string, as *laraveltest.Client, status int, target string, fields url.Values) *webtest.Response {
	e.t.Helper()
	request := httptest.NewRequest(e.method, target, strings.NewReader(fields.Encode()))
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return e.record(name, status, target, fields, as.WithoutRedirects().Do(request))
}

func (e *endpoint) upload(name string, as *laraveltest.Client, status int, target string, fields url.Values, files ...webtest.File) *webtest.Response {
	e.t.Helper()
	described := []map[string]any{}
	for _, file := range files {
		described = append(described, map[string]any{"field": file.Field, "name": file.Name, "size": len(file.Content)})
	}

	return e.record(name, status, target, map[string]any{"fields": fields, "files": described},
		as.WithoutRedirects().WithHeader("Accept", "application/json").Upload(target, fields, files...))
}

func (e *endpoint) record(name string, status int, target string, body any, res *webtest.Response) *webtest.Response {
	e.t.Helper()
	if res.Status != status {
		e.t.Errorf("%s %s (%s): got %d, want %d (%v): %.400s", e.method, target, name, res.Status, status, res.Cause, res.Body)
	}
	if res.Request != nil && status != http.StatusNotFound && status != http.StatusMethodNotAllowed && e.method != http.MethodOptions && res.Request.Route().URI != e.path {
		e.t.Errorf("%s %s (%s) reached %s, not %s", e.method, target, name, res.Request.Route().URI, e.path)
	}

	var decoded any
	if json.Unmarshal([]byte(res.Body), &decoded) != nil {
		decoded = res.Body
		if strings.HasPrefix(res.Header.Get("Content-Type"), "text/event-stream") {
			decoded = sortedEvents(res.Body)
		}
	}
	_, raw, _ := strings.Cut(target, "?")
	query, err := url.ParseQuery(raw)
	if text, _ := url.QueryUnescape(raw); !utf8.ValidString(text) {
		query = url.Values{}
	} else if err == nil {
		raw = ""
	}
	seen := e.world.record(e.method, e.path, name, target)
	e.all = append(e.all, sent{name, e.method, e.path, seen.run.name, seen.as, seen.given, seen.parameters, query, raw, sentHeaders(res), body, res.Status, res.Header.Get("Content-Type"), headersOf(res), decoded})

	return res
}

// sortedEvents puts the keys of each event in order, as the JSON answers have
// them. Laravel writes some of them in the order of a map.
func sortedEvents(body string) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		data, found := strings.CutPrefix(line, "data: ")
		var value any
		if !found || json.Unmarshal([]byte(data), &value) != nil {
			continue
		}
		if sorted, err := json.Marshal(value); err == nil {
			lines[i] = "data: " + string(sorted)
		}
	}

	return strings.Join(lines, "\n")
}

// sentHeaders keeps the headers of the request that change its answer.
func sentHeaders(res *webtest.Response) map[string]string {
	headers := map[string]string{}
	if res.Request == nil {
		return headers
	}
	if res.Request.BearerToken() != "" {
		headers["Authorization"] = "Bearer <token>"
	}
	for _, name := range []string{"Accept", "Content-Type", "Accept-Language", "Cookie", "If-None-Match", "If-Unmodified-Since",
		"Last-Event-ID", "Helpdesk-Version", "Origin", "Referer", "Access-Control-Request-Method", "Idempotency-Key", "Precognition",
		"Precognition-Validate-Only", "Range", "X-HTTP-Method-Override", "X-Integration-Key", "X-Partner-Key",
		"X-Payment-Signature", "X-Requested-With", "X-Screen-Key", "X-Slack-Request-Timestamp", "X-Slack-Signature"} {
		value := strings.Join(res.Request.Header.Values(name), ", ")
		if name == "Content-Type" {
			value, _, _ = strings.Cut(value, ";")
		}
		if value != "" {
			headers[name] = value
		}
	}

	if cookies := strings.Split(headers["Cookie"], "; "); headers["Cookie"] != "" {
		slices.Sort(cookies)
		for i, cookie := range cookies {
			// Those that Laravel encrypts say nothing to a reader.
			if name, value, _ := strings.Cut(cookie, "="); strings.HasPrefix(value, "eyJ") {
				cookies[i] = name + "=<encrypted>"
			}
		}
		headers["Cookie"] = strings.Join(cookies, "; ")
	}

	return headers
}

// headersOf keeps the headers that belong to the answer itself.
func headersOf(res *webtest.Response) map[string]string {
	headers := map[string]string{}
	for name, values := range res.Header {
		switch name {
		case "Content-Type", "Content-Length", "Date",
			"X-Content-Type-Options", "X-Frame-Options", "X-Request-Id":
		case "Vary":
			// Laravel adds Origin to every answer under /api.
			if values = slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == "Origin" }); len(values) > 0 {
				headers[name] = strings.Join(values, ", ")
			}
		default:
			headers[name] = strings.Join(values, ", ")
		}
	}

	return headers
}

// refusalsOf are what the middleware of a route turns away, and with which status.
// The check of the repository wants each of them recorded, in every application.
var refusalsOf = []struct {
	middleware, who string
	status          int
}{
	{"auth.Authenticate", "guest", http.StatusUnauthorized},
	{"auth.RedirectIfAuthenticated", "signed in", http.StatusFound},
	{"auth.requireScopes", "without scopes", http.StatusForbidden},
	{"accounts.Staff", "customer", http.StatusForbidden},
	{"accounts.Technician", "not technician", http.StatusForbidden},
	{"accounts.Billing", "not billing", http.StatusForbidden},
	{"accounts.Admin", "not admin", http.StatusNotFound},
	{"integrations.Require", "without key", http.StatusUnauthorized},
	{"middleware.Throttle", "too often", http.StatusTooManyRequests},
}

// listed is the list of routes, with what each refuses in words that are not Laravel's.
func (r *recorder) listed() []map[string]any {
	var routes []map[string]any
	must(r.t, json.Unmarshal(r.listing, &routes))
	for i, route := range r.routes {
		refuses := []map[string]any{}
		for _, refusal := range refusalsOf {
			if strings.Contains(strings.Join(route.Middleware, " "), refusal.middleware) {
				refuses = append(refuses, map[string]any{"who": refusal.who, "status": refusal.status})
			}
		}
		if strings.Contains(route.URI, "{fallback...}") {
			refuses = append(refuses, map[string]any{"who": "everybody", "status": http.StatusNotFound})
		}
		routes[i]["refuses"] = refuses
	}

	return routes
}

// compare fails when a recorded file is not what the application answers now.
// With RECORD=1 it writes the file.
func (r *recorder) compare(name string, value any) {
	r.t.Helper()
	now, err := json.MarshalIndent(value, "", " ")
	must(r.t, err)
	now = append(now, '\n')
	path := "../../" + name

	if os.Getenv("RECORD") == "1" {
		if r.t.Failed() {
			r.t.Fatalf("%s is unchanged, because the tests above failed. Mend them first.", name)
		}
		must(r.t, os.WriteFile(path, now, 0o644))

		return
	}

	recorded, err := os.ReadFile(path)
	if err != nil {
		r.t.Fatalf("%v: run `make record`", err)
	}
	if bytes.Equal(recorded, now) {
		return
	}
	was, is := strings.Split(string(recorded), "\n"), strings.Split(string(now), "\n")
	line := 0
	for line < min(len(was), len(is)) && was[line] == is[line] {
		line++
	}
	r.t.Errorf("%s no longer matches the application, from line %d:\n  recorded: %s\n  now:      %s\nIf the change is right, run `make record` and read `git diff %s` before you commit it.",
		name, line+1, lineAt(was, line), lineAt(is, line), name)
}

func lineAt(lines []string, n int) string {
	if n < len(lines) {
		return strings.TrimSpace(lines[n])
	}

	return "(the end)"
}

// textAt reads a string at the top of a JSON answer.
func textAt(res *webtest.Response, key string) string {
	var body map[string]any
	_ = json.Unmarshal([]byte(res.Body), &body)
	text, _ := body[key].(string)

	return text
}

// idOf reads the id of what was made.
func idOf[T any](res *webtest.Response) T {
	var body struct {
		ID T `json:"id"`
	}
	_ = json.Unmarshal([]byte(res.Body), &body)

	return body.ID
}
