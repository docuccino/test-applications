package main

import (
	"cmp"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
)

// A surface is one package of a framework in surface.json, which the
// application records: its version, the pages of its docs, and its parts.
type surface struct {
	Package string   `json:"package"`
	Version string   `json:"version"`
	Pages   []string `json:"pages"`
	Parts   []string `json:"parts"`
}

// A coverage is coverage.json of one application: what somebody found when they
// read the surface.
type coverage struct {
	// Looked has the version of each package at the last look, and its date.
	Looked map[string]look `json:"looked"`
	Rows   []row           `json:"rows"`
}

type look struct {
	Version string `json:"version"`
	On      string `json:"on"`
}

// A row says where some pages and parts are shown, or why they do not matter to
// an API. Missing is what no route shows yet.
type row struct {
	Package  string   `json:"package"`
	Of       []string `json:"of"`
	Features []string `json:"features,omitempty"`
	None     string   `json:"none,omitempty"`
	Missing  []string `json:"missing,omitempty"`
}

// readCoverage leaves both empty when their file is not there yet.
func (a *application) readCoverage(root string) error {
	for name, into := range map[string]any{"surface.json": &a.surface, "coverage.json": &a.coverage} {
		if err := decode(filepath.Join(root, a.folder, name), into, true); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}

	return nil
}

// unread are the pages and parts without a row.
func (a application) unread() []string {
	var all []string
	for _, surface := range a.surface {
		for _, name := range slices.Concat(surface.Pages, surface.Parts) {
			if !slices.ContainsFunc(a.coverage.Rows, func(row row) bool { return row.Package == surface.Package && slices.Contains(row.Of, name) }) {
				all = append(all, surface.Package+" "+name)
			}
		}
	}

	return all
}

func (r repository) checkCoverage(a application, add func(string, ...any)) {
	if !r.list.Applications[a.folder].Unfinished {
		if len(a.surface) == 0 {
			add("%s/surface.json has nothing. Let `make record` write the pages and parts of its framework there.", a.folder)
		}
		for _, name := range a.unread() {
			add("%s/coverage.json has no row for %s. Read it, and say which features show it, why it does not matter, or what is missing.", a.folder, name)
		}
		for _, surface := range a.surface {
			if last := a.coverage.Looked[surface.Package]; last.Version != surface.Version || last.On == "" {
				add("%s uses %s %s, but the last look was at %s. Do what the skill check-coverage says, then change \"looked\" in coverage.json.",
					a.folder, surface.Package, surface.Version, cmp.Or(last.Version, "nothing"))
			}
		}
	}

	seen := map[string]bool{}
	for _, row := range a.coverage.Rows {
		at := slices.IndexFunc(a.surface, func(s surface) bool { return s.Package == row.Package })
		for _, name := range row.Of {
			if at < 0 || !slices.Contains(a.surface[at].Pages, name) && !slices.Contains(a.surface[at].Parts, name) {
				add("%s/coverage.json has a row for %s %s, which is not in surface.json. Take it out.", a.folder, row.Package, name)
			}
			if seen[row.Package+" "+name] {
				add("%s/coverage.json has two rows for %s %s. Make them one.", a.folder, row.Package, name)
			}
			seen[row.Package+" "+name] = true
		}
		shown := len(row.Features)+len(row.Missing) > 0
		if len(row.Of) == 0 || shown == (row.None != "") {
			add("%s/coverage.json: the row for %q says nothing, or two things. Give it \"features\" or \"missing\", or else the reason in \"none\".", a.folder, row.Of)
		}
		for _, id := range row.Features {
			if !slices.ContainsFunc(r.list.Features, func(f feature) bool { return f.ID == id }) {
				add("%s/coverage.json names the feature %s, which features.json does not have.", a.folder, id)
			}
		}
	}
}
