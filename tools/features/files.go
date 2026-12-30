package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// A list is features.json.
type list struct {
	About string `json:"about"`
	// Applications are known by their folder, such as go/laravel.
	Applications map[string]entry `json:"applications"`
	// SharedRoutes are in every application, whatever it is written in.
	SharedRoutes []string  `json:"shared_routes"`
	Features     []feature `json:"features"`
}

type entry struct {
	Name            string   `json:"name"`
	FrameworkRoutes []string `json:"framework_routes"`
}

type feature struct {
	ID           string           `json:"id"`
	Group        string           `json:"group"`
	Sentence     string           `json:"sentence"`
	Shared       bool             `json:"shared"`
	AffectsAPI   bool             `json:"affects_api"`
	Applications map[string]shown `json:"applications"`
}

// shown is either the routes that show a feature, or why no route does.
type shown struct {
	Routes []string `json:"routes,omitempty"`
	None   string   `json:"none,omitempty"`
}

// An application is what one folder recorded.
type application struct {
	folder string
	routes []string
	// recorded has the answers of each route.
	recorded map[string][]answer
}

// An answer is one request of evidence.json and what came back.
type answer struct {
	Case, Method, Path string
	Status             int
	Type               string
	Body               any
}

type repository struct {
	root         string
	list         list
	applications map[string]application
}

// anyMethod is the method of a route that answers all of them.
const anyMethod = "ANY"

func read(root string) (repository, error) {
	r := repository{root: root, applications: map[string]application{}}
	if err := decode(filepath.Join(root, "features.json"), &r.list, true); err != nil {
		return r, err
	}
	for _, folder := range slices.Sorted(maps.Keys(r.list.Applications)) {
		application, err := readApplication(root, folder)
		if err != nil {
			return r, err
		}
		r.applications[folder] = application
	}

	return r, nil
}

func readApplication(root, folder string) (application, error) {
	a := application{folder: folder, recorded: map[string][]answer{}}
	var routes []struct {
		Methods []string `json:"methods"`
		URI     string   `json:"uri"`
	}
	if err := decode(filepath.Join(root, folder, "routes.json"), &routes, false); err != nil {
		return a, err
	}
	for _, route := range routes {
		if len(route.Methods) == 0 {
			route.Methods = []string{anyMethod}
		}
		for _, method := range route.Methods {
			if method != "HEAD" {
				a.routes = append(a.routes, method+" "+plain(route.URI))
			}
		}
	}

	var answers []answer
	if err := decode(filepath.Join(root, folder, "evidence.json"), &answers, false); err != nil {
		return a, err
	}
	for _, answer := range answers {
		route := answer.Method + " " + plain(answer.Path)
		if every := anyMethod + " " + plain(answer.Path); slices.Contains(a.routes, every) {
			route = every
		}
		a.recorded[route] = append(a.recorded[route], answer)
	}

	return a, nil
}

var parameter = regexp.MustCompile(`\{(\w+)[^}]*\}`)

// plain writes a path the way every framework can: {team:slug}, {month?} and
// {path...} are {team}, {month} and {path}.
func plain(path string) string {
	return parameter.ReplaceAllString(path, "{$1}")
}

func decode(path string, into any, strict bool) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("%w\nRecord the application first: `make record` in its folder", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	if strict {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	return nil
}
