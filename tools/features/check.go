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
		r.checkCoverage(r.applications[folder], add)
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
	own, unfinished := r.list.Applications[a.folder].FrameworkRoutes, r.list.Applications[a.folder].Unfinished
	for _, route := range a.routes {
		shared, framework := slices.Contains(r.list.SharedRoutes, route), slices.Contains(own, route)
		switch {
		case shared && framework:
			add("%s: %s is both in shared_routes and in framework_routes. Take it out of one.", a.folder, route)
		case !shared && !framework:
			add("%s: %s is in neither list of features.json. Add it to shared_routes when any framework could have it, or else to framework_routes.", a.folder, route)
		}
		a.checkAnswers(route, unfinished, add)
	}
	for _, route := range slices.Sorted(maps.Keys(a.recorded)) {
		if !slices.Contains(a.routes, route) && !slices.ContainsFunc(r.list.Features, func(f feature) bool {
			return slices.Contains(f.Applications[a.folder].Routes, route)
		}) {
			add("%s: a request to %s is recorded, but reaches no route. Mend its path, or name it in the feature that it shows.", a.folder, route)
		}
	}
	for _, route := range r.list.SharedRoutes {
		if !unfinished && !slices.Contains(a.routes, route) {
			add("%s has no route %s, which every application needs. Write it there, or take it out of shared_routes.", a.folder, route)
		}
	}
	for _, route := range own {
		if !slices.Contains(a.routes, route) {
			add("%s has no route %s, but framework_routes names it. Take it out.", a.folder, route)
		}
	}
}

// checkAnswers wants an answer that succeeds, and one for everybody the route refuses.
// Of an unfinished application it wants any answer, because the others may come in a later run.
func (a application) checkAnswers(route string, unfinished bool, add func(string, ...any)) {
	recorded, refuses := a.recorded[route], a.refuses[route]
	if len(recorded) == 0 {
		add("%s: nothing is recorded for %s. Send it a request in the tests and run `make record`.", a.folder, route)

		return
	}
	everybody := slices.ContainsFunc(refuses, func(refusal refusal) bool { return refusal.Who == "everybody" })
	if !unfinished && !everybody && !slices.ContainsFunc(recorded, func(answer answer) bool { return answer.Status < 400 }) {
		add("%s: nothing that succeeds is recorded for %s. Send it such a request.", a.folder, route)
	}
	for _, refusal := range refuses {
		if !unfinished && !slices.ContainsFunc(recorded, func(answer answer) bool { return answer.Status == refusal.Status && isRefused(answer.As, refusal.Who) }) {
			add("%s: %s refuses %q with %d, but no such answer is recorded. Send it such a request.", a.folder, route, refusal.Who, refusal.Status)
		}
	}
	for _, answer := range recorded {
		for _, refusal := range refuses {
			if gotPast(answer, refusal) {
				add("%s: %s refuses %q with %d, but %q was sent as %q and got %d. Record who really sent it, or mend \"refuses\".", a.folder, route, refusal.Who, refusal.Status, answer.Case, answer.As, answer.Status)
			}
		}
	}
	cases := map[string]bool{}
	for _, answer := range recorded {
		if name := answer.name(); cases[name] {
			add("%s: %s has two cases with the name %q. Rename one.", a.folder, route, answer.Case)
		} else {
			cases[name] = true
		}
	}
}

// isRefused tells whether somebody is of the kind that a route turns away. The
// kinds that say nothing about a person, such as "too often", fit everybody.
func isRefused(as, who string) bool {
	limited := strings.Contains(as, "without scopes") || strings.Contains(as, "only for")
	role, others := strings.CutPrefix(who, "not ")
	switch {
	case who == "without scopes":
		return limited
	case others:
		return as != "guest" && !limited && !strings.Contains(as, role)
	case who == "signed in":
		return as != "guest"
	case who == "guest" || who == "customer":
		return strings.HasPrefix(as, who) && !limited
	default:
		return true
	}
}

// gotPast finds an answer that somebody the route turns away cannot get. Then
// As is wrong, or the route does not do what it says. A guest gets nothing but
// the refusal, or is sent to sign in. Others may fail earlier, in another way.
func gotPast(answer answer, by refusal) bool {
	switch by.Who {
	case "guest":
		return answer.As == "guest" && answer.Status != by.Status && (answer.Status < 300 || answer.Status >= 400)
	case "without scopes":
		// With "only for", the scope may be the right one.
		return strings.Contains(answer.As, "without scopes") && answer.Status < 300
	case "without key", "too often", "everybody", "signed in":
		// These depend on more than who asks. A suspended person is signed in, and may sign in as another.
		return false
	default:
		return answer.As != "" && isRefused(answer.As, by.Who) && answer.Status < 300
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
			if !found && r.list.Applications[folder].Unfinished {
				continue
			}
			if !found || (len(shown.Routes) == 0) == (shown.None == "") {
				add("%s says nothing, or two things, about %s. Give it \"routes\" that show it, or the reason in \"none\".", feature.ID, folder)

				continue
			}
			for _, route := range shown.Routes {
				routed := slices.Contains(r.applications[folder].routes, route)
				if !routed && !hasKey(r.applications[folder].recorded, route) {
					add("%s names %s, which %s does not have.", feature.ID, route, folder)
				}
				if feature.Shared && routed && !slices.Contains(r.list.SharedRoutes, route) {
					add("%s is shared, but %s is not a shared route. Show it with one, or make the feature the framework's own.", feature.ID, route)
				}
			}
			if len(shown.Routes) > 0 && !feature.AffectsAPI {
				add("%s has routes in %s, so affects_api has to be true.", feature.ID, folder)
			}
		}
	}
}

// skipped are folders that hold code of others, or none.
var skipped = []string{".git", "vendor", "node_modules", "target", "storage"}

// checkDeliberate wants each weakness that is there on purpose in SECURITY.md.
func (r repository) checkDeliberate(add func(string, ...any)) {
	page, _ := os.ReadFile(filepath.Join(r.root, "SECURITY.md"))
	listed, found := map[string]int{}, map[string]int{}
	for line := range strings.Lines(string(page)) {
		if cell, isRow := strings.CutPrefix(line, "| `"); isRow {
			name, _, _ := strings.Cut(cell, "`")
			listed[name]++
		}
	}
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
			if count := bytes.Count(content, []byte("Deliberate:")); err == nil && count > 0 {
				found[filepath.ToSlash(name)] = count
			}

			return nil
		})
	}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		if found[name] > listed[name] {
			add("%s has %d comments that start with Deliberate:, but SECURITY.md has %d lines for it. Add what is missing.", name, found[name], listed[name])
		}
	}
	for _, name := range slices.Sorted(maps.Keys(listed)) {
		if listed[name] > found[name] {
			add("SECURITY.md has %d lines for %s, which has %d comments that start with Deliberate:. Take out what is gone.", listed[name], name, found[name])
		}
	}
}

func hasKey[V any](m map[string]V, key string) bool {
	_, found := m[key]

	return found
}
