# Every application of this repository has run, test, record, check and news. They
# need PHP 8.5 and Composer, and nothing else.

.PHONY: run setup test record check news

# Serve the application at http://localhost:8000, with a filled database.
run: setup
	@echo 'Sign in as agent@example.com with the password "password". README.md has the others.'
	php artisan serve

setup: vendor/autoload.php .env
	@if grep -q '^APP_KEY=$$' .env; then php artisan key:generate; fi
	@touch database/database.sqlite
	@php artisan migrate --force || { echo 'The database could not be made. Mend what is above, and run this again.'; exit 1; }
	@if [ ! -f storage/seeded ]; then php artisan db:seed --force && touch storage/seeded; fi
	@if [ ! -e public/storage ]; then php artisan storage:link; fi

.env:
	cp .env.example .env

vendor/autoload.php: composer.lock
	composer install --no-interaction
	@touch vendor/autoload.php

# Run every test. One of them compares evidence.json with the application.
test: vendor/autoload.php
	vendor/bin/pest

# Write what the application answers now to evidence.json and routes.json. Then
# write the pages and parts of the framework to surface.json.
record: vendor/autoload.php
	RECORD=1 vendor/bin/pest tests/Evidence
	php tests/surface.php write
	@echo 'Recorded. Read the diff of evidence.json, then run "make check" at the root.'

# Everything that CI looks at, except the vulnerabilities.
check: vendor/autoload.php
	composer validate --strict --no-interaction
	@vendor/bin/pint --test || { echo 'These files are not formatted. Run "vendor/bin/pint" in php/laravel.'; exit 1; }
	# It starts the application, and that needs a key. Nothing is encrypted with this one.
	APP_KEY=base64:$$(head -c 32 /dev/zero | base64) vendor/bin/phpstan analyse --no-progress --memory-limit=1G
	vendor/bin/pest

# Print what changed in the framework since somebody last compared it with the
# application. Needs the internet.
news: vendor/autoload.php
	@php tests/surface.php news
