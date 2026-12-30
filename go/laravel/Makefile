# The four commands that every application of this repository has: run, test,
# record and check. They need Go and nothing else.

.PHONY: run setup test record check vulnerabilities

# Serve the application at http://localhost:8000, with a filled database.
run: setup
	@echo 'Sign in as agent@example.com with the password "password". README.md has the others.'
	go run . serve

setup: .env
	@if grep -q '^APP_KEY=$$' .env; then go run . key:generate; fi
	@go run . migrate --force || { echo 'The database could not be made. Mend what is above, and run this again.'; exit 1; }
	@if [ ! -f storage/seeded ]; then go run . db:seed --force && touch storage/seeded; fi

.env:
	cp .env.example .env

# Run every test. One of them compares evidence.json with the application.
test:
	go test ./...

# Write what the application answers now to evidence.json and routes.json, and
# what every application begins with to helpdesk.json.
record:
	RECORD=1 go test ./tests/evidence -count=1
	@echo 'Recorded. Read the diff of evidence.json, then run "make check" at the root.'

# Everything that CI looks at, except the vulnerabilities.
check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo 'These files are not formatted. Run "gofmt -w ." in go/laravel.'; exit 1; }
	@go mod tidy -diff || { echo 'go.mod is not tidy. Run "go mod tidy" in go/laravel.'; exit 1; }
	go vet ./...
	go test ./... -count=1

# Look for known vulnerabilities in what the application uses. Needs the internet.
vulnerabilities:
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
