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
   `send`. Put them at the end of the part they belong to, or add a part in `main_test.go`.
4. **Record**: `make record`. Read the diff of `evidence.json`. Is every answer what you meant?
5. **Name it** in `features.json`: add the route to `shared_routes` or to the `framework_routes` of the application,
   and add the feature with the routes that show it.
6. **Write the page**: `make features`.
7. **Check**: `make check`. It says what is still missing.
8. **Commit** the application with its tests and recording, then `features.json` with the pages.

A shared feature is then missing in the other applications, and `make check` says so for each. Add it to them in the
same pull request, or give the reason in `none`.

### Easy to forget

- **The answers of middleware.** `ok` tries a guest, a customer and a token without the scope by itself. An upload, a
  stream or a raw body does not go through `ok`, so send those yourself. `make record` fails without them.
- **429.** A route with a limit needs a row in `tooMany`, in `refusals_test.go`.
- **PATCH beside PUT.** Both are routes, and each needs its own 404 and 422.
- **The migration list.** A new migration has to be in `database/migrations/migrations.go` too.
- **Scopes.** Every route names one, or is listed with the reason in `tests/feature/scopes_test.go`. A new scope belongs
  in `accounts/scopes.go`, or no token can have it. A relation of another kind goes through `accounts.Readable`.
- **A rule on a list is not a rule on its items.** `rule.Distinct` on the list did nothing. It has to be inside
  `rule.Each`. Only the request that sends one ticket twice showed it.
- **Counts and "exists".** The query builder offers both for each relation in `IncludeRelations`. Without a field for
  them in the model, asking is a 500. `TestEveryIncludeThatIsOfferedWorks` looks for that.
- **Settings.** A new one in `.env.example` has to be in `tests/tests.go` too, or your own `.env` changes the recording.
- **File times.** A stored file that is sent has the time of today as `Last-Modified`. Call `dated` on it.
- **Maps.** Go walks through a map in another order each time. Do not make routes or answers from one.
- **Slugs in paths.** `features.json` has `{team}` where the route has `{team:slug}`.
- **Secrets and names.** Only invented people and companies, and only `example.com`.

## Something weak on purpose

Do this only when a document has to show it. Start the comment with `Deliberate:` and say what is weak, why it is here,
and what a real application does. Add it to [SECURITY.md](SECURITY.md).

## Add an application

1. Make `<language>/<framework>` with a `Makefile` that has `run`, `test`, `record` and `check`. The root finds it.
2. `record` writes two files. `routes.json` is a list of objects with at least `methods`, a list that is empty for every
   method, and `uri`. `evidence.json` is as [README.md](README.md) describes. Recording twice gives the same bytes.
3. Add the folder to `applications` in `features.json`, with its `framework_routes`.
4. Give every feature an entry for it: `routes`, or the reason in `none`.
5. Use the same `Case` names for the shared routes. `make check` compares the status, the media type and the fields of
   each answer with those of the first application. Ids and other values may differ.
6. Run `make features` and `make check` until nothing is left. Then add a job to `.github/workflows/ci.yml` and the
   folder to `.github/dependabot.yml`.

## Style

- Plain, short English, also in comments. A comment says why, not what.
- [Conventional commits](https://www.conventionalcommits.org), such as `feat(go/laravel): resolve many tickets at once`.
- Errors of our commands say what to do next.
