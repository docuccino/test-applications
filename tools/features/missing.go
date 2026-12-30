package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// readFor reads the reference and one other application, of which nothing has to
// be there yet.
func readFor(root, folder string) (repository, error) {
	r := repository{root: root, applications: map[string]application{}}
	if err := decode(filepath.Join(root, "features.json"), &r.list, true); err != nil {
		return r, err
	}
	for name, entry := range r.list.Applications {
		if !entry.Reference && name != folder {
			continue
		}
		application, err := readApplication(root, name)
		if err != nil && (entry.Reference || !errors.Is(err, fs.ErrNotExist)) {
			return r, err
		}
		r.applications[name] = application
	}
	if !hasKey(r.applications, folder) {
		r.applications[folder] = application{folder: folder}
	}

	return r, nil
}

// A todo is one case of the reference, with what is still wrong with it.
type todo struct {
	run, route, name string
	wrong            []disagreement
}

// numbered finds the number of a part that starts several applications.
var numbered = regexp.MustCompile(` \d+$`)

// todos are all the cases that an application has to answer as the reference does.
func (r repository) todos(reference, other application) []todo {
	allowed := r.list.Applications[other.folder].Differs
	wrong := map[string][]disagreement{}
	for _, d := range r.disagreements(reference, other) {
		if !slices.ContainsFunc(allowed, d.isAllowed) {
			wrong[d.route+" "+d.name] = append(wrong[d.route+" "+d.name], d)
		}
	}
	var all []todo
	for _, route := range r.compared() {
		cases := byCase(reference.recorded[route])
		for _, name := range slices.Sorted(maps.Keys(cases)) {
			all = append(all, todo{numbered.ReplaceAllString(cases[name].Run, ""), route, name, wrong[route+" "+name]})
		}
	}

	return all
}

// missing prints what an application still lacks. With a run it prints only what
// is wrong there, and tells whether that run is done.
func (r repository) missing(to io.Writer, folder, run string) (done bool, err error) {
	say := func(format string, values ...any) { fmt.Fprintf(to, format+"\n", values...) }
	other := r.applications[folder]
	var reference application
	for name, application := range r.applications {
		if r.list.Applications[name].Reference {
			reference = application
		}
	}
	var todos []todo
	if folder != reference.folder {
		todos = r.todos(reference, other)
	}
	var runs []string
	for _, name := range reference.runs {
		name = numbered.ReplaceAllString(name, "")
		if !slices.Contains(runs, name) && slices.ContainsFunc(todos, func(t todo) bool { return t.run == name }) {
			runs = append(runs, name)
		}
	}
	if run != "" {
		if !slices.Contains(runs, run) {
			return false, fmt.Errorf("no run %q has a shared request. These have: %s", run, strings.Join(runs, ", "))
		}

		return r.missingOf(say, other, run, todos), nil
	}

	total, next := 0, ""
	for _, name := range runs {
		right, all := 0, 0
		for _, todo := range todos {
			if todo.run == name {
				all++
				if len(todo.wrong) == 0 {
					right++
				}
			}
		}
		if name == runs[0] {
			say("Shared requests of %s that %s answers the same, by run:", reference.folder, folder)
		}
		say("  %-24s %3d of %3d", name, right, all)
		total += right
		if right < all {
			next = cmp.Or(next, name)
		}
	}
	if len(todos) > 0 {
		say("  %-24s %3d of %3d\n", "all", total, len(todos))
	}

	var routes, features, marked []string
	for _, route := range r.list.SharedRoutes {
		if !slices.Contains(other.routes, route) {
			routes = append(routes, route)
		}
	}
	for _, feature := range r.list.Features {
		if !hasKey(feature.Applications, folder) {
			features = append(features, feature.ID)
		}
	}
	for _, row := range other.coverage.Rows {
		for _, what := range row.Missing {
			marked = append(marked, fmt.Sprintf("%s (%s)", what, strings.Join(row.Of, ", ")))
		}
	}
	list := func(what string, of int, names []string) {
		say("%s: %d of %d.", what, len(names), of)
		for _, name := range names {
			say("  %s", name)
		}
	}
	list("Shared routes that it does not have", len(r.list.SharedRoutes), routes)
	list("Features that say nothing about it in features.json", len(r.list.Features), features)
	pages := 0
	for _, surface := range other.surface {
		pages += len(surface.Pages) + len(surface.Parts)
	}
	list("Pages and parts of its framework without a row in coverage.json", pages, other.unread())
	say("Marked as missing in coverage.json: %d.", len(marked))
	for _, name := range marked {
		say("  %s", name)
	}
	if next != "" {
		say("\nThe first run that is not done: make missing APP=%s RUN=%q", folder, next)
	}

	return true, nil
}

func (r repository) missingOf(say func(string, ...any), other application, run string, todos []todo) bool {
	done := true
	for _, todo := range todos {
		if todo.run != run || len(todo.wrong) == 0 {
			continue
		}
		done = false
		if !slices.Contains(other.routes, todo.route) && slices.Contains(r.list.SharedRoutes, todo.route) {
			say("%s, %q: there is no such route.", todo.route, todo.name)

			continue
		}
		for _, d := range todo.wrong {
			say("%s, %q, %s: %s", d.route, d.name, d.what, d.detail)
		}
	}
	if done {
		say("%s answers every shared request of the run %q the same.", other.folder, run)
	}

	return done
}
