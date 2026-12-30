package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func TestSurfaceIsOfTheVersionsInUse(t *testing.T) {
	all, err := surface()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range all {
		if len(m.Pages) < 10 || !slices.Contains(m.Parts, ".") {
			t.Errorf("%s has %d pages and the parts %q. It keeps them somewhere else now, so mend surface().", m.Package, len(m.Pages), m.Parts)
		}
	}
	written, _ := os.ReadFile("surface.json")
	if !bytes.Equal(written, encode(all)) {
		t.Error("surface.json is not of the versions in go.mod. Run `make record`, then do what the skill check-coverage says.")
	}
}

func TestSince(t *testing.T) {
	const changes = "# Changes\n\n## [v0.2.0](https://example.com) - 2026-12-02\n\n- New.\n\n## v0.1.0\n\n- Old.\n"
	const news = "# Changes\n\n## [v0.2.0](https://example.com) - 2026-12-02\n\n- New.\n\n"
	for version, want := range map[string]string{"v0.1.0": news, "v0.2.0": "# Changes\n\n", "v0.0.9": changes, "": changes} {
		if got := since(changes, version); got != want {
			t.Errorf("since %q: got %q, want %q", version, got, want)
		}
	}
}

// TestUnused looks for one name that the application uses and one that it does not.
func TestUnused(t *testing.T) {
	all, err := surface()
	if err != nil {
		t.Fatal(err)
	}
	named, err := names(".")
	if err != nil {
		t.Fatal(err)
	}
	exported, err := exports(all[0].dir + "/web")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"NoContent", "NewRequest"} {
		if !slices.ContainsFunc(exported, func(e export) bool { return e.last == name }) {
			t.Errorf("web exports %s, but it was not found", name)
		}
	}
	if !named["NoContent"] || named["NewRequest"] {
		t.Error("the application uses web.NoContent and not web.NewRequest, but names says something else")
	}
}
