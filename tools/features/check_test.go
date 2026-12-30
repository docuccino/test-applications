package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type object = map[string]any

// two writes a repository with a reference, and a made-up second application in
// another language, whose framework spells parameters differently. Its ids, tokens,
// times and messages are others, which is allowed. change may spoil it.
func two(t *testing.T, change func(root string, list, second object)) []string {
	t.Helper()
	root := t.TempDir()
	list := object{
		"about": "A test.",
		"applications": object{
			"go/laravel": object{"name": "One", "reference": true, "framework_routes": []string{"GET /own/{path}"}},
			"php/other":  object{"name": "Two", "framework_routes": []string{}},
		},
		"shared_routes": []string{"POST /teams/{team}", "ANY /old", "GET /list", "GET /live"},
		"features": []object{
			{"id": "teams", "group": "G", "sentence": "Teams.", "shared": true, "affects_api": true, "applications": object{
				"go/laravel": object{"routes": []string{"POST /teams/{team}", "OPTIONS /plans"}}, "php/other": object{"routes": []string{"POST /teams/{team}", "OPTIONS /plans"}},
			}},
			{"id": "own", "group": "G", "sentence": "Own.", "shared": false, "affects_api": true, "applications": object{
				"go/laravel": object{"routes": []string{"GET /own/{path}"}}, "php/other": object{"none": "It has no such thing."},
			}},
		},
	}
	recorded := func(id int, uuid, token, message string) []object {
		headers := object{"Cache-Control": "no-store, private", "Location": "/teams/" + uuid, "Etag": token, "Set-Cookie": "a=" + token + "; Path=/"}

		return []object{
			{"Case": "made", "Method": "POST", "Path": "/teams/{team}", "As": "agent", "Given": []string{"data: teams"}, "Parameters": object{"team": "1"},
				"Query": object{"sort": []string{"name"}}, "RequestHeaders": object{"Accept": "application/json"}, "RequestBody": object{"name": "First"},
				"Status": 200, "Type": "application/json; charset=utf-8", "Headers": headers,
				"Body": object{"id": id, "key": uuid, "token": token, "at": "2026-12-01T09:30:00Z", "role": "agent", "tags": []string{"a"}}},
			{"Case": "wrong", "Method": "POST", "Path": "/teams/{team}", "As": "agent", "Status": 422, "Type": "application/json",
				"Body": object{"message": message, "errors": object{"name": []string{message}}}},
			{"Case": "guest", "Method": "POST", "Path": "/teams/{team}", "As": "guest", "Status": 401, "Type": "application/json", "Body": object{"message": message}},
			{"Case": "moved", "Method": "GET", "Path": "/old", "Status": 301, "Type": "", "Headers": object{"Location": "/new"}, "Body": message},
			{"Case": "CSV", "Method": "GET", "Path": "/list", "Status": 200, "Type": "text/csv", "Body": "id,name\n" + uuid + ",First\n"},
			{"Case": "events", "Method": "GET", "Path": "/live", "Status": 200, "Type": "text/event-stream", "Body": "event: slot\ndata: {\"free\":4}\n\n"},
			{"Case": "what it takes", "Method": "OPTIONS", "Path": "/plans", "Status": 204, "Headers": object{"Allow": "GET, HEAD"}},
		}
	}
	guests := []object{{"who": "guest", "status": 401}}
	write(t, root, "go/laravel/routes.json", []object{
		{"methods": []string{"POST"}, "uri": "/teams/{team:slug}", "refuses": guests}, {"methods": []string{}, "uri": "/old"}, {"methods": []string{"GET", "HEAD"}, "uri": "/own/{path...}"},
		{"methods": []string{"GET"}, "uri": "/list"}, {"methods": []string{"GET"}, "uri": "/live"},
	})
	write(t, root, "go/laravel/evidence.json", append(
		recorded(1, "0190a3c1-0000-7000-8000-000000000001", "abcdefghijklmnopqrstuvwxyz0123456789", "The name is needed."),
		object{"Case": "own", "Method": "GET", "Path": "/own/{path...}", "Status": 200}))
	second := object{
		"routes": []object{
			{"methods": []string{"POST"}, "uri": "/teams/{team}", "refuses": guests}, {"methods": []string{}, "uri": "/old"},
			{"methods": []string{"GET"}, "uri": "/list"}, {"methods": []string{"GET"}, "uri": "/live"},
		},
		"evidence": recorded(7, "0190a3c1-0000-7000-8000-00000000000f", "9876543210zyxwvutsrqponmlkjihgfedcba", "Name is a required field."),
	}
	second["evidence"].([]object)[0]["Headers"].(object)["Cache-Control"] = "private,no-store"
	if change != nil {
		change(root, list, second)
	}
	write(t, root, "php/other/routes.json", second["routes"])
	write(t, root, "php/other/evidence.json", second["evidence"])
	write(t, root, "helpdesk.json", object{"data": object{"teams": object{}}})
	write(t, root, "features.json", list)

	repository, err := read(root)
	if err != nil {
		t.Fatal(err)
	}
	if err := repository.write(); err != nil {
		t.Fatal(err)
	}

	return repository.check()
}

