package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// check returns what is wrong, each with what to do about it.
func (r repository) check() []string {
	var problems []string
	add := func(format string, values ...any) { problems = append(problems, fmt.Sprintf(format, values...)) }

	if len(r.list.Applications) == 0 || len(r.list.Features) == 0 {
		add("features.json has no applications or no features, so nothing would be checked.")
	}
	r.checkFolders(add)
	for _, folder := range slices.Sorted(maps.Keys(r.applications)) {
		r.checkRoutes(r.applications[folder], add)
	}
	r.checkFeatures(add)
	r.checkAgreement(add)
	r.checkDeliberate(add)

	for _, folder := range slices.Sorted(maps.Keys(r.applications)) {
		page, _ := os.ReadFile(filepath.Join(r.root, folder, "FEATURES.md"))
		if string(page) != r.page(folder) {
			add("%s/FEATURES.md is not what features.json says. Run `make features`.", folder)
		}
	}

	return problems
}

// checkFolders finds applications that features.json does not know.
func (r repository) checkFolders(add func(string, ...any)) {
	files, _ := filepath.Glob(filepath.Join(r.root, "*", "*", "evidence.json"))
	for _, file := range files {
		folder, err := filepath.Rel(r.root, filepath.Dir(file))
		if err != nil {
			continue
		}
		if folder = filepath.ToSlash(folder); !hasKey(r.list.Applications, folder) {
			add("%s is an application, but features.json does not have it. Add it to \"applications\".", folder)
		}
	}
}

func (r repository) checkRoutes(a application, add func(string, ...any)) {
	if len(a.routes) == 0 {
		add("%s/routes.json has no routes.", a.folder)
	}
	own := r.list.Applications[a.folder].FrameworkRoutes
	for _, route := range a.routes {
		shared, framework := slices.Contains(r.list.SharedRoutes, route), slices.Contains(own, route)
		switch {
		case shared && framework:
			add("%s: %s is both in shared_routes and in framework_routes. Take it out of one.", a.folder, route)
		case !shared && !framework:
			add("%s: %s is in neither list of features.json. Add it to shared_routes when any framework could have it, or else to framework_routes.", a.folder, route)
		}
		if len(a.recorded[route]) == 0 {
			add("%s: nothing is recorded for %s. Send it a request in the tests and run `make record`.", a.folder, route)
		}
	}
	for _, route := range r.list.SharedRoutes {
		if !slices.Contains(a.routes, route) {
			add("%s has no route %s, which every application needs. Write it there, or take it out of shared_routes.", a.folder, route)
		}
	}
	for _, route := range own {
		if !slices.Contains(a.routes, route) {
			add("%s has no route %s, but framework_routes names it. Take it out.", a.folder, route)
		}
	}
}

func (r repository) checkFeatures(add func(string, ...any)) {
	seen := map[string]bool{}
	for _, feature := range r.list.Features {
		if feature.ID == "" || feature.Sentence == "" || feature.Group == "" {
			add("The feature %q needs an id, a group and a sentence.", feature.ID)
		}
		if seen[feature.ID] {
			add("Two features have the id %s. Rename one.", feature.ID)
		}
		seen[feature.ID] = true

		for _, folder := range slices.Sorted(maps.Keys(feature.Applications)) {
			if !hasKey(r.applications, folder) {
				add("%s names the application %s, which does not exist.", feature.ID, folder)
			}
		}
		for _, folder := range slices.Sorted(maps.Keys(r.applications)) {
			shown, found := feature.Applications[folder]
			if !found || (len(shown.Routes) == 0) == (shown.None == "") {
				add("%s says nothing, or two things, about %s. Give it \"routes\" that show it, or the reason in \"none\".", feature.ID, folder)

				continue
			}
			for _, route := range shown.Routes {
				if !slices.Contains(r.applications[folder].routes, route) {
					add("%s names %s, which %s does not have.", feature.ID, route, folder)
				}
				if feature.Shared && !slices.Contains(r.list.SharedRoutes, route) {
					add("%s is shared, but %s is not a shared route. Show it with one, or make the feature the framework's own.", feature.ID, route)
				}
			}
			if len(shown.Routes) > 0 && !feature.AffectsAPI {
				add("%s has routes in %s, so affects_api has to be true.", feature.ID, folder)
			}
		}
	}
}

