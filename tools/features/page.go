package main

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (r repository) write() error {
	for _, folder := range slices.Sorted(maps.Keys(r.applications)) {
		if err := os.WriteFile(filepath.Join(r.root, folder, "FEATURES.md"), []byte(r.page(folder)), 0o644); err != nil {
			return err
		}
	}

	return nil
}

// page is FEATURES.md of one application.
func (r repository) page(folder string) string {
	var b strings.Builder
	application, entry := r.applications[folder], r.list.Applications[folder]
	answers := 0
	for _, recorded := range application.recorded {
		answers += len(recorded)
	}
	fmt.Fprintf(&b, `# What %s shows

Made from [features.json](../../features.json) by `+"`make features`"+`. Do not change it here.

%d routes, counted by method, and %d recorded answers. Of the routes, %d are shared: every application of this
repository has them and answers them the same. The other %d show what %s does its own way.

"Shared" says whether every application should have the feature. "In the API" says whether it can change what a
client sends or gets.
`, entry.Name, len(application.routes), answers, len(application.routes)-len(entry.FrameworkRoutes), len(entry.FrameworkRoutes), entry.Name)

	if entry.Unfinished {
		b.WriteString("\nThis application is not finished. `make missing APP=" + folder + "` says what it lacks.\n")
	}

	group := ""
	for _, feature := range r.list.Features {
		if feature.Group != group {
			group = feature.Group
			fmt.Fprintf(&b, "\n## %s\n\n| Feature | Shared | In the API | Shown by |\n|---|---|---|---|\n", group)
		}
		shown := feature.Applications[folder]
		by := "Not shown. " + shown.None
		if !hasKey(feature.Applications, folder) {
			by = "Not yet."
		}
		if len(shown.Routes) > 0 {
			by = "`" + strings.Join(shown.Routes, "`<br>`") + "`"
		}
		fmt.Fprintf(&b, "| **%s**: %s | %s | %s | %s |\n", feature.ID, feature.Sentence, yes(feature.Shared), yes(feature.AffectsAPI), by)
	}

	fmt.Fprintf(&b, "\n## Routes that only %s has\n\n", entry.Name)
	for _, route := range entry.FrameworkRoutes {
		fmt.Fprintf(&b, "- `%s`\n", route)
	}

	return b.String()
}

func yes(value bool) string {
	if value {
		return "yes"
	}

	return "no"
}
