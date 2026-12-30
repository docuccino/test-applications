// Command features checks features.json against what each application of this
// repository records, and writes FEATURES.md for each of them.
//
//	go run ./features check ..
//	go run ./features write ..
//
// It knows nothing of a language or framework. It reads
// features.json and helpdesk.json at the root, and routes.json and evidence.json of each application.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "check" && os.Args[1] != "write" {
		fmt.Fprintln(os.Stderr, "usage: features check|write <root of the repository>")
		os.Exit(2)
	}

	repository, err := read(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if os.Args[1] == "write" {
		if err := repository.write(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		return
	}

	problems := repository.check()
	for _, problem := range problems {
		fmt.Fprintln(os.Stderr, "- "+problem)
	}
	if len(problems) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d things to mend. CONTRIBUTING.md explains the files.\n", len(problems))
		os.Exit(1)
	}
	fmt.Printf("%d features, %d applications: all accounted for.\n", len(repository.list.Features), len(repository.applications))
}
