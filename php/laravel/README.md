# The helpdesk in Laravel for PHP

What it shows: [FEATURES.md](FEATURES.md). What the repository is for: [README.md](../../README.md).

## Commands

You need PHP 8.5 with SQLite, Composer and `make`. Nothing else has to run.

Run these here, in `php/laravel`.

| Command | What it does |
|---|---|
| `make run` | Installs the packages, makes `.env` and a database with a demo, and serves http://localhost:8000. |
| `make test` | Runs the tests. |
| `make record` | Writes `evidence.json`, `routes.json` and `surface.json`. |
| `make check` | Formatting, PHPStan at its highest level, and the tests. |
| `make news` | Prints what changed in the packages since somebody last looked. Needs the internet. |

## Try it

The demo has one account of each kind. The password of all of them is `password`, which anybody can read here. So never
put this application online, and do not let others on your network reach it.

| Account | May |
|---|---|
| `admin@example.com` | do everything a supervisor can, and change the categories |
| `agent@example.com` | answer tickets, and write articles |
| `billing@example.com` | what an agent can, and change invoices and credits |
| `technician@example.com` | what an agent can, and look after the devices, the storerooms and the loans |
| `customer@example.com` | hold places on a course, and get links to what was booked |

```sh
curl -s localhost:8000/api/tokens -H 'Accept: application/json' -H 'Content-Type: application/json' \
  -d '{"email":"agent@example.com","password":"password","device":"laptop","scopes":["tickets:read"]}'

curl -s localhost:8000/api/tickets -H 'Accept: application/json' -H 'Authorization: Bearer <token>'
```

In a browser, sign in at http://localhost:8000/login as the customer, and http://localhost:8000/account shows who you are.
Mails, such as the link for a new password, are in `storage/logs/laravel.log`. Partners have a domain of their own. Set
`PARTNER_KEYS=riverside:my-key` in `.env` to try one:

```sh
curl -s localhost:8000/api/partners/hello -H 'Host: riverside.partners.example.com' -H 'X-Partner-Key: my-key'
```

To start again with a new demo, remove `database/database.sqlite` and `storage/seeded`.

## Where things are

| Folder | What is in it |
|---|---|
| `routes/api.php` | The routes of the helpdesk, with who may use each and the scope that a token needs. |
| `routes/portal.php` | The same for the part with versions: devices and courses. Guests can use much of it, such as `/api/v2/courses`. |
| `routes/framework.php` | What only this framework does, or does in its own way, under `/api/framework`. The controllers are in `app/Http/Controllers/Framework`. |
| `routes/web.php` | What needs a session: signing in with a cookie, a second factor, a new password, and a few pages. |
| `app/Http/Controllers` | One class for each thing. |
| `app/Auth` | Signing in, also with Google, the second factor, and how often somebody may guess. |
| `app/Data` | The classes of spatie/laravel-data: `/api/tokens`, the profile, accounts, teams, visits and the report of an inspection. |
| `app/Http/Requests`, `app/Http/Resources` | The form requests and API resources of Laravel, for everything else. |
| `app/Actions`, `app/Queries` | What it takes to open a ticket or to sell places, and what a client may ask of the list of tickets. |
| `app/Policies` | Who may do what to one thing. |
| `tests/Feature` | What the recording cannot show, such as attacks. |

Where the rules are for what somebody sends:

- a body with more than one field has a form request
- a query, and a body with one field, are checked in the controller with `validate()`
- the self-test of a repair is checked against a JSON Schema, `resources/schemas/self-test.json`
- `/api/tokens`, the profile, visits and the report of an inspection use laravel-data, where one class can be the rules, the answer
  and what is in a JSON column. Real applications have both ways too

What `/api/v2` says is in Dutch too, for a client that asks for it: the rules in `lang/nl/validation.php`, everything else in
`lang/nl.json`. A sentence without a value in it needs only the Dutch there, because `bootstrap/app.php` looks up what an error
says. One with a value needs `__()` where it is written. `tests/Evidence/DutchTest.php` fails on an answer that is still English.

A list with pages is the paginator with resources in it, because the applications of
this repository all have the numbers of the pages next to `data`. `/api/framework/makers` has a page as Laravel writes
one by itself, with `links` and `meta`, and `/api/framework/visits` one as laravel-data does.

## How the recording is made

`tests/Evidence` sends the requests that `go/laravel` recorded, and writes what this application answers. A route that is
not written yet is left out. `OwnRuns.php` has the requests to routes that `go/laravel` does not have. Nothing comes from
your `.env`.
