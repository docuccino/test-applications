// Command features checks features.json against what each application of this
// repository records, and writes FEATURES.md for each of them.
//
//	go run ./features check ..
//	go run ./features write ..
//	go run ./features missing .. php/laravel [run]
//
// It knows nothing of a language or framework. It reads features.json and
// helpdesk.json at the root, and routes.json, evidence.json, surface.json and
// coverage.json of each application.
package main

import (
	"fmt"
	"os"
)

func main() {
	args := append(os.Args[1:], "", "", "", "")
	command, root, folder, run := args[0], args[1], args[2], args[3]
	var err error
	done := true
	switch {
	case command == "check" && root != "":
		done, err = check(root)
	case command == "write" && root != "":
		var r repository
		if r, err = read(root); err == nil {
			err = r.write()
		}
	case command == "missing" && folder != "":
		var r repository
		if r, err = readFor(root, folder); err == nil {
			done, err = r.missing(os.Stdout, folder, run)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: features check|write <root of the repository>\n       features missing <root> <language>/<framework> [run]")
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if err != nil || !done {
		os.Exit(1)
	}
}

func check(root string) (bool, error) {
	repository, err := read(root)
	if err != nil {
		return false, err
	}
	problems := repository.check()
	for _, problem := range problems {
		fmt.Fprintln(os.Stderr, "- "+problem)
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d things to mend. CONTRIBUTING.md explains the files.\n", len(problems))

		return false, nil
	}
	fmt.Printf("%d features, %d applications: all accounted for.\n", len(repository.list.Features), len(repository.applications))

	return true, nil
}
