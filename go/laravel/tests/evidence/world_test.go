package evidence_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"app/accounts"
	"app/models"
	"app/tests"
)

// A world remembers what each request found: who sent it, what was in the
// database, and what was done before. It becomes As and Given in evidence.json,
// and the data in helpdesk.json, so that somebody can make the same requests to
// an application in another language.
type world struct {
	t    *testing.T
	part string
	// begins is when the part begins on the real clock.
	begins time.Time
	runs   map[string]int
	data   map[string]tables
	// named finds data that another run of the same part had too.
	named map[string]string
	last  *visit
	// current is the run that was started last.
	current *run
}

// tables hold the rows of each table by a key.
type tables map[string][]row

type row map[string]any

// A run is one application, from its start with an empty database to its end.
type run struct {
	*world
	name    string
	rows    map[string]map[string]row
	changes int
	given   []string
	// once are phrases for the next request that is recorded.
	once []string
	// flooded is a run that gets more requests than it takes, so that reading counts too.
	flooded bool
	// waiting is a request that the tests sent, but did not record yet.
	waiting *visit
	// open is the request that the application is answering now.
	open   *visit
	people map[int64]string
}

// usual is the address that requests of the tests come from.
const usual = "192.0.2.1"

// A visit is one request as the application saw it.
type visit struct {
	run        *run
	as         string
	given      []string
	parameters map[string]string
	step       string
	matters    bool
}

func newWorld(t *testing.T) *world {
	return &world{t: t, runs: map[string]int{}, data: map[string]tables{}, named: map[string]string{}}
}

// option puts a middleware before all others that looks at each request.
func (w *world) option(settings []map[string]string) laraveltest.Option {
	return laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		w.runs[w.part]++
		current := &run{world: w, name: w.part, people: map[int64]string{}}
		if n := w.runs[w.part]; n > 1 {
			current.name = fmt.Sprintf("%s %d", w.part, n)
		}
		for _, vars := range settings {
			for _, name := range slices.Sorted(maps.Keys(vars)) {
				current.given = append(current.given, fmt.Sprintf("setting: %s=%s", name, vars[name]))
			}
		}

		w.current = current

		others := options.Middleware
		options.Middleware = func(m *laravel.Middleware, cfg *config.Config) {
			others(m, cfg)
			m.Global.Prepend(web.MiddlewareFunc(current.watch))
			// Laravel puts its own guard before these. A session or token has an owner only after it.
			m.Web.Append(web.MiddlewareFunc(current.meet))
			m.API.Prepend(web.MiddlewareFunc(current.meet))
		}
	})
}

func (r *run) watch(request *web.Request, next web.Next) *web.Response {
	r.settle()
	if now := changesOf(request); now != r.changes {
		r.found(r.read(request))
	}

	seen := &visit{run: r, given: slices.Clone(r.given)}
	later := ""
	if now := date.Now(request).UTC(); now.Sub(opening).Abs() > time.Second {
		later = now.Format(time.RFC3339)
		seen.given = append(seen.given, "time: "+later)
	}
	if ip := request.IP(); ip != usual {
		seen.given = append(seen.given, "address: "+ip)
	}
	seen.given, r.once = append(seen.given, r.once...), nil
	body, _ := request.PeekBody(2 << 10)
	seen.as = r.who(request)
	changes := changesOf(request)

	r.open = seen
	res := next(request)

	r.waiting, r.last = seen, seen
	r.changes = changesOf(request)
	changed := r.changes != changes
	if changed {
		r.rows = r.read(request)
	}
	reading := request.Method == http.MethodGet || request.Method == http.MethodHead || request.Method == http.MethodOptions
	// The keys of the body in one order, because the tests may send them in any.
	var sent any
	if json.Unmarshal(body, &sent) == nil && sent != nil {
		body, _ = json.Marshal(sent)
	}
	seen.step = strings.TrimSpace(fmt.Sprintf("%s %s %s", request.Method, request.URL.RequestURI(), body)) + ", as " + seen.as
	if ip := request.IP(); ip != usual {
		seen.step += ", from " + ip
	}
	if later != "" {
		seen.step += ", at " + later
	}
	// Using a token writes down when, which nothing here depends on.
	seen.matters = changed && (!reading || request.BearerToken() == "") || !reading && res.Status < http.StatusBadRequest

	// It also keeps the session alive, which ends when nobody uses it for two hours.
	alive := later != "" && strings.HasSuffix(seen.as, ", by session")
	if reading && !seen.matters && !alive && !r.flooded {
		r.waiting = nil
	}

	return res
}

// meet looks who a session or token belongs to, before the route can sign them in or out.
func (r *run) meet(request *web.Request, next web.Next) *web.Response {
	switch as := r.who(request); {
	case as == "guest" || as == r.open.as:
	case request.BearerToken() != "":
		r.open.as = as + ", by token"
	default:
		r.open.as = as + ", by session"
	}

	res := next(request)
	// What the route began in the background ends before the answer gets its
	// cookies. Both take random bytes, and whoever is first would get the others.
	synctest.Wait()

	return res
}

