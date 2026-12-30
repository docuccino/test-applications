---
name: add-language
description: Build a new application of this repository for another language or framework, such as php/laravel, php/symfony or rust/laravel, from an empty folder to a finished one that answers like the reference. Use when somebody asks to add, start, port or continue an application. Not for one feature (add-feature).
---

# Add a language or framework

`README.md`, "Send the same requests", says how to replay `evidence.json`. `CONTRIBUTING.md`, "Add an application", has
the format of each file. You do not have to read the Go: the recording is the contract.

`make missing APP=php/laravel` counts what remains, at any time, also before the folder exists. Each stage ends with
something that passes, and is a pull request of its own.

## 1. Skeleton

- `php/laravel/` as the framework makes a new application, without what an API does not need. Versions are pinned.
- `Makefile` with `run`, `test`, `record`, `check` and `news`. The root finds the folder by it.
- `record` writes `routes.json`, `evidence.json` and `surface.json`. `news` prints the changelogs since the versions in
  `coverage.json`. `go/laravel/tests/surface/main.go` is an example. A framework whose docs are in another repository
  gets that version of them, and `surface.json` lists its pages too.
- One route, `GET /api/ping`, that succeeds and is recorded as the run `status`.
- `features.json`: the folder in `applications`, with `name`, `"framework_routes": []` and `"unfinished": true`.
- `.github/workflows/ci.yml`: a job like `go-laravel`, with actions pinned by hash. `.github/dependabot.yml`: the folder.
- `README.md` in the folder, a row in the root's, and what the folder makes in its `.gitignore`.

Passes: `make features && make check`, and `make record` twice without a diff.

## 2. The world

A test that can play any run of the reference, before there are routes to play it to:

- an empty database for each run, the clock of `helpdesk.json`, and the `settings` in it;
- `data: <name>` puts the rows of `helpdesk.json` in the tables. Only their columns have to agree, so make the
  migrations from them: `jq '.data[] | keys[]' helpdesk.json | sort | uniq -c`;
- the person in `As`, by role and number, with the scopes that it names;
- `sent:`, `time:`, `address:`, `setting:` and `file:`, and the words for what is outside, such as a carrier that cannot
  be reached;
- it records `Case`, `Run`, `As` and `Given` as the reference has them, and the rest as it happened.

Passes, once the few routes of that run are written: `make missing APP=php/laravel RUN=status`.

## 3. Shared routes, run by run

Do `tokens` and `profile` first. They settle signing in, scopes, forms and the shape of errors, which all others use.
Then take the runs in the order of `make missing`, or share them out, one agent and worktree each:

| Runs | What they share |
|---|---|
| articles, categories | publishing |
| tickets, conversation, ticket files, ticket ratings | tickets |
| customers, invoices, credits, credit charges, credit statements, rates, terminals, legacy terminals | money, and problem details |
| teams, tags, webhooks, administration, inbound mail, inbound payments | staff, and signatures |
| first version, devices read, devices looked up, devices written, inspections, photographs, storerooms and topics, exports, loans | devices |
| courses read, courses renumbered, customer pages, cookies, feedback forms, booking, booking links, holds, live streams, attendance | courses |
| device tokens, registrations, customers only, partners, sessions, passwords, verification, two factors, pages | who is asking |

`unmatched`, `precognition`, `too many requests`, `refusals` and `what is hidden` come last, by one hand: they touch
routes of all the others. Tell each agent its runs, which files it may change, and that only you write `features.json`
and merge the file of routes.

Each run passes when `make missing APP=php/laravel RUN="ticket files"` does. Then `make check`, and commit.

Mend the application first. Write `differs` only when its framework cannot do the same, or a good developer would not.
The reason names what the framework does. When the reference is the odd one, change the reference.

## 4. Its own routes

Use the skill `check-coverage` for this framework: it fills `coverage.json`, and what it marks as `missing` is the list.
Make those with `add-feature`, under `/api/framework`. Do not copy the framework routes of another application.

## 5. features.json

Every feature gets an entry for the application: `routes`, or `none`. `make missing` lists those without. A feature of
another framework often has a `none` that says how this one does it.

## 6. SECURITY.md

A table for the application: each comment with `Deliberate:` has a line. The same weaknesses as in the reference belong
in it, because the answers show them. Go through "What is protected", and ask the `security-reviewer` agent for all
routes. Each attack of `go/laravel/tests/feature/security_test.go` is a test here too.

## 7. Finish

Take `"unfinished"` out of `features.json`, and run `make features`, `make check` and the `application-reviewer` agent.

## Done

`make missing APP=php/laravel` has all requests right, no route or feature left, and nothing without a row. `make check`
passes without `unfinished`, and CI has a job that does the same.

## Mistakes that were made

- **Bytes that change.** Ids from the real clock, random bytes, maps without an order, the time of a stored file. Fix the
  clock and the randomness of each run, not of the whole recording, or a new request changes all entries after it.
- **Settings of your own.** An `.env` on your computer changed the recording. The tests set every setting.
- **A `Given` that is made up.** Copy it. If your application needs something else before the request, that is a
  difference to look at.
- **Codes of a second factor.** The secret is another one, so compute the code from yours. The check knows that the codes differ.
