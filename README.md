# Test applications

One large, realistic application per framework. Each one is the API of the same helpdesk: tickets, customers,
invoices, devices, courses and bookings.

They are here for three things:

- to show what [Docuccino](https://github.com/docuccino), a generator of OpenAPI documents, has to understand;
- to test Docuccino, and any other tool that reads an application, against what the application really answers;
- to prove that a port to another language answers the same.

| Application | Framework | What it shows |
|---|---|---|
| [go/laravel](go/laravel) | Laravel for Go | [FEATURES.md](go/laravel/FEATURES.md) |
| [php/laravel](php/laravel) (unfinished) | Laravel for PHP | [FEATURES.md](php/laravel/FEATURES.md) |

Applications for other languages and frameworks come next to it, in `<language>/<framework>`.

## Run it

You need the language of the application, and `make`. For `go/laravel` that is Go 1.27, for `php/laravel` PHP 8.5 and
Composer. The checks of the whole repository need Go. No database, queue or other service has to run.

```sh
make run      # serves go/laravel at http://localhost:8000, with a filled database
make test     # runs the tests of every application
make record   # writes what every application answers now
make check    # checks all of it, as CI does
make missing  # says what an application still lacks: make missing APP=<language>/<framework>
```

The first run downloads and builds the dependencies, which takes a minute or two. After that, each takes less than half
a minute.

## Shared routes and framework routes

Any framework can have most of the routes. Those are **shared**: every application has them, with the same paths,
fields, statuses and errors. The others show what one framework has, or does its own way. They are the
**framework's**, mostly under `/api/framework`.

[features.json](features.json) says which is which. It also has every feature, and for each application the routes that
show it, or the reason that none does. `make check` fails when a route is in neither list, was never recorded with an
answer that succeeds, or turns somebody away without a recording of that; when a recording says that such a person got
past; and when a feature names a route that is not there.

It also reads two files of each application. `surface.json` has every page and package of the framework at the version
in use. `coverage.json` says for each which features show it, why it does not matter to an API, or what is missing.

It also compares each application with the reference, which is `go/laravel`: every shared request has to be the same,
and so does its answer. An application that cannot do the same says so under `differs`, with the reason.
One with `unfinished` may lack things, but what it has is compared.

| Compared | Not compared |
|---|---|
| who asks, what was done before, the path, query, headers and body of the request | |
| the status, the media type, and the headers | the media type of a redirect; the value of `ETag`, `Last-Modified` and cookies; the order of the query in an address |
| in JSON: every member, its type and its value, and which fields are wrong | the words of `message`, `detail`, `title` and `reason` and of each error; ids, tokens, times and the codes of a second factor, but not of what kind they are |
| in CSV: the first line and the number of cells; in event streams: every event and its data; plain text | pages in HTML, and files |

## Test your own tool

Each application has two files that you can use without running it:

- `routes.json`: every route. `methods` is empty when a route answers all of them. `refuses` says who the route turns
  away, and with which status. The other keys are the framework's.
- `evidence.json`: requests that were really sent, and the answers that really came back.

An entry of `evidence.json`:

| Key | What it holds |
|---|---|
| `Case` | What the request tries. With `Method` and `Path` it is the name of the request in every application. |
| `Method`, `Path` | The route, with its parameters as the framework writes them. See below. |
| `Run` | The application that the request was sent to. Each run begins with an empty database. |
| `As` | Who sent it, such as `guest`, `agent` or `agent 2, without scopes`. |
| `Given` | What was done before, in order. See below. Null is nothing. |
| `Parameters` | The value of each parameter in the path. |
| `Query` | The query, as lists of values, or null. |
| `RawQuery` | The query as it was sent, when it is malformed on purpose. `Query` then has only what could be read. |
| `RequestHeaders`, `RequestBody` | What was sent. For an upload, the fields and the name and size of each file. |
| `Status`, `Type`, `Headers`, `Body` | What came back. `Body` is JSON when it can be read as JSON, or else text. |

Paths are as the framework writes them, so a document may write them another way. In those of Laravel, `{team:slug}`
is a team that is looked up by its slug, `{month?}` may be left out, and `{path...}` takes the rest of the path, with
its slashes. OpenAPI writes `{team}`, `{month}` and `{path}`, and so does `features.json`. A document needs two paths
for `{month?}`, and has no way to say that `{path}` may have slashes.

To test a tool that makes an OpenAPI document:

1. Let it read the source of the application. Do not give it `evidence.json`.
2. For each entry, find the operation for `Method` and `Path` in the document.
3. Check that the document has the `Status` with the media type of `Type`, and that `Body` fits its schema.
4. For an entry that succeeded, check that the query, headers and body of the request fit too.

A document can also say too much. We send each route a request for every status that we know it can give, so a
documented status that `evidence.json` does not have is worth a look.

## Send the same requests

[helpdesk.json](helpdesk.json) has what stands before the first request: the time on the clock, the people, the keys of
others, and the data by name. With it, `evidence.json` can be sent again to any application, in any language:

1. Take the entries of one `Run`, in order. Start with an empty database and the clock of `helpdesk.json`.
2. Do what is new in `Given`:

| `Given` | What to do |
|---|---|
| `data: tickets` | Put these rows of `helpdesk.json` in the database. A row that is there already changes. `created_at` and `updated_at` are the clock when a row has none. Bytes that are no text are in Base64. `as` says who a user is. |
| `case: POST /api/tickets: least` | Nothing, if you go in order. That case is the last one that changed something, and all of its own `Given` holds here too. |
| `sent: POST /login {…}, as guest` | Send this request. It is not recorded. `10 times: …` is the same, ten times. It may end with `from` an address and `at` a time. |
| `time: …`, `address: …` | Send the request at this time, or from this address. Without them it is the clock, and `192.0.2.1`. |
| `setting: NAME=value` | Start this run with the setting. |
| `file: …` | A file is there, with the clock as its time. |
| anything else | Words for what is outside the application, such as `the carrier cannot be reached`. |

3. Send the request as the person in `As`, to `http://example.com`. Tokens and links are other ones in your application,
   so take those that it gave you. `Parameters` fill the braces in `Path`. One called `fallback` is the rest of the path,
   for a request that no other route took. Of a file there is only the name and size, so make one of that kind.

## Add a feature

The application and its recording come first, then `features.json`. [CONTRIBUTING.md](CONTRIBUTING.md) has the steps.
The skills for Claude Code in `.claude/skills` do the same, for every application.

## Security

These applications are written with the care of a product, but a few weaknesses are there on purpose.
[SECURITY.md](SECURITY.md) lists each, and says how to report another. Do not put an application online as it is.

## License

[MIT](LICENSE)