// checkAgreement compares what the applications answered to the same request.
// Values may differ, such as ids. Status, media type and fields may not.
func (r repository) checkAgreement(add func(string, ...any)) {
	folders := slices.Sorted(maps.Keys(r.applications))
	if len(folders) < 2 {
		return
	}
	first := r.applications[folders[0]]
	for _, folder := range folders[1:] {
		other := r.applications[folder]
		for _, route := range r.list.SharedRoutes {
			want, got := byCase(first.recorded[route]), byCase(other.recorded[route])
			for _, name := range slices.Sorted(maps.Keys(want)) {
				if !hasKey(got, name) {
					add("%s has not recorded %s, %q, as %s has.", folder, route, name, first.folder)

					continue
				}
				if difference := differ(want[name], got[name]); difference != "" {
					add("%s, %q: %s and %s do not agree. %s", route, name, first.folder, folder, difference)
				}
			}
			for _, name := range slices.Sorted(maps.Keys(got)) {
				if !hasKey(want, name) {
					add("%s has not recorded %s, %q, as %s has.", first.folder, route, name, folder)
				}
			}
		}
	}
}

// skipped are folders that hold code of others, or none.
var skipped = []string{".git", "vendor", "node_modules", "target", "storage"}

// checkDeliberate wants each weakness that is there on purpose in SECURITY.md.
func (r repository) checkDeliberate(add func(string, ...any)) {
	page, _ := os.ReadFile(filepath.Join(r.root, "SECURITY.md"))
	for folder := range r.applications {
		_ = filepath.WalkDir(filepath.Join(r.root, folder), func(path string, file fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if file.IsDir() {
				if slices.Contains(skipped, file.Name()) {
					return filepath.SkipDir
				}

				return nil
			}
			content, err := os.ReadFile(path)
			name, _ := filepath.Rel(r.root, path)
			if name = filepath.ToSlash(name); err == nil && bytes.Contains(content, []byte("Deliberate:")) && !bytes.Contains(page, []byte(name)) {
				add("%s has a comment that starts with Deliberate:, but SECURITY.md does not name the file. Add it there.", name)
			}

			return nil
		})
	}
}

func byCase(answers []answer) map[string]answer {
	named := map[string]answer{}
	for _, answer := range answers {
		named[answer.Method+" "+answer.Case] = answer
	}

	return named
}

func differ(a, b answer) string {
	if a.Status != b.Status {
		return fmt.Sprintf("The status is %d and %d.", a.Status, b.Status)
	}
	if x, y := media(a.Type), media(b.Type); x != y {
		return fmt.Sprintf("The type is %q and %q.", x, y)
	}
	if strings.HasSuffix(media(a.Type), "json") {
		return differentShape(a.Body, b.Body, "The body")
	}

	return ""
}

func media(contentType string) string {
	name, _, _ := strings.Cut(contentType, ";")

	return strings.TrimSpace(name)
}

// differentShape says where two JSON values stop having the same fields and types.
func differentShape(a, b any, at string) string {
	if x, y := kind(a), kind(b); x != y {
		return fmt.Sprintf("%s is %s and %s.", at, x, y)
	}
	switch a := a.(type) {
	case map[string]any:
		b := b.(map[string]any)
		for _, key := range slices.Sorted(maps.Keys(a)) {
			if !hasKey(b, key) {
				return fmt.Sprintf("%s has %s only in the first.", at, key)
			}
			if difference := differentShape(a[key], b[key], at+"."+key); difference != "" {
				return difference
			}
		}
		for _, key := range slices.Sorted(maps.Keys(b)) {
			if !hasKey(a, key) {
				return fmt.Sprintf("%s has %s only in the second.", at, key)
			}
		}
	case []any:
		b := b.([]any)
		if len(a) != len(b) {
			return fmt.Sprintf("%s has %d and %d items.", at, len(a), len(b))
		}
		for i := range a {
			if difference := differentShape(a[i], b[i], fmt.Sprintf("%s[%d]", at, i)); difference != "" {
				return difference
			}
		}
	}

	return ""
}

func kind(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case map[string]any:
		return "an object"
	case []any:
		return "a list"
	case string:
		return "text"
	case bool:
		return "true or false"
	default:
		return "a number"
	}
}

func hasKey[V any](m map[string]V, key string) bool {
	_, found := m[key]

	return found
}
