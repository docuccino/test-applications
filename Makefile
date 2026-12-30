# Every folder <language>/<framework> with a Makefile is an application. A target
# here does the same thing in each of them. Run one alone with, for example,
# `make -C go/laravel run`, or name it: `make test APPS=go/laravel`.

APPS ?= $(patsubst %/Makefile,%,$(wildcard */*/Makefile))
APP ?= go/laravel

.PHONY: run test record check missing features

# Serve one application. Choose it with APP=<language>/<framework>.
run:
	$(MAKE) -C $(APP) run

# Run the tests of every application.
test:
	@for app in $(APPS); do $(MAKE) -C $$app test || exit 1; done

# Record what every application answers now, and write FEATURES.md from features.json.
record:
	@for app in $(APPS); do $(MAKE) -C $$app record || exit 1; done
	@$(MAKE) features

# Check every application, its recording, and that features.json accounts for every route.
check:
	@for app in $(APPS); do $(MAKE) -C $$app check || exit 1; done
	cd tools && go vet ./... && go test ./...
	@cd tools && go run ./features check .. || { echo 'Mend these, run "make features", and check again.'; exit 1; }

# Say what one application still lacks. RUN is a run of evidence.json: then it says
# only what is wrong there, and fails until nothing is.
missing:
	@cd tools && go run ./features missing .. $(APP) "$(RUN)"

# Write FEATURES.md of every application from features.json.
features:
	@cd tools && go run ./features write ..
