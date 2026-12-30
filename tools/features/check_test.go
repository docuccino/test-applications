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

// two writes a repository with two applications in different languages, whose
// frameworks spell parameters differently. change may spoil it.
func two(t *testing.T, change func(root string, list, second object)) []string {
	t.Helper()
	root := t.TempDir()
	list := object{
		"about": "A test.",
		"applications": object{
			"go/laravel": object{"name": "One", "framework_routes": []string{"GET /own/{path}"}},
			"php/other":  object{"name": "Two", "framework_routes": []string{}},
		},
		"shared_routes": []string{"GET /teams/{team}", "ANY /old"},
		"features": []object{
			{"id": "teams", "group": "G", "sentence": "Teams.", "shared": true, "affects_api": true, "applications": object{
				"go/laravel": object{"routes": []string{"GET /teams/{team}"}}, "php/other": object{"routes": []string{"GET /teams/{team}"}},
			}},
			{"id": "own", "group": "G", "sentence": "Own.", "shared": false, "affects_api": true, "applications": object{
				"go/laravel": object{"routes": []string{"GET /own/{path}"}}, "php/other": object{"none": "It has no such thing."},
			}},
		},
	}
	team := func(id any) object {
		return object{"Case": "one", "Method": "GET", "Path": "/teams/{team}", "Status": 200, "Type": "application/json; charset=utf-8", "Body": object{"id": id, "tags": []string{"a"}}}
	}
	old := object{"Case": "moved", "Method": "GET", "Path": "/old", "Status": 301, "Type": "", "Body": nil}
	write(t, root, "go/laravel/routes.json", []object{
		{"methods": []string{"GET", "HEAD"}, "uri": "/teams/{team:slug}"}, {"methods": []string{}, "uri": "/old"}, {"methods": []string{"GET"}, "uri": "/own/{path...}"},
	})
	write(t, root, "go/laravel/evidence.json", []object{team(1), old, {"Case": "own", "Method": "GET", "Path": "/own/{path...}", "Status": 200}})
	second := object{
		"routes":   []object{{"methods": []string{"GET"}, "uri": "/teams/{team}"}, {"methods": []string{}, "uri": "/old"}},
		"evidence": []object{team(7), old},
	}
	if change != nil {
		change(root, list, second)
	}
	write(t, root, "php/other/routes.json", second["routes"])
	write(t, root, "php/other/evidence.json", second["evidence"])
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

func TestWhatIsWrong(t *testing.T) {
	first := func(list object) object { return list["features"].([]object)[0] }
	for name, test := range map[string]struct {
		change func(root string, list, second object)
		want   string
	}{
		"a route in no list": {func(_ string, _, second object) {
			second["routes"] = append(second["routes"].([]object), object{"methods": []string{"POST"}, "uri": "/new"})
		}, "POST /new is in neither list"},
		"a route without a recording": {func(_ string, _, second object) {
			second["evidence"] = second["evidence"].([]object)[:1]
		}, "nothing is recorded for ANY /old"},
		"a shared route that is missing": {func(_ string, _, second object) {
			second["routes"] = second["routes"].([]object)[:1]
		}, "php/other has no route ANY /old"},
		"a framework route that is missing": {func(_ string, list, _ object) {
			list["applications"].(object)["php/other"] = object{"name": "Two", "framework_routes": []string{"GET /gone"}}
		}, "php/other has no route GET /gone"},
		"a route in both lists": {func(_ string, list, _ object) {
			list["shared_routes"] = append(list["shared_routes"].([]string), "GET /own/{path}")
		}, "is both in shared_routes and in framework_routes"},
		"a feature that names no route": {func(_ string, list, _ object) {
			first(list)["applications"].(object)["php/other"] = object{"routes": []string{"GET /gone"}}
		}, "teams names GET /gone"},
		"a feature that forgets an application": {func(_ string, list, _ object) {
			delete(first(list)["applications"].(object), "php/other")
		}, "teams says nothing, or two things, about php/other"},
		"a shared feature on a framework route": {func(_ string, list, _ object) {
			first(list)["applications"].(object)["go/laravel"] = object{"routes": []string{"GET /own/{path}"}}
		}, "is not a shared route"},
		"a feature twice": {func(_ string, list, _ object) {
			list["features"] = append(list["features"].([]object), first(list))
		}, "Two features have the id teams"},
		"an application that is not listed": {func(root string, _, _ object) {
			write(t, root, "rust/laravel/evidence.json", []object{})
		}, "rust/laravel is an application"},
		"a weakness that is not listed": {func(root string, _, _ object) {
			write(t, root, "php/other/src/Login.php", "// Deliberate: weak.")
		}, "php/other/src/Login.php has a comment that starts with Deliberate:"},
		"another status": {func(_ string, _, second object) {
			second["evidence"].([]object)[0]["Status"] = 201
		}, "The status is 200 and 201"},
		"another type": {func(_ string, _, second object) {
			second["evidence"].([]object)[0]["Type"] = "text/plain"
		}, `The type is "application/json" and "text/plain"`},
		"another type of field": {func(_ string, _, second object) {
			second["evidence"].([]object)[0]["Body"].(object)["id"] = "7"
		}, "The body.id is a number and text"},
		"a field too many": {func(_ string, _, second object) {
			second["evidence"].([]object)[0]["Body"].(object)["name"] = "x"
		}, "The body has name only in the second"},
		"another case": {func(_ string, _, second object) {
			second["evidence"].([]object)[0]["Case"] = "two"
		}, `php/other has not recorded GET /teams/{team}, "GET one"`},
	} {
		t.Run(name, func(t *testing.T) {
			problems := two(t, test.change)
			if !slices.ContainsFunc(problems, func(problem string) bool { return strings.Contains(problem, test.want) }) {
				t.Errorf("got %q, want one with %q", problems, test.want)
			}
		})
	}
}

func TestAnOldPage(t *testing.T) {
	root := t.TempDir()
	write(t, root, "go/one/routes.json", []object{{"methods": []string{"GET"}, "uri": "/a"}})
	write(t, root, "go/one/evidence.json", []object{{"Method": "GET", "Path": "/a", "Status": 200}})
	write(t, root, "features.json", object{
		"applications":  object{"go/one": object{"name": "One"}},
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