func write(t *testing.T, root, name string, value any) {
	t.Helper()
	content, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTwoApplicationsThatAgree(t *testing.T) {
	if problems := two(t, nil); len(problems) > 0 {
		t.Errorf("nothing is wrong, but the check says: %q", problems)
	}
}

// TestWhatIsWrong breaks each rule once, and wants that one complaint and no other.
func TestWhatIsWrong(t *testing.T) {
	first := func(list object) object { return list["features"].([]object)[0] }
	entry := func(second object, name string) object {
		all := second["evidence"].([]object)

		return all[slices.IndexFunc(all, func(entry object) bool { return entry["Case"] == name })]
	}
	// set changes one key of one recorded request of the second application.
	set := func(name, key string, value any) func(string, object, object) {
		return func(_ string, _, second object) { entry(second, name)[key] = value }
	}
	inBody := func(key string, value any) func(string, object, object) {
		return func(_ string, _, second object) { entry(second, "made")["Body"].(object)[key] = value }
	}
	inHeaders := func(key string, value any) func(string, object, object) {
		return func(_ string, _, second object) { entry(second, "made")["Headers"].(object)[key] = value }
	}
	differs := func(all ...object) func(string, object, object) {
		return func(_ string, list, second object) {
			entry(second, "wrong")["Status"] = 400
			list["applications"].(object)["php/other"].(object)["differs"] = all
		}
	}
	for name, test := range map[string]struct {
		change func(root string, list, second object)
		want   string
	}{
		"a route in no list": {func(_ string, _, second object) {
			second["routes"] = append(second["routes"].([]object), object{"methods": []string{"PUT"}, "uri": "/list"})
			second["evidence"] = append(second["evidence"].([]object), object{"Method": "PUT", "Path": "/list", "Status": 200})
		}, "PUT /list is in neither list"},
		"a route in both lists": {func(_ string, list, _ object) {
			list["applications"].(object)["php/other"].(object)["framework_routes"] = []string{"GET /list"}
		}, "is both in shared_routes and in framework_routes"},
		"a framework route that is missing": {func(_ string, list, _ object) {
			list["applications"].(object)["php/other"].(object)["framework_routes"] = []string{"GET /gone"}
		}, "php/other has no route GET /gone"},
		"a feature that names no route": {func(_ string, list, _ object) {
			first(list)["applications"].(object)["php/other"].(object)["routes"] = []string{"GET /gone", "OPTIONS /plans"}
		}, "teams names GET /gone"},
		"a feature that forgets an application": {func(_ string, list, _ object) {
			delete(list["features"].([]object)[1]["applications"].(object), "php/other")
		}, "own says nothing, or two things, about php/other"},
		"a shared feature on a framework route": {func(_ string, list, _ object) {
			routes := first(list)["applications"].(object)["go/laravel"].(object)
			routes["routes"] = append(routes["routes"].([]string), "GET /own/{path}")
		}, "is not a shared route"},
		"a feature twice": {func(_ string, list, _ object) {
			list["features"] = append(list["features"].([]object), first(list))
		}, "Two features have the id teams"},
		"an application that is not listed": {func(root string, _, _ object) {
			write(t, root, "rust/laravel/evidence.json", []object{})
		}, "rust/laravel is an application"},
		"no reference": {func(_ string, list, _ object) {
			delete(list["applications"].(object)["go/laravel"].(object), "reference")
		}, "0 applications in features.json"},
		"a weakness that is not listed": {func(root string, _, _ object) {
			write(t, root, "php/other/src/Login.php", "// Deliberate: weak.")
		}, "php/other/src/Login.php has 1 comments"},
		"a second weakness in a file that is listed": {func(root string, _, _ object) {
			write(t, root, "php/other/src/Login.php", "// Deliberate: weak. Deliberate: too.")
			text(t, root, "SECURITY.md", "| `php/other/src/Login.php` | One. |\n")
		}, "SECURITY.md has 1 lines for it"},
		"a weakness that is gone": {func(root string, _, _ object) {
			text(t, root, "SECURITY.md", "| `php/other/src/Login.php` | One. |\n")
		}, "Take out what is gone"},

		"a request that reaches no route": {func(_ string, _, second object) {
			second["evidence"] = append(second["evidence"].([]object), object{"Method": "GET", "Path": "/nowhere", "Status": 404})
		}, "GET /nowhere is recorded, but reaches no route"},
		"nothing that succeeds": {func(_ string, list, second object) {
			entry(second, "CSV")["Status"] = 500
			list["applications"].(object)["php/other"].(object)["differs"] = []object{{"route": "GET /list", "case": "CSV", "what": "Status", "reason": "A test."}}
		}, "nothing that succeeds is recorded for GET /list"},
		"a refusal that is not recorded": {func(_ string, list, second object) {
			entry(second, "guest")["As"] = "agent"
			list["applications"].(object)["php/other"].(object)["differs"] = []object{{"route": "POST /teams/{team}", "case": "guest", "what": "As", "reason": "A test."}}
		}, `refuses "guest" with 401`},
		"a case twice": {func(_ string, _, second object) {
			second["evidence"] = append(second["evidence"].([]object), entry(second, "made"))
		}, `two cases with the name "made"`},
		"data that is not there": {func(_ string, list, second object) {
			entry(second, "made")["Given"] = []string{"data: others"}
			list["applications"].(object)["php/other"].(object)["differs"] = []object{{"route": "POST /teams/{team}", "case": "made", "what": "Given", "reason": "A test."}}
		}, `needs the data "others"`},

		"other refusals": {func(_ string, _, second object) {
			delete(second["routes"].([]object)[0], "refuses")
		}, `"*", refuses: "guest 401" is ""`},
		"a case that is missing": {func(_ string, _, second object) {
			second["evidence"] = slices.DeleteFunc(second["evidence"].([]object), func(entry object) bool { return entry["Case"] == "wrong" })
		}, `"wrong", missing`},
		"a case too many": {func(_ string, _, second object) {
			second["evidence"] = append(second["evidence"].([]object), object{"Case": "new", "Method": "GET", "Path": "/list", "Status": 200})
		}, `"new", extra`},
		"somebody else asks":       {set("made", "As", "admin"), `As: "agent" is "admin"`},
		"something else before":    {set("made", "Given", []string{}), `Given: "data: teams" is ""`},
		"another parameter":        {set("made", "Parameters", object{"team": "north"}), "Parameters: team"},
		"another query":            {set("made", "Query", nil), "Query: it is an object, and null here"},
		"other request headers":    {set("made", "RequestHeaders", object{"Accept": "text/html"}), "RequestHeaders: Accept"},
		"another request body":     {set("made", "RequestBody", object{"name": "Second"}), "RequestBody: name"},
		"another status":           {set("made", "Status", 201), `Status: "200" is "201"`},
		"another type":             {set("made", "Type", "text/plain"), `Type: "application/json" is "text/plain"`},
		"another header":           {inHeaders("Cache-Control", "public"), `cache-control: "no-store, private" is "public"`},
		"a header that is gone":    {set("what it takes", "Headers", object{}), "allow: the header is missing"},
		"a header too many":        {inHeaders("X-Total", "4"), "x-total: only this application"},
		"another cookie":           {inHeaders("Set-Cookie", "b=1"), "set-cookie"},
		"another redirect":         {set("moved", "Headers", object{"Location": "/newer"}), "location"},
		"a member of another type": {inBody("id", "7"), "Body: id is a number, and text here"},
		"a member too many":        {inBody("name", "x"), "it has name only here"},
		"a member that is null":    {inBody("role", nil), "role is text, and null here"},
		"another enum value":       {inBody("role", "staff"), `role: "agent" is "staff"`},
		"an id of another kind":    {inBody("key", "7"), `key: "<uuid>" is "7"`},
		"a time of another kind":   {inBody("at", "1 December"), `at: "<time>" is "1 December"`},
		"a longer list":            {inBody("tags", []string{"a", "b"}), "tags has 1 items, and 2 here"},
		"another error key":        {set("wrong", "Body", object{"message": "No.", "errors": object{"title": []string{"No."}}}), "errors has no name here"},
		"another CSV":              {set("CSV", "Body", "id;name\n1;First\n"), `"id,name" is "id;name"`},
		"another event":            {set("events", "Body", "event: slot\ndata: {\"places\":4}\n\n"), "data has no free here"},

		"a difference that is gone": {func(_ string, list, _ object) {
			list["applications"].(object)["php/other"].(object)["differs"] = []object{{"route": "GET /list", "case": "CSV", "what": "Status", "reason": "A test."}}
		}, `differs in "Status", but it does not`},
		"a difference without a reason": {differs(object{"route": "POST /teams/{team}", "case": "wrong", "what": "Status", "reason": ""},
			object{"route": "POST /teams/{team}", "case": "*", "what": "Status", "reason": "A test."}), "or it gives no reason"},
	} {
		t.Run(name, func(t *testing.T) {
			problems := two(t, test.change)
			if len(problems) != 1 || !strings.Contains(problems[0], test.want) {
				t.Errorf("got %q, want only one with %q", problems, test.want)
			}
		})
	}

	t.Run("a difference with a reason", func(t *testing.T) {
		if problems := two(t, differs(object{"route": "POST /teams/{team}", "case": "wrong", "what": "Status", "reason": "A test."})); len(problems) > 0 {
			t.Errorf("the difference is stated, but the check says: %q", problems)
		}
	})
	t.Run("a shared route that is missing", func(t *testing.T) {
		problems := two(t, func(_ string, _, second object) { second["routes"] = second["routes"].([]object)[:3] })
		if !slices.ContainsFunc(problems, func(problem string) bool { return strings.Contains(problem, "php/other has no route GET /live") }) {
			t.Errorf("got %q", problems)
		}
	})
}

func text(t *testing.T, root, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAnOldPage(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go/one/routes.json", []object{{"methods": []string{"GET"}, "uri": "/a"}})
	write(t, root, "go/one/evidence.json", []object{{"Method": "GET", "Path": "/a", "Status": 200}})
	write(t, root, "helpdesk.json", object{})
	write(t, root, "features.json", object{
		"applications":  object{"go/one": object{"name": "One", "reference": true}},
		"shared_routes": []string{"GET /a"},
		"features": []object{{"id": "a", "group": "G", "sentence": "A.", "shared": true, "affects_api": true,
			"applications": object{"go/one": object{"routes": []string{"GET /a"}}}}},
	})
	repository, err := read(root)
	if err != nil {
		t.Fatal(err)
	}
	if problems := repository.check(); len(problems) != 1 || !strings.Contains(problems[0], "make features") {
		t.Errorf("got %q, want only the page", problems)
	}
}