// settle adds a request that was not recorded to what came before the next one.
func (r *run) settle() {
	if r.waiting == nil {
		return
	}
	step := "sent: " + r.waiting.step
	if n := len(r.given); n > 0 {
		var times int
		if count, rest, found := strings.Cut(r.given[n-1], " times: "); found && "sent: "+rest == step {
			_, _ = fmt.Sscan(count, &times)
			r.given = r.given[:n-1]
		} else if r.given[n-1] == step {
			times, r.given = 1, r.given[:n-1]
		}
		if times > 0 {
			step = fmt.Sprintf("%d times: %s", times+1, r.waiting.step)
		}
	}
	r.given, r.waiting = append(r.given, step), nil
}

// record says that a request has the name of a case.
func (w *world) record(method, path, name, target string) *visit {
	seen := w.last
	if seen == nil {
		return &visit{as: "guest", run: &run{name: w.part}}
	}
	w.last, seen.run.waiting = nil, nil
	seen.parameters = parametersOf(path, target)
	if seen.matters {
		// That case has a Given of its own, so nothing before it has to be repeated.
		seen.run.given = []string{fmt.Sprintf("case: %s %s: %s", method, path, name)}
	}

	return seen
}

// who names the user of a request by their role, as helpdesk.json does.
func (r *run) who(request *web.Request) (who string) {
	// Before the route, and on one without users, nobody can be asked for.
	defer func() {
		if recover() != nil {
			who = "guest"
		}
	}()
	user := models.CurrentUser(request)
	if user == nil {
		return "guest"
	}
	name := r.person(user.ID, string(user.Role), user.Admin)
	if auth.TokenCan(request, "everything") {
		return name
	}
	var may []string
	for _, scope := range accounts.Scopes {
		if auth.TokenCan(request, scope) {
			may = append(may, scope)
		}
	}
	if may == nil {
		return name + ", without scopes"
	}

	return name + ", only for " + strings.Join(may, " and ")
}

// person numbers the people of one role in the order they came.
func (r *run) person(id int64, role string, admin bool) string {
	if name, known := r.people[id]; known {
		return name
	}
	kind := role
	if admin && role == string(models.RoleAgent) {
		kind = "admin"
	} else if admin {
		kind = "admin and " + role
	}
	name := kind
	for n := 2; slices.Contains(slices.Collect(maps.Values(r.people)), name); n++ {
		name = fmt.Sprintf("%s %d", kind, n)
	}
	r.people[id] = name

	return name
}

// changesOf counts the rows that were ever written.
func changesOf(ctx context.Context) int {
	count, err := db.From(ctx).SelectOne[int](ctx, "select total_changes()")
	if err != nil {
		panic(err)
	}

	return count
}

// theirs are the tables that the framework keeps for itself.
var theirs = []string{"migrations", "jobs", "job_batches", "failed_jobs", "cache", "cache_locks", "sessions", "features", "password_reset_tokens", "workflows"}

func (r *run) read(ctx context.Context) map[string]map[string]row {
	names, err := db.From(ctx).Select[string](ctx, "select name from sqlite_master where type = 'table' and name not like 'sqlite_%' order by name")
	must(r.t, err)
	all := map[string]map[string]row{}
	for _, name := range names {
		if slices.Contains(theirs, name) || strings.HasPrefix(name, "workflow") {
			continue
		}
		all[name] = map[string]row{}
		found, err := db.From(ctx).QueryContext(ctx, `select * from "`+name+`" order by rowid`)
		must(r.t, err)
		columns, err := found.Columns()
		must(r.t, err)
		for found.Next() {
			values, into := make([]any, len(columns)), make([]any, len(columns))
			for i := range values {
				into[i] = &values[i]
			}
			must(r.t, found.Scan(into...))
			line := row{}
			for i, column := range columns {
				if value := plain(column, values[i]); value != nil {
					line[column] = value
				}
			}
			key := fmt.Sprintf("%06d", len(all[name]))
			if id, has := line["id"]; has {
				key = fmt.Sprintf("%06v", id)
			}
			all[name][key] = line
		}
		must(r.t, found.Close())
	}

	return all
}

// secrets are columns that hold no text that others could use.
var secrets = map[string]string{
	"password":       "the hash of: password",
	"token":          "the hash of a token",
	"remember_token": "a random text",
	"two_factor":     "encrypted",
	"secret":         "a random text",
}

