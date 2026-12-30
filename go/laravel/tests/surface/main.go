// Command surface says what the packages of the framework offer, at the versions
// in go.mod. The skill check-coverage uses it.
//
//	go run ./tests/surface write            writes surface.json: every page and package
//	go run ./tests/surface news             prints what changed since the versions in coverage.json
//	go run ./tests/surface unused web auth  prints what these packages export and the application never names
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// modules are the packages that shape a request or an answer.
var modules = []string{"go.laravel.com", "github.com/spatie/laravel-query-builder-go"}

// A module is one entry of surface.json. Parts are its packages. "." is the root.
type module struct {
	Package string   `json:"package"`
	Version string   `json:"version"`
	Pages   []string `json:"pages"`
	Parts   []string `json:"parts"`
	dir     string
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: surface write | news | unused <part>...")
	}
	all, err := surface()
	if err != nil {
		return err
	}
	switch args[0] {
	case "write":
		return os.WriteFile("surface.json", encode(all), 0o644)
	case "news":
		return news(all)
	case "unused":
		return unused(all, args[1:])
	default:
		return fmt.Errorf("%q is not a command. Use write, news or unused", args[0])
	}
}

func surface() ([]module, error) {
	var all []module
	for _, name := range modules {
		out, err := exec.Command("go", "list", "-m", "-f", "{{.Version}}\n{{.Dir}}", name).Output()
		if err != nil {
			return nil, fmt.Errorf("go list %s: %w. Run `go mod download`", name, err)
		}
		version, dir, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		m := module{Package: name, Version: version, dir: dir}
		err = filepath.WalkDir(dir, func(file string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			relative, _ := filepath.Rel(dir, file)
			relative = filepath.ToSlash(relative)
			// Nobody can import an internal package, and those for tests are in no request.
			if entry.IsDir() && (entry.Name() == "internal" || entry.Name() == "testdata" || strings.HasSuffix(entry.Name(), "test") || relative != "." && strings.HasPrefix(entry.Name(), ".")) {
				return filepath.SkipDir
			}
			switch {
			case entry.IsDir():
			case strings.HasPrefix(relative, "docs/") && path.Ext(relative) == ".md":
				m.Pages = append(m.Pages, relative)
			case path.Ext(relative) == ".go" && !strings.HasSuffix(relative, "_test.go"):
				if part := path.Dir(relative); !slices.Contains(m.Parts, part) && !strings.HasPrefix(part, "scripts") {
					m.Parts = append(m.Parts, part)
				}
			}

			return nil
		})
		if err != nil {
			return nil, err
		}
		slices.Sort(m.Pages)
		slices.Sort(m.Parts)
		all = append(all, m)
	}

	return all, nil
}

func encode(all []module) []byte {
	var b bytes.Buffer
	encoder := json.NewEncoder(&b)
	encoder.SetIndent("", " ")
	_ = encoder.Encode(all)

	return b.Bytes()
}

// news prints the changelog of each package down to the version of the last look.
func news(all []module) error {
	var coverage struct {
		Looked map[string]struct{ Version, On string } `json:"looked"`
	}
	content, err := os.ReadFile("coverage.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(content, &coverage); err != nil {
		return fmt.Errorf("coverage.json: %w", err)
	}
	for _, m := range all {
		last := coverage.Looked[m.Package]
		if last.Version == m.Version {
			fmt.Printf("%s: nothing new since %s, looked at on %s.\n", m.Package, last.Version, last.On)

			continue
		}
		fmt.Printf("%s: from %q to %s\n\n", m.Package, last.Version, m.Version)
		changes, err := os.ReadFile(filepath.Join(m.dir, "CHANGELOG.md"))
		if err != nil {
			return err
		}
		fmt.Println(since(string(changes), last.Version))
	}

	return nil
}

// since is a changelog above the heading of a version. Without that heading it is
// all of it, because nobody can say what is new.
func since(changes, version string) string {
	at := 0
	for line := range strings.Lines(changes) {
		if words := strings.FieldsFunc(line, func(r rune) bool { return strings.ContainsRune("[]() \n", r) }); version != "" &&
			strings.HasPrefix(line, "## ") && len(words) > 1 && words[1] == version {
			return changes[:at]
		}
		at += len(line)
	}

	return changes
}

// unused prints the exported names of some parts that no file of the application
// has. A method counts as used when any method of that name is, so it can miss some.
func unused(all []module, parts []string) error {
	named, err := names(".")
	if err != nil {
		return err
	}
	if len(parts) == 0 {
		return errors.New("name the parts, as surface.json has them, such as: unused web auth validation/rule")
	}
	for _, part := range parts {
		at := slices.IndexFunc(all, func(m module) bool { return m.Package == part || slices.Contains(m.Parts, part) })
		if at < 0 {
			return fmt.Errorf("surface.json has no part %q", part)
		}
		dir := all[at].dir
		if part != all[at].Package {
			dir = filepath.Join(dir, part)
		}
		exported, err := exports(dir)
		if err != nil {
			return err
		}
		fmt.Println("# " + part)
		for _, name := range exported {
			if !named[name.last] && !slices.Contains(printing, name.last) {
				fmt.Printf("%s: %s\n", name.full, name.about)
			}
		}
	}

	return nil
}

// printing are methods that only Go itself calls.
var printing = []string{"GoString", "LogValue", "Unwrap", "String", "Error"}

type export struct{ full, last, about string }

func exports(dir string) ([]export, error) {
	files := token.NewFileSet()
	var parsed []*ast.File
	sources, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, source := range sources {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(files, source, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, file)
	}
	pkg, err := doc.NewFromFiles(files, parsed, dir)
	if err != nil {
		return nil, err
	}
	var all []export
	add := func(prefix, name, about string) {
		all = append(all, export{prefix + name, name, pkg.Synopsis(about)})
	}
	values := func(groups []*doc.Value) {
		for _, group := range groups {
			for _, name := range group.Names {
				if token.IsExported(name) {
					add("", name, group.Doc)
				}
			}
		}
	}
	values(pkg.Consts)
	values(pkg.Vars)
	for _, f := range pkg.Funcs {
		add("", f.Name, f.Doc)
	}
	for _, t := range pkg.Types {
		add("", t.Name, t.Doc)
		values(t.Consts)
		values(t.Vars)
		for _, f := range t.Funcs {
			add("", f.Name, f.Doc)
		}
		for _, f := range t.Methods {
			add(t.Name+".", f.Name, f.Doc)
		}
	}

	return all, nil
}

// names are the names that the application takes from anything else. Tests do not
// count: what only they use, no route shows.
func names(root string) (map[string]bool, error) {
	named := map[string]bool{}
	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == "tests" {
			return filepath.SkipDir
		}
		if filepath.Ext(file) != ".go" || strings.HasSuffix(file, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		ast.Inspect(parsed, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.SelectorExpr:
				named[node.Sel.Name] = true
			case *ast.KeyValueExpr:
				// A field of an option, such as MaxAge in CacheHeaders.
				if key, isName := node.Key.(*ast.Ident); isName {
					named[key.Name] = true
				}
			case *ast.FuncDecl:
				// The framework calls a method that the application writes for it.
				if node.Recv != nil {
					named[node.Name.Name] = true
				}
			}

			return true
		})

		return nil
	})

	return named, err
}
