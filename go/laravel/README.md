# The helpdesk in Laravel for Go

What it shows: [FEATURES.md](FEATURES.md). What the repository is for: [README.md](../../README.md).

## Commands

You need Go 1.27 and `make`. Nothing else has to run.

| Command | What it does | Time |
|---|---|---|
| `make run` | Makes `.env` and a database with a demo, and serves http://localhost:8000. | 1 to 2 minutes at first, then seconds |
| `make test` | Runs the tests. | 15 seconds |
| `make record` | Writes `evidence.json`, `routes.json`, and `helpdesk.json` at the root. | 10 seconds |
| `make check` | Formatting, `go vet`, and the tests. | 20 seconds |
| `make vulnerabilities` | Runs govulncheck. Needs the internet. | 30 seconds |

## Try it

The demo has one account of each kind. The password of all of them is `password`, which anybody can read here. So never
put this application online, and do not let others on your network reach it.

| Account | May |
|---|---|
| `admin@example.com` | do everything a supervisor can, and see `/api/admin` |
| `agent@example.com` | answer tickets |
| `billing@example.com` | send invoices and take payments |
| `technician@example.com` | change devices and courses |
| `customer@example.com` | use `/api/v2` as a customer |

```sh
curl -s localhost:8000/api/tokens -H 'Accept: application/json' -H 'Content-Type: application/json' \
  -d '{"email":"agent@example.com","password":"password","device":"laptop","scopes":["tickets:read"]}'

curl -s localhost:8000/api/tickets -H 'Accept: application/json' -H 'Authorization: Bearer <token>'
```

Mail and text messages go to the log of `make run`. Routes that need another service, such as the language model or
Slack, answer with an error until their key is in `.env`. The tests need no keys.

To start again with a new demo, remove `storage/database.sqlite` and `storage/seeded`.

## Where things are

| Folder | What is in it |
|---|---|
| `routes/api.go`, `routes/portal.go`, `routes/web.go` | The shared routes: for staff, for customers and partners, and with a session. |
| `routes/framework.go` | The routes that show Laravel for Go itself. Their handlers are in `handlers/framework`. |
| `handlers/` | One package for each kind of thing, with its forms. |
| `bootstrap/errors.go`, `problems/` | How errors look. Billing answers with problem details, the old terminals with a 200, the rest as Laravel does. |
| `tests/evidence/` | The requests of `evidence.json`. |
| `tests/feature/` | Everything else that needs the whole application. |

## How the recording stays the same

Recording twice gives the same bytes, in any folder. The clock stands at 1 December 2026, and the random bytes are the
same in every run. Nothing comes from your `.env`. Each application that `helpdesk` starts in `tests/evidence` has an
empty database, its own invented people, its own moment for UUIDs, and begins with the first of those random bytes. So a
new request changes only the entries of its own run, as long as a new part goes at the end of the list in `main_test.go`.

A new version of Go or of Laravel may change the file. `go.mod` pins both.