func plain(column string, value any) any {
	if bytes, ok := value.([]byte); ok {
		if !utf8.Valid(bytes) {
			return base64.StdEncoding.EncodeToString(bytes)
		}
		value = string(bytes)
	}
	switch value := value.(type) {
	case nil:
		return nil
	case time.Time:
		if value.Equal(opening) && (column == "created_at" || column == "updated_at") {
			return nil
		}

		return value.UTC().Format(time.RFC3339)
	case string:
		if hidden, found := secrets[column]; found {
			return hidden
		}
		if strings.HasPrefix(value, "eyJ") {
			return "encrypted"
		}
		var decoded any
		if strings.ContainsAny(value[:min(1, len(value))], "{[") && json.Unmarshal([]byte(value), &decoded) == nil {
			return decoded
		}
	}

	return value
}

// found gives a name to the rows that the tests themselves put in the database.
func (r *run) found(now map[string]map[string]row) {
	added := tables{}
	for _, name := range slices.Sorted(maps.Keys(now)) {
		for _, key := range slices.Sorted(maps.Keys(now[name])) {
			line := now[name][key]
			if before, known := r.rows[name][key]; known && same(before, line) {
				continue
			}
			if name == "users" {
				line = maps.Clone(line)
				id, _ := line["id"].(int64)
				admin := fmt.Sprint(line["is_admin"])
				line["as"] = r.person(id, fmt.Sprint(line["role"]), admin == "1" || admin == "true")
			}
			added[name] = append(added[name], line)
		}
	}
	r.rows = now
	if len(added) == 0 {
		return
	}

	content, err := json.Marshal(added)
	must(r.t, err)
	key := r.part + string(content)
	name, known := r.named[key]
	if !known {
		name = r.part
		for n := 2; r.data[name] != nil; n++ {
			name = fmt.Sprintf("%s %d", r.part, n)
		}
		r.data[name], r.named[key] = added, name
	}
	r.given = append(r.given, "data: "+name)
}

func same(a, b row) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)

	return string(x) == string(y)
}

// about is the first thing that a reader of helpdesk.json sees.
const about = "What the applications of this repository have in common before a request is sent. " +
	"`make record` in go/laravel writes this file. README.md says how to use it."

// file gives the world to applications in other languages.
func (w *world) file() any {
	type person struct{ As, Is string }

	return struct {
		About    string            `json:"about"`
		Clock    time.Time         `json:"clock"`
		Password string            `json:"password"`
		Settings map[string]string `json:"settings"`
		People   []person          `json:"people"`
		Data     map[string]tables `json:"data"`
	}{
		about, opening, "password", settings(),
		[]person{
			{"guest", "Somebody who is not signed in."},
			{"customer", "A user with the role customer. May use /api/v2 for their own things."},
			{"agent", "A user with the role agent, which is the usual one of the staff. Answers tickets."},
			{"supervisor", "A user with the role supervisor. May do what an agent may, and more with the tickets and customers of others."},
			{"billing", "A user with the role billing. The only role for invoices, payments and credits."},
			{"technician", "A user with the role technician. The only role that changes devices and courses."},
			{"admin", "A user whose is_admin is true. With another role than agent, that role is named too, as in \"admin and technician\"."},
			{"agent 2", "The second agent in the data of this run, and so on for every role. The rows of users say which one it is, under \"as\"."},
			{"agent, without scopes", "Signed in with a token that has none of the scopes of the API. Without such words, they may use every scope."},
			{"agent, only for tickets:read", "Signed in with a token that has only this scope."},
			{"agent, by token", "Sent a bearer token that the application itself gave out before."},
			{"agent, by session", "Sent the cookie of a session that began before."},
		},
		w.data,
	}
}

// settings are the keys that others need to talk to the application in a test.
func settings() map[string]string {
	kept := map[string]string{}
	for _, name := range []string{"APP_URL", "CARRIER_URL", "INTEGRATION_KEY", "MAIL_FROM_ADDRESS", "PARTNER_KEYS", "PAYMENTS_SECRET", "SCREEN_KEY", "WEBHOOK_USER_AGENT"} {
		kept[name] = tests.Env[name]
	}

	return kept
}

// parametersOf reads the parameters of a path from the address that was asked
// for. Laravel does not know them when it refuses a request before the route.
func parametersOf(path, target string) map[string]string {
	found := map[string]string{}
	target, _, _ = strings.Cut(target, "?")
	if _, rest, whole := strings.Cut(target, "://"); whole {
		_, rest, _ = strings.Cut(rest, "/")
		target = "/" + rest
	}
	sent := strings.Split(target, "/")
	for i, part := range strings.Split(path, "/") {
		name, isParameter := strings.CutPrefix(part, "{")
		if !isParameter || i >= len(sent) {
			continue
		}
		name, _, _ = strings.Cut(strings.TrimSuffix(name, "}"), ":")
		value := sent[i]
		if strings.HasSuffix(name, "...") {
			value = strings.Join(sent[i:], "/")
		}
		if value, err := url.PathUnescape(value); err == nil && value != "" {
			found[strings.TrimRight(name, "?.")] = value
		}
	}

	return found
}
