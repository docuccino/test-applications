# Contributing

Write the application as a good developer of its framework would, never to suit a tool. If a tool cannot read it, that
is what the tool has to learn.

## Add a feature

Do it in one application first. These are the steps that `POST /api/tickets/resolutions` took in `go/laravel`:

1. **Decide where it belongs.** Can any framework do it? Then it is shared: no word of the language or framework in its
   path, fields and messages. Otherwise it goes under `/api/framework`, in `routes/framework.go` and
   `handlers/framework`.
2. **Write it** as something that a helpdesk would have: model and migration, form, policy, handler, route.
3. **Send it requests** in `tests/evidence`: one that succeeds with `ok`, and one for each error it can give with
   `send`. Put them at the end of the part they belong to, or add a part at the end of the list in `main_test.go`.
4. **Record**: `make record`. Read the diff of `evidence.json`. Is every answer what you meant?
5. **Name it** in `features.json`: add the route to `shared_routes` or to the `framework_routes` of the application,
   and add the feature with the routes that show it.
6. **Write the page**: `make features`.
7. **Check**: `make check`. It says what is still missing.
8. **Commit** the application with its tests and recording, then `features.json` with the pages.

A shared feature is then missing in the other applications, and `make check` says so for each. Add it to them in the
same pull request, or give the reason in `none`. If `coverage.json` had the feature under `missing`, move it to
`features` there.

### Easy to forget

- **The answers of middleware.** `ok` tries a guest, a customer and a token without the scope by itself. An upload, a
  stream or a raw body does not go through `ok`, so send those yourself. `make check` fails without them.
- **429.** A route with a limit needs a row in `tooMany`, in `refusals_test.go`, at the end, because each row is a run
  with a number.
- **PATCH beside PUT.** Both are routes, and each needs its own 404 and 422.
- **The migration list.** A new migration has to be in `database/migrations/migrations.go` too.
- **Scopes.** Every route names one, or is listed with the reason in `tests/feature/scopes_test.go`. A new scope belongs
  in `accounts/scopes.go`, or no token can have it. A relation of another kind goes through `accounts.Readable`.
- **A rule on a list is not a rule on its items.** `rule.Distinct` on the list did nothing. It has to be inside
  `rule.Each`. Only the request that sends one ticket twice showed it.
- **Counts and "exists".** The query builder offers both for each relation in `IncludeRelations`. Without a field for
  them in the model, asking is a 500. `TestEveryIncludeThatIsOfferedWorks` looks for that.
- **Settings.** A new one in `.env.example` has to be in `tests/tests.go` too, or your own `.env` changes the recording.
- **Dutch.** What `/api/v2` says goes through `lang`, and has its Dutch in `lang/nl.json`. A sentence without a value in
  it needs only the Dutch: `problems/message.go` looks it up. The tests send everything once more in Dutch, and fail on
  an answer that is still English.
- **File times.** A stored file that is sent has the time of today as `Last-Modified`. Call `dated` on it.
- **What nothing shows.** `Given` finds data, earlier requests, the time and settings by itself. It cannot see a fake,
  a lock, a feature that a test switches on, or which of two sessions of one person is meant. Say so with `given`, as
  in `carrier.given("the carrier cannot be reached")`.
- **A new middleware that turns people away** belongs in `refusalsOf`, in `recorder_test.go`. A new word for whom it
  refuses also belongs in `isRefused`, in `tools/features/check.go`, and in the list at the end of "Add an application".
- **What each application makes itself**, such as a code, is never the same in two of them. When it stands in a request
  or in a new field, `tools/features/compare.go` has to know its kind.
- **Maps.** Go walks through a map in another order each time. Do not make routes or answers from one.
- **What the framework does when there is nothing to do.** `auth.RegenerateRecoveryCodes` returns no error without a
  second factor. Read what it says about that, and answer it yourself.
- **Slugs in paths.** `features.json` has `{team}` where the route has `{team:slug}`.
- **Secrets and names.** Only invented people and companies, and only `example.com`.

## Something weak on purpose

Do this only when a document has to show it. Start the comment with `Deliberate:` and say what is weak, why it is here,
and what a real application does. Give each comment its own line in [SECURITY.md](SECURITY.md).

## A new version of a framework

`make check` fails when `surface.json` has another version than the last look in `coverage.json`, also in a pull request
of Dependabot. Then somebody has to read what is new:

1. `make record`, and read the diff of `surface.json` and `evidence.json`.
2. `make -C go/laravel news` prints the changelog since the last look.
3. Give each new page and package a row in `coverage.json`: `features` that show it, the reason in `none`, or what no
   route shows yet in `missing`.
4. Change the version and date in `looked`.

`make missing` lists everything under `missing`.

## Add an application

You do not have to read the Go. [README.md](README.md#send-the-same-requests) says how to send the same requests.

1. Make `<language>/<framework>` with a `Makefile` that has `run`, `test`, `record`, `check` and `news`. The root finds it.
2. Write a test that sends every entry of a shared route in `go/laravel/evidence.json`, with the data of `helpdesk.json`.
3. Let `record` write three files. Recording twice gives the same bytes.
   - `routes.json` is a list of objects with at least `methods`, a list that is empty for every method; `uri`, which
     starts with `/`; and `refuses`, a list of `who` and `status`.
   - `evidence.json` is as [README.md](README.md) describes. Copy `Run`, `Case`, `As` and `Given`, and record the rest.
   - `surface.json` is a list with, for each package that shapes a request or answer, its `package`, `version`, `pages`
     of the docs and `parts` of the code. No paths of your computer.
4. Add the folder to `applications` in `features.json`, with its `framework_routes` and `"unfinished": true`. Then
   `make check` allows what is not there yet, and `make missing APP=<language>/<framework>` lists it.
5. Give every feature an entry for it: `routes`, or the reason in `none`. Write `coverage.json`.
6. Take `unfinished` out. Run `make features` and `make check` until nothing is left. Mend the application first. Only when its framework
   cannot do the same, or a good developer would not, state the difference:

   ```json
   "differs": [
     {"route": "GET /api/invoices", "case": "page that is no number", "what": "Status", "reason": "Laravel refuses a page that is no number."}
   ]
   ```

   `what` is the word that the check gives. `case` is `*` when all of them differ. When a framework adds the same header
   to every answer, `route` is `*` too, and `what` is the whole sentence of the check, so that it hides nothing else.
   A difference that is gone fails the check too, so the list stays true.
7. Add a job to `.github/workflows/ci.yml` and the folder to `.github/dependabot.yml`.

`refuses` has these words in `who`, for what the middleware of a route does: `guest`, `signed in`, `without scopes`,
`customer`, `not technician`, `not billing`, `not admin`, `without key`, `too often`, and `everybody` for a route that
only says that there is nothing.

`go/laravel` is the reference. When another application shows that the reference is wrong, change the reference.

## Style

- Plain, short English, also in comments. A comment says why, not what.
- [Conventional commits](https://www.conventionalcommits.org), such as `feat(go/laravel): resolve many tickets at once`.
- Errors of our commands say what to do next.
